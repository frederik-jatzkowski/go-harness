package harness_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-harness/pkg/harness"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins"
)

// minimal implements only the required interfaces.
type minimal struct {
	name  string
	check func(*plugin.Pass)
}

func (m minimal) Name() string                               { return m.name }
func (m minimal) New(plugin.Config) (plugin.Instance, error) { return m, nil }
func (m minimal) Check(pass *plugin.Pass)                    { m.check(pass) }

// layer claims a directory and uses every optional interface.
type layer struct {
	name    string
	options struct {
		Path, Label string
		Limit       int
		Names       []string
	}
	concept string
}

type shared struct{ packages int }

func (l *layer) Name() string { return l.name }
func (l *layer) New(config plugin.Config) (plugin.Instance, error) {
	next := *l
	next.options.Limit = 7
	err := config.Decode(&next.options)
	return &next, err
}
func (l *layer) Permissions() []plugin.Permission {
	return []plugin.Permission{{Key: "adapter_existence", Label: "Adapter existence", Action: "add adapters", Default: "avoid"}}
}
func (l *layer) Claims() []plugin.Claim { return []plugin.Claim{{Path: l.options.Path}} }
func (l *layer) Recognize(pass *plugin.Pass) {
	for _, pkg := range pass.Packages() {
		if strings.HasSuffix(pkg.Dir, "/broken") {
			pass.Reportf(pkg.Files[0].AST.Package, "layer-structure", "cannot interpret %s", pkg.Dir)
		}
	}
	plugin.Export(pass, shared{len(pass.Packages())})
}
func (l *layer) Check(pass *plugin.Pass) {
	pass.Report(plugin.Finding{Rule: "layer-check", Message: fmt.Sprintf("limit %d in %d packages", l.options.Limit, len(pass.Packages()))})
}
func (l *layer) Concepts() []string { return []string{"first", "second"} }
func (l *layer) Report(pass *plugin.Pass) (plugin.Report, error) {
	var entries []plugin.Entry
	for _, pkg := range pass.Packages() {
		for _, declaration := range pass.Program.Declarations(pkg.Files...) {
			entries = append(entries, declaration.Snippet())
		}
	}
	return plugin.Report{Title: "Adapters", Sections: []plugin.Section{{Path: "all", Groups: []plugin.Group{{Concept: "second", Entries: entries}, {Concept: l.concept, Entries: entries}}}}}, nil
}
func (l *layer) Skill(context plugin.SkillContext) (plugin.Skill, error) {
	return plugin.Skill{Title: "Adapters", Summary: fmt.Sprintf("Enums enabled: %t", context.Enabled("enums")), Reference: "# Adapter conventions"}, nil
}

func pluginFixture(t *testing.T, config string) string {
	return fixture(t, map[string]string{
		"go.mod":                        "module example.com/custom\n\ngo 1.27.1\n",
		"go-harness.yaml":               config,
		"adapters/store/store.go":       "package store\n\n// Zed is last.\ntype Zed int\n\n// Get reads.\nfunc Get() int { return 1 }\n",
		"adapters/broken/broken.go":     "package broken\n",
		"adapters/nested/deep/.keep":    "",
		"internal/domain/orders/doc.go": "package orders\n",
	})
}

