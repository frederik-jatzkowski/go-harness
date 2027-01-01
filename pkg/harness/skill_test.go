package harness_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// Prevents the generated guide from drifting from effective config or requiring
// valid Go source before an agent can learn how to fix it.
func TestGenerateSkill(t *testing.T) {
	root := fixture(t, map[string]string{
		"go-harness.yaml":       "plugins:\n  domain:\n    path: core\n  application:\n    path: usecases\n  enums: {}\n",
		"policy/unlimited.yaml": "plugins:\n  domain:\n    path: core\n    max_domain_depth: 0\n",
		"policy/bounded.yaml":   "plugins:\n  domain:\n    path: core\n    max_domain_depth: 3\n",
		"policy/flat.yaml": `plugins:
  domain:
    path: core
    domain_prefixed_packages: false
    allow_unnamed_constraints: false
    rules:
      max_types_per_file: 2
      require_slice_readme: true
      service:
        allow_non_root_entity_args: true
      entity:
        field_visibility: exported
  enums:
    require_text_marshaling: false
    reserve_zero_value: false
`,
		"core/orders/service.go": "invalid Go source",
		"usecases/orders/app.go": "invalid Go source",
	})
	purpose := "Use for \"orders\": declarations # and guards."
	cases := []struct {
		name, config    string
		present, absent []string
	}{
		// Prevents defaults and configured paths from disappearing in the generated guide.
		{"defaults", "", []string{"`core/<feature>`", "`usecases/<feature>`", "`ordersentity`", "slices one level below the domain root", "at most 1 package-level type declaration", "//goharness:domain:rootentity", "MarshalText()", "input.Validate()"}, []string{"Add a regular `README.md`", "Nest\nchild slices"}},
		// Prevents: Unlimited nesting being described as bounded in agent guidance.
		{"unlimited", "policy/unlimited.yaml", []string{"Slice nesting has no depth limit", "Role directories do not count toward depth"}, []string{"slices one level below the domain root"}},
		// Prevents: A bounded layout being described as unlimited in agent guidance.
		{"bounded", "policy/bounded.yaml", []string{"Use at most 3 levels of slice nesting"}, []string{"Slice nesting has no depth limit"}},
		// Prevents the guide from teaching inactive rule requirements or presenting an omitted layer.
		{"overrides", "policy/flat.yaml", []string{"| Entities | `entity` | `entity` |", "at most 2 package-level type declarations", "Add a regular `README.md`", "Use named generic constraints", "Make entity struct fields exported"}, []string{"## Application", "`ordersentity`", "//goharness:domain:rootentity", "MarshalText()", "Reserve the Go zero value"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := []string{"skill", "generate", "--root", root, "--name", "orders-backend", "--use", purpose, "--output", "skills/" + tc.name}
			if tc.config != "" {
				args = append(args, "--config", tc.config)
			}
			var output, diagnostics bytes.Buffer
			if code := runDefault(args, &output, &diagnostics); code != 0 || diagnostics.Len() != 0 || output.Len() != 0 {
				t.Fatalf("exit %d, stderr %s", code, &diagnostics)
			}
			text := readSkill(t, filepath.Join(root, "skills", tc.name))
			for _, fragment := range tc.present {
				if !strings.Contains(text, fragment) {
					t.Errorf("missing guidance %q", fragment)
				}
			}
			for _, fragment := range tc.absent {
				if strings.Contains(text, fragment) {
					t.Errorf("unexpected guidance %q", fragment)
				}
			}
			_, header, found := strings.Cut(text, "---\n")
			header, _, closed := strings.Cut(header, "\n---\n")
			if !found || !closed || !strings.HasPrefix(text, "---\n") {
				t.Fatal("missing frontmatter")
			}
			var metadata struct{ Name, Description string }
			if err := yaml.Unmarshal([]byte(header), &metadata); err != nil {
				t.Fatal(err)
			}
			if metadata.Name != "orders-backend" || metadata.Description != purpose {
				t.Fatal("frontmatter did not round-trip")
			}
			if code := runDefault(args, &output, &diagnostics); code != 0 || readSkill(t, filepath.Join(root, "skills", tc.name)) != text {
				t.Fatalf("generation changed between runs, exit %d: %s", code, &diagnostics)
			}
		})
	}
}

