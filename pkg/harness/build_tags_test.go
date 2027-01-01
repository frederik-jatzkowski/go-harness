package harness_test

import (
	"bytes"
	"strings"
	"testing"
)

// Prevents mutually exclusive App variants from being combined in one model,
// and keeps custom build tags consistent between syntax and type checking.
func TestSelectedBuildTags(t *testing.T) {
	root := fixture(t, map[string]string{
		"go.mod":          "module example.com/variants\n\ngo 1.27.1\n",
		"go-harness.yaml": "plugins:\n  application:\n    path: internal/application\n",
		"internal/application/orders/app_status_standard.go": "//go:build !preview || !experimental\n\npackage orders\ntype App struct{}\nfunc NewApp() App { return App{} }\nfunc (App) StandardStatus() {}",
		"internal/application/orders/app_status_next.go":     "//go:build preview && experimental\n\npackage orders\ntype App struct{}\nfunc NewApp() App { return App{} }\nfunc (App) PreviewStatus() {}",
		"internal/application/orders/invalid.go":             "//go:build broken\n\nnot valid Go",
	})
	for _, test := range []struct{ name, tags, selected, excluded string }{
		// Prevents custom tags from becoming the default implicitly.
		{"default", "", "StandardStatus", "PreviewStatus"},
		// Prevents the check and report from using different active variants.
		{"selected", "preview,experimental", "PreviewStatus", "StandardStatus"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var output, diagnostics bytes.Buffer
			flags := []string{"--root", root, "--tags", test.tags}
			if code := runDefault(append([]string{"check"}, flags...), &output, &diagnostics); code != 0 {
				t.Fatalf("check exit %d: %s", code, &diagnostics)
			}
			if code := runDefault(append([]string{"report", "application"}, flags...), &output, &diagnostics); code != 0 || !strings.Contains(output.String(), test.selected) || strings.Contains(output.String(), test.excluded) {
				t.Fatalf("report exit %d: %s\n%s", code, &diagnostics, &output)
			}
		})
	}
	var output, diagnostics bytes.Buffer
	if code := runDefault([]string{"check", "--root", root, "--tags", "broken"}, &output, &diagnostics); code != 2 || !strings.Contains(diagnostics.String(), "invalid.go") {
		t.Fatalf("broken build exit %d: %s", code, &diagnostics)
	}
}