// Prevents custom plugins from being dispatched differently than curated ones.
func TestCustomPlugins(t *testing.T) {
	const layers = "unchecked: [internal/**, adapters/broken]\nplugins:\n  adapters:\n    path: adapters\n"
	count := minimal{"count", func(pass *plugin.Pass) {
		value, ok := plugin.Import[shared](pass)
		pass.Report(plugin.Finding{Rule: "count", Message: fmt.Sprintf("imported %d %t of %d packages, owns %d", value.packages, ok, len(pass.Program.Packages), len(pass.Packages()))})
	}}
	for _, tc := range []struct {
		name, config string
		args         []string
		code         int
		want, absent string
	}{
		// Prevents a plugin from running without being configured.
		{"disabled", "plugins: {count: {}}", []string{"check"}, 1, "imported 0 false of 3 packages, owns 0", "layer-check"},
		// Prevents a null block from disabling a plugin.
		{"null block", "plugins:\n  count:\n", []string{"check"}, 1, "[count]", ""},
		// Prevents options, defaults, ownership, or exports from getting lost.
		{"enabled", layers + "    limit: 9\n  count: {}\n", []string{"check"}, 1, "limit 9 in 1 packages", ""},
		{"default option", layers, []string{"check"}, 1, "limit 7 in 1 packages", "[count]"},
		{"import", layers + "  count: {}\n", []string{"check"}, 1, "imported 1 true of 3 packages, owns 0", ""},
		// Prevents checks from running on source that a plugin could not interpret.
		{"recognition stops checks", "unchecked: [internal/**]\nplugins: {adapters: {path: adapters}, count: {}}", []string{"check"}, 1, "[layer-structure] cannot interpret adapters/broken", "[count]"},
		// Prevents unclaimed packages from passing unnoticed.
		{"unclaimed", "plugins: {adapters: {path: adapters/store}}", []string{"check"}, 1, "[recognition] package needs a configured layer", "layer-check"},
		// Prevents two plugins from owning the same directory.
		{"overlap", "plugins: {adapters: {path: adapters}, other: {path: adapters/store}}", []string{"check"}, 2, "overlapping layer roots", ""},
		{"missing directory", "plugins: {adapters: {path: nowhere}}", []string{"check"}, 2, `layer directory "nowhere" is missing`, ""},
		// Prevents mistakes in the configuration from being ignored.
		{"unknown plugin", "plugins: {count: {}, misspelled: {}}", []string{"check"}, 2, `unknown plugin "misspelled"; available: adapters, application, cobra, count, domain, enums, http_client, http_server, other, sql`, ""},
		{"no plugins", "unchecked: []", []string{"check"}, 2, "enable at least one plugin", ""},
		{"undecoded option", "plugins:\n  count:\n    limit: 1\n", []string{"check"}, 2, "line 3: unknown option plugins.count.limit", ""},
		{"unknown option", "# comment\n" + layers + "    labl: {}\n", []string{"check"}, 2, "line 6: unknown option plugins.adapters.labl", ""},
		{"wrong type", layers + "    limit: many\n", []string{"check"}, 2, "line 5: plugins.adapters.limit: cannot unmarshal", ""},
		{"list for a number", layers + "    limit:\n      - 1\n", []string{"check"}, 2, "plugins.adapters.limit: cannot unmarshal", ""},
		{"number for a string", layers + "    names: [a, 2]\n", []string{"check"}, 2, "line 5: plugins.adapters.names[1] must be a string", ""},
		{"unknown root key", "uncheked: []\nplugins: {count: {}}", []string{"check"}, 2, "line 1: unknown option uncheked", ""},
		{"permission without support", "plugins: {count: {permissions: {a: free}}}", []string{"check"}, 2, "unknown plugins.count.permissions.a", ""},
		{"previous format", "architecture:\n  layers: {}\n", []string{"check"}, 2, "docs/migration.md", ""},
		// Prevents anchors from being lost when a block is decoded on its own.
		{"alias", "unchecked: &exempt [internal/**, adapters/broken]\nplugins: {adapters: {path: adapters, names: *exempt}}", []string{"check"}, 1, "limit 7", ""},
		// Prevents custom reports from missing the shared order and filters.
		{"report", layers, []string{"report", "adapters"}, 0, "# Adapters", "return 1"},
		{"report order", layers, []string{"report", "adapters", "--concepts=first"}, 0, "### first\n\n- [`Get`](<adapters/store/store.go#L7>)", "### second"},
		{"undeclared concept", strings.Replace(layers, "adapters:\n", "other:\n", 1), []string{"report", "other"}, 2, `undeclared concept "third"`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := pluginFixture(t, tc.config)
			available := append(plugins.Default(), &layer{name: "adapters", concept: "first"}, &layer{name: "other", concept: "third"}, count)
			var stdout, stderr bytes.Buffer
			code := harness.Run(append(tc.args, "--root", root), &stdout, &stderr, available...)
			output := stdout.String() + stderr.String()
			if code != tc.code || !strings.Contains(output, tc.want) || tc.absent != "" && strings.Contains(output, tc.absent) {
				t.Fatalf("exit %d, want %d:\n%s", code, tc.code, output)
			}
		})
	}
}

// Prevents custom plugins from missing in the generated skill.
func TestCustomPluginSkill(t *testing.T) {
	t.Parallel()
	root := pluginFixture(t, "skill: {command: go tool custom}\npermissions: {unchecked_package_existence: confirm}\nplugins: {enums: {}, adapters: {path: adapters}}")
	var stdout, stderr bytes.Buffer
	if code := harness.Run([]string{"skill", "generate", "--root", root, "--name", "a", "--use", "b", "--output", "skill"}, &stdout, &stderr, append(plugins.Default(), &layer{name: "adapters"})...); code != 0 {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	guide := readSkill(t, root+"/skill")
	for _, want := range []string{
		"1. **Adapter existence.** You may add adapters only when", "2. **Unchecked package existence.** Before you",
		"## Adapters\n\nEnums enabled: true\n\nRead [references/adapters.md](references/adapters.md)", "# Adapter conventions", "`go tool custom check`",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("missing %q in:\n%s", want, guide)
		}
	}
}

// Prevents invalid plugin sets from depending on registration order.
func TestInvalidRegistration(t *testing.T) {
	t.Parallel()
	for want, names := range map[string][]string{
		`plugin "a" is registered twice`:  {"a", "a"},
		`invalid plugin name "../escape"`: {"../escape"},
	} {
		var available []plugin.Plugin
		for _, name := range names {
			available = append(available, minimal{name: name})
		}
		var stdout, stderr bytes.Buffer
		if code := harness.Run([]string{"check", "--root", t.TempDir()}, &stdout, &stderr, available...); code != 2 || !strings.Contains(stderr.String(), want) {
			t.Errorf("exit %d: %s", code, &stderr)
		}
	}
}
