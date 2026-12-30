package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// Prevents the generated guide from drifting from effective config or requiring
// valid Go source before an agent can learn how to fix it.
func TestGenerateSkill(t *testing.T) {
	root := fixture(t, map[string]string{
		"go-harness.yaml":       "architecture:\n  layers:\n    domain:\n      path: core\n    application:\n      path: usecases\n",
		"policy/unlimited.yaml": "architecture:\n  layers:\n    domain:\n      path: core\n      max_domain_depth: 0\n",
		"policy/bounded.yaml":   "architecture:\n  layers:\n    domain:\n      path: core\n      max_domain_depth: 3\n",
		"policy/flat.yaml": `architecture:
  layers:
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
			args := []string{"skill", "generate", "--root", root, "--name", "orders-backend", "--use", purpose}
			if tc.config != "" {
				args = append(args, "--config", tc.config)
			}
			var output, diagnostics bytes.Buffer
			if code := run(args, &output, &diagnostics); code != 0 || diagnostics.Len() != 0 {
				t.Fatalf("exit %d, stderr %s", code, &diagnostics)
			}
			text := output.String()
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
			metadata := viper.New()
			metadata.SetConfigType("yaml")
			if err := metadata.ReadConfig(strings.NewReader(header)); err != nil {
				t.Fatal(err)
			}
			if metadata.GetString("name") != "orders-backend" || metadata.GetString("description") != purpose {
				t.Fatal("frontmatter did not round-trip")
			}
			output.Reset()
			if code := run(args, &output, &diagnostics); code != 0 || output.String() != text {
				t.Fatalf("generation changed between runs, exit %d: %s", code, &diagnostics)
			}
		})
	}
}

// Prevents invalid metadata and incomplete invocations from emitting a partial skill.
func TestRejectInvalidSkillArguments(t *testing.T) {
	root := fixture(t, map[string]string{"go-harness.yaml": "architecture: {}"})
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
			var output, diagnostics bytes.Buffer
			args := append([]string{"skill", "generate", "--root", root}, tc.args...)
			if code := run(args, &output, &diagnostics); code != 2 || output.Len() != 0 || !strings.Contains(diagnostics.String(), tc.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
			}
		})
	}
}

// Prevents blank permissions from adding guidance and configured permissions from losing their distinct wording.
func TestSkillPermissions(t *testing.T) {
	root := fixture(t, map[string]string{"go-harness.yaml": "architecture: {}"})
	args := []string{"skill", "generate", "--root", root, "--name", "orders", "--use", "For editing orders."}
	const heading = "## Permissions"
	for _, tc := range []struct {
		policy, diagnostic string
		items              []string
	}{
		// Prevents an omitted or empty permissions map from producing an empty section.
		{policy: ""},
		// Prevents an explicit empty map from producing an empty section.
		{policy: "skill:\n  permissions: {}\n"},
		// Prevents an empty scalar and an empty string from generating numbered items.
		{policy: "skill:\n  permissions:\n    entity_definition:\n    entity_public_api: \"\"\n"},
		// Prevents blank entries from being rendered or leaving gaps in numbering.
		{policy: "skill:\n  permissions:\n    service_definition: confirm\n    service_public_api:\n    service_private_api: free\n    aggregate_root_existence: avoid\n",
			items: []string{"1. **Service definition.** Before you", "2. **Service private API.** You may", "3. **Aggregate root existence.** You may", "only when the user explicitly requests that specific change"}},
		// Prevents an invalid value from looking like a valid omission.
		{policy: "skill:\n  permissions:\n    service_private_api: inherit\n", diagnostic: "skill.permissions.service_private_api must be free, confirm, or avoid"},
		// Prevents unsupported concept axes from being silently ignored.
		{policy: "skill:\n  permissions:\n    dto_private_api: free\n", diagnostic: "unknown skill.permissions.dto_private_api"},
	} {
		if err := os.WriteFile(filepath.Join(root, "go-harness.yaml"), []byte("architecture: {}\n"+tc.policy), 0600); err != nil {
			t.Fatal(err)
		}
		var output, diagnostics bytes.Buffer
		code := run(args, &output, &diagnostics)
		if tc.diagnostic != "" {
			if code != 2 || output.Len() != 0 || !strings.Contains(diagnostics.String(), tc.diagnostic) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
			}
			continue
		}
		if code != 0 || strings.Contains(output.String(), heading) != (len(tc.items) > 0) || strings.Contains(output.String(), "**Service public API.**") {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
		}
		for _, item := range tc.items {
			if !strings.Contains(output.String(), item) {
				t.Errorf("missing %q", item)
			}
		}
	}
}

// Prevents domain config edits from losing their default confirmation guidance or overriding explicit policies.
func TestSkillConfigPermissions(t *testing.T) {
	const domain = "architecture:\n  layers:\n    domain:\n      path: internal/domain\n"
	for _, tc := range []struct {
		policy, existence, definition string
	}{
		// Reports both confirmation defaults even when the permissions map is absent.
		{"", "Before you introduce or remove domain config structs", "Before you change domain config struct"},
		// Honors a configured override and allows a blank value to suppress an item.
		{"skill:\n  permissions:\n    config_existence: free\n    config_definition: \"\"\n", "You may introduce or remove domain config structs", ""},
	} {
		root := fixture(t, map[string]string{
			"go-harness.yaml":       domain + tc.policy,
			"internal/domain/.keep": "",
		})
		var output, diagnostics bytes.Buffer
		code := run([]string{"skill", "generate", "--root", root, "--name", "orders", "--use", "For editing orders."}, &output, &diagnostics)
		guide := output.String()
		if code != 0 || !strings.Contains(guide, "**Config existence.** "+tc.existence) ||
			strings.Contains(guide, "**Config definition.**") != (tc.definition != "") ||
			(tc.definition != "" && !strings.Contains(guide, "**Config definition.** "+tc.definition)) {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, &output, &diagnostics)
		}
	}
}