// Prevents invalid metadata and incomplete invocations from emitting a partial skill.
func TestRejectInvalidSkillArguments(t *testing.T) {
	root := fixture(t, map[string]string{"go-harness.yaml": "plugins: {enums: {}}"})
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		// Prevents names that cannot be installed as a single skill folder.
		{"invalid name", []string{"--name", "../orders", "--use", "For editing orders."}, "skill name"},
		// Prevents an empty description from producing undiscoverable instructions.
		{"empty description", []string{"--name", "orders", "--use", "  "}, "skill description"},
		// Prevents omission of the skill purpose from silently producing generic metadata.
		{"missing description", []string{"--name", "orders"}, "use"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var output, diagnostics bytes.Buffer
			args := append([]string{"skill", "generate", "--root", root, "--output", "skill"}, tc.args...)
			if code := runDefault(args, &output, &diagnostics); code != 2 || output.Len() != 0 || !strings.Contains(diagnostics.String(), tc.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
			}
			if _, err := os.Stat(filepath.Join(root, "skill")); !os.IsNotExist(err) {
				t.Fatalf("a rejected command left a skill directory: %v", err)
			}
		})
	}
}

// Prevents blank permissions from adding guidance and configured permissions from losing their distinct wording.
func TestSkillPermissions(t *testing.T) {
	root := fixture(t, map[string]string{"internal/domain/.keep": ""})
	args := []string{"skill", "generate", "--root", root, "--name", "orders", "--use", "For editing orders.", "--output", "skill"}
	const heading = "## Permissions"
	const domain = "  domain:\n    path: internal/domain\n    permissions:\n"
	for _, tc := range []struct {
		policy, diagnostic string
		items              []string
	}{
		// Prevents an omitted or empty permissions map from producing an empty section.
		{policy: "  enums: {}\n"},
		// Prevents an explicit empty map from producing an empty section.
		{policy: "  enums:\n    permissions: {}\n"},
		// Prevents an empty scalar and an empty string from generating numbered items.
		{policy: domain + "      config_existence:\n      config_definition: \"\"\n"},
		// Prevents blank entries from being rendered or leaving gaps in numbering.
		{policy: domain + "      service_definition: confirm\n      service_public_api:\n      service_private_api: free\n      aggregate_root_existence: avoid\n      config_existence:\n      config_definition:\n",
			items: []string{"1. **Service definition.** Before you", "2. **Service private API.** You may", "3. **Aggregate root existence.** You may", "only when the user explicitly requests that specific change"}},
		// Prevents an invalid value from looking like a valid omission.
		{policy: domain + "      service_private_api: inherit\n", diagnostic: "plugins.domain.permissions.service_private_api must be free, confirm, or avoid"},
		// Prevents unsupported concept axes from being silently ignored.
		{policy: domain + "      dto_private_api: free\n", diagnostic: "unknown plugins.domain.permissions.dto_private_api"},
	} {
		if err := os.WriteFile(filepath.Join(root, "go-harness.yaml"), []byte("plugins:\n"+tc.policy), 0600); err != nil {
			t.Fatal(err)
		}
		var output, diagnostics bytes.Buffer
		code := runDefault(args, &output, &diagnostics)
		if tc.diagnostic != "" {
			if code != 2 || output.Len() != 0 || !strings.Contains(diagnostics.String(), tc.diagnostic) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
			}
			continue
		}
		if code != 0 {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
		}
		guide := readSkill(t, filepath.Join(root, "skill"))
		if strings.Contains(guide, heading) != (len(tc.items) > 0) || strings.Contains(guide, "**Service public API.**") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
		}
		for _, item := range tc.items {
			if !strings.Contains(guide, item) {
				t.Errorf("missing %q", item)
			}
		}
	}
}

