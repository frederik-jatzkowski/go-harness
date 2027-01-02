package harness_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins"
)

// Prevents a curated plugin from being added or extended without its reference.
func TestPluginReferences(t *testing.T) {
	overview := readDoc(t, "README")
	for _, curated := range plugins.Default() {
		page := strings.ReplaceAll(curated.Name(), "_", "-")
		if !strings.Contains(overview, "("+page+".md)") {
			t.Errorf("the overview does not link to %s.md", page)
		}
		content := readDoc(t, page)
		var documented []string
		for _, match := range regexp.MustCompile("(?m)^\\| `(\\w+)` \\| ").FindAllStringSubmatch(content[strings.Index(content, "## Skill permissions"):], -1) {
			documented = append(documented, match[1])
		}
		var keys []string
		for _, permission := range curated.(plugin.Permissioner).Permissions() {
			keys = append(keys, permission.Key)
			if permission.Default != "" && !regexp.MustCompile("`"+permission.Key+"`[^.]*default to\\s+`"+permission.Default+"`").MatchString(content) {
				t.Errorf("%s.md does not describe the default %s of %s", page, permission.Default, permission.Key)
			}
		}
		if got, want := strings.Join(documented, " "), strings.Join(keys, " "); got != want {
			t.Errorf("%s.md documents the permissions %s, want %s", page, got, want)
		}
		instance, err := curated.New(plugin.NewConfig(func(any) error { return nil }))
		if err != nil {
			t.Fatal(err)
		}
		if reporter, ok := instance.(plugin.Reporter); ok {
			if want := "Concepts for `--concepts`: `" + strings.Join(reporter.Concepts(), "`, `") + "`."; !strings.Contains(content, want) {
				t.Errorf("%s.md does not contain %q", page, want)
			}
		}
	}
}

func readDoc(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("../../docs/plugins/" + name + ".md")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(content), "\r\n", "\n")
}
