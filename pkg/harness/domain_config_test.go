package harness_test

import (
	"bytes"
	"strings"
	"testing"
)

func TestDomainConfig(t *testing.T) {
	const domain = "plugins:\n  domain:\n    path: internal/domain\n    max_domain_depth: 2\n"
	const configPath = "internal/domain/orders/shipping/config/"
	for _, tc := range []struct {
		name, file, layout, source, want string
	}{
		// Prevents a config-only nested slice from being treated as an invalid package.
		{"generic struct", configPath + "definition.go", domain, "package shippingconfig\ntype Definition[T any] struct{ Value T }", ""},
		// Prevents the config role from ignoring the package naming option.
		{"unprefixed struct", configPath + "definition.go", domain + "    domain_prefixed_packages: false\n", "package config\ntype Definition struct{}", ""},
		// Prevents a config role directory from becoming a parent slice.
		{"nested below role", configPath + "child/definition.go", domain, "package child\ntype Definition struct{}", "domain-layout"},
		// Prevents declarations other than explicit named structs from passing.
		{"other declarations", configPath + "definition.go", domain, "package shippingconfig\ntype Definition struct{}\ntype Alias = Definition\ntype Number int\nconst Default = 1\nvar Current Definition\nfunc Construct() Definition { return Current }\nfunc (Definition) Method() {}", "config packages only allow named struct definitions"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := fixture(t, map[string]string{
				"go.mod":          "module example.com/config\n\ngo 1.27.1\n",
				"go-harness.yaml": tc.layout,
				tc.file:           tc.source,
			})
			var out, diag bytes.Buffer
			code := runDefault([]string{"check", "--root", root}, &out, &diag)
			if tc.want == "" {
				if code != 0 {
					t.Fatalf("check exited %d: %s", code, &diag)
				}
				if code := runDefault([]string{"report", "domain", "--concepts=config", "--root", root}, &out, &diag); code != 0 || !strings.Contains(out.String(), "### config") || !strings.Contains(out.String(), "type Definition") {
					t.Fatalf("report exited %d: %s\n%s", code, &diag, &out)
				}
			} else if code != 1 || !strings.Contains(diag.String(), tc.want) {
				t.Fatalf("check exited %d: %s", code, &diag)
			}
			if tc.name == "other declarations" && strings.Count(diag.String(), tc.want) != 6 {
				t.Fatalf("expected a diagnostic for each of the six invalid declarations:\n%s", &diag)
			}
		})
	}
}