// Prevents domain config edits from losing their default confirmation guidance or overriding explicit policies.
func TestSkillConfigPermissions(t *testing.T) {
	const domain = "plugins:\n  domain:\n    path: internal/domain\n"
	for _, tc := range []struct {
		policy, existence, definition string
	}{
		// Reports both confirmation defaults even when the permissions map is absent.
		{"", "Before you introduce or remove domain config structs", "Before you change domain config struct"},
		// Honors a configured override and allows a blank value to suppress an item.
		{"    permissions:\n      config_existence: free\n      config_definition: \"\"\n", "You may introduce or remove domain config structs", ""},
	} {
		root := fixture(t, map[string]string{
			"go-harness.yaml":       domain + tc.policy,
			"internal/domain/.keep": "",
		})
		var output, diagnostics bytes.Buffer
		code := runDefault([]string{"skill", "generate", "--root", root, "--name", "orders", "--use", "For editing orders.", "--output", "skill"}, &output, &diagnostics)
		if code != 0 {
			t.Fatalf("exit %d, stderr %q", code, &diagnostics)
		}
		guide := readSkill(t, filepath.Join(root, "skill"))
		if !strings.Contains(guide, "**Config existence.** "+tc.existence) ||
			strings.Contains(guide, "**Config definition.**") != (tc.definition != "") ||
			(tc.definition != "" && !strings.Contains(guide, "**Config definition.** "+tc.definition)) {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
		}
	}
}

// readSkill returns SKILL.md followed by the references.
func readSkill(t *testing.T, directory string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(directory, "references", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, file := range append([]string{filepath.Join(directory, "SKILL.md")}, files...) {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text.Write(content)
	}
	return text.String()
}

// Prevents regeneration from leaving stale guidance behind or deleting and
// overwriting files that go-harness did not generate.
func TestRegenerateSkill(t *testing.T) {
	t.Parallel()
	root := fixture(t, map[string]string{
		"go-harness.yaml":            "plugins: {enums: {}}",
		"domain.yaml":                "plugins: {domain: {path: internal/domain}}",
		"internal/domain/.keep":      "",
		"skill/references/mine.md":   "Handwritten notes",
		"other/SKILL.md":             "Handwritten skill",
		"taken/references/domain.md": "Handwritten reference",
	})
	generate := func(config, output string) (int, string) {
		var stdout, stderr bytes.Buffer
		code := runDefault([]string{"skill", "generate", "--root", root, "--config", config, "--name", "orders", "--use", "For editing orders.", "--output", output}, &stdout, &stderr)
		return code, stderr.String()
	}
	for _, config := range []string{"go-harness.yaml", "domain.yaml"} {
		if code, diagnostics := generate(config, "skill"); code != 0 {
			t.Fatalf("exit %d: %s", code, diagnostics)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "skill/references/enums.md")); !os.IsNotExist(err) {
		t.Errorf("stale reference remains: %v", err)
	}
	if guide := readSkill(t, filepath.Join(root, "skill")); !strings.Contains(guide, "# Domain conventions") || !strings.Contains(guide, "Handwritten notes") {
		t.Errorf("unexpected references:\n%s", guide)
	}
	for directory, file := range map[string]string{"other": "SKILL.md", "taken": "references/domain.md"} {
		if code, diagnostics := generate("domain.yaml", directory); code != 2 || !strings.Contains(diagnostics, "was not generated by go-harness") {
			t.Errorf("%s: exit %d: %s", directory, code, diagnostics)
		}
		if text, err := os.ReadFile(filepath.Join(root, directory, file)); err != nil || !strings.HasPrefix(string(text), "Handwritten") {
			t.Errorf("%s was replaced: %q, %v", file, text, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "taken/SKILL.md")); !os.IsNotExist(err) {
		t.Errorf("a refused command wrote part of the skill: %v", err)
	}
}
