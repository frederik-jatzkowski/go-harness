package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// Prevents the generated guide from drifting from effective config or requiring
// valid Go source before an agent can learn how to fix it.
func TestGenerateSkill(t *testing.T) {
	root := fixture(t, map[string]string{
		"go-harness.yaml": "architecture:\n  layers:\n    domain:\n      path: core\n    application:\n      path: usecases\n",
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
		{"defaults", "", []string{"`core/<feature>`", "`usecases/<feature>`", "`ordersentity`", "at most 1 package-level type declaration", "//goharness:domain:rootentity", "MarshalText()", "input.Validate()"}, []string{"Add a regular `README.md`", "Nest\nchild slices"}},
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
