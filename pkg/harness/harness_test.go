package harness_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-harness/pkg/harness"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins"
)

// Prevents configuration and recognition errors from being reported as success,
// and rule failures from blocking a usable model report.
func TestCommands(t *testing.T) {
	const service = `package orders
import "example.com/fixture/internal/domain/orders/entity"
type Service struct{}
func (Service) Save(items map[string][]ordersentity.ItemAlias) {}
`
	const item = `package ordersentity
type Item struct{}
// Get returns the item.
func (Item) Get() int { return 1 }
`
	const domain = "plugins:\n  domain:\n    path: internal/domain\n"
	cases := []struct {
		name, config, service, item string
		command, expected           string
		code                        int
	}{
		// Prevents a report from disappearing while a package has a rule violation.
		{name: "report despite rule violation", config: domain, service: service, item: item, command: "report", expected: "type Item struct"},
		// Prevents a nested alias from bypassing the default Service boundary.
		{name: "default rejects nested alias", config: domain, service: service, item: item, command: "check", expected: "service-aggregate-root", code: 1},
		// Prevents a marked type from being rejected when reached through an alias.
		{name: "directive", config: domain, service: service, item: strings.Replace(item, "type Item struct", "//goharness:domain:rootentity\ntype Item struct", 1), command: "check"},
		// Prevents the explicit opt-out from being ignored.
		{name: "opt out", config: domain + "    rules:\n      service:\n        allow_non_root_entity_args: true\n", service: service, item: item, command: "check"},
		// Prevents explicit false from silently inheriting a true default.
		{name: "explicit false", config: domain + "    rules:\n      service:\n        allow_private_helpers: false\n", service: "package orders\nfunc helper() {}", item: item, command: "check", expected: "allowlist", code: 1},
		// Prevents a directive on an alias from marking its target as an aggregate root.
		{name: "alias directive", config: domain, service: service, item: item, command: "check", expected: "rootentity", code: 1},
		// Prevents source under an omitted layer from silently bypassing package coverage.
		{name: "omitted layer", config: "plugins:\n  application:\n    path: internal/application\n", service: service, item: item, command: "check", expected: "explicit unchecked path", code: 1},
		// Prevents a deliberately exempt module from requiring a placeholder layer.
		{name: "explicit unchecked", config: domain + "    unchecked: [orders/**]\n", service: service, item: item, command: "report", expected: "### unchecked"},
		// Prevents overlapping wildcard selectors from choosing a winner by list order.
		{name: "selector collision", config: domain + "    unchecked: ['**/entity/**', 'orders/**']\n", service: service, item: item, command: "check", expected: "overlapping unchecked selectors", code: 2},
		// Prevents: A negative depth becoming an unlimited or unusable layout.
		{name: "negative depth", config: domain + "    max_domain_depth: -1\n", service: service, item: item, command: "check", expected: "max_domain_depth cannot be negative", code: 2},
		// Prevents: A fractional depth being truncated silently.
		{name: "fractional depth", config: domain + "    max_domain_depth: 1.5\n", service: service, item: item, command: "check", expected: "line 4: plugins.domain.max_domain_depth must be an integer", code: 2},
		// Prevents: The obsolete boolean key being silently ignored.
		{name: "unknown option", config: domain + "    nested_slices: true\n", service: service, item: item, command: "check", expected: "unknown option plugins.domain.nested_slices", code: 2},
		// Prevents misspelled rule keys from silently falling through to defaults.
		{name: "unknown option", config: domain + "    rules:\n      service:\n        allow_private_helper: false\n", service: service, item: item, command: "check", expected: "allow_private_helper", code: 2},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			alias := "type ItemAlias = Item\n"
			if test.name == "alias directive" {
				alias = "//goharness:domain:rootentity\n" + alias
			}
			root := fixture(t, map[string]string{
				"go.mod":                                 "module example.com/fixture\n\ngo 1.27.1\n",
				"go-harness.yaml":                        test.config,
				"internal/domain/orders/service.go":      test.service,
				"internal/domain/orders/entity/item.go":  test.item,
				"internal/application/.keep":             "",
				"internal/domain/orders/entity/alias.go": "package ordersentity\n" + alias,
			})
			var stdout, stderr bytes.Buffer
			args := []string{test.command, "--root", root}
			if test.command == "report" {
				args = append(args, "domain")
			}
			if code := runDefault(args, &stdout, &stderr); code != test.code {
				t.Fatalf("exit %d, want %d\n%s\n%s", code, test.code, &stdout, &stderr)
			}
			if test.code != 0 {
				if stdout.Len() > 0 || !strings.Contains(stderr.String(), test.expected) {
					t.Fatalf("stdout %q, stderr %q", stdout.String(), stderr.String())
				}
				return
			}
			if stderr.Len() > 0 || !strings.Contains(stdout.String(), test.expected) {
				t.Fatalf("stdout %q, stderr %q", stdout.String(), stderr.String())
			}
			if test.command == "report" && (strings.Contains(stdout.String(), "## Application") || strings.Contains(stdout.String(), "service-aggregate-root")) {
				t.Fatalf("unexpected report section or diagnostic: %s", &stdout)
			}
		})
	}
}

// Prevents an inactive file from escaping layout checks and a nested
// package from bypassing the flat domain, while preserving application-only use.
func TestLayerLayouts(t *testing.T) {
	cases := []struct{ name, config, file, body, want string }{
		// Prevents: Nested slices passing when max_domain_depth is omitted.
		{"flat", "  domain:\n    path: internal/domain\n", "internal/domain/a/b/value/id.go", "package bvalue\ntype ID int", "domain-layout"},
		// Prevents: Unlimited nesting being rejected.
		{"unlimited", "  domain:\n    path: internal/domain\n    max_domain_depth: 0\n", "internal/domain/a/b/c/value/id.go", "package cvalue\ntype ID int", ""},
		// Prevents: The role directory counting against the configured depth.
		{"at limit", "  domain:\n    path: internal/domain\n    max_domain_depth: 2\n", "internal/domain/a/b/value/id.go", "package bvalue\ntype ID int", ""},
		// Prevents: A service package exceeding the configured depth.
		{"beyond limit", "  domain:\n    path: internal/domain\n    max_domain_depth: 2\n", "internal/domain/a/b/c/service.go", "package c\ntype Service struct{}", "[domain-layout] domain slice exceeds max_domain_depth of 2"},
		// Prevents an inactive tagged file from blocking the selected build.
		{"inactive file", "  domain:\n    path: internal/domain\n", "internal/domain/a/invalid.go", "//go:build harness_test_tag\n\npackage a\ntype Service struct{}", ""},
		// Prevents application recognition from depending on a configured domain.
		{"application only", "  application:\n    path: internal/application\n", "internal/application/cart/app.go", "package cart\ntype App struct{}\nfunc NewApp() App { return App{} }", ""},
		// Prevents an unprefixed entity package from passing under the default naming convention.
		{"default package prefix", "  domain:\n    path: internal/domain\n", "internal/domain/orders/entity/order.go", "package entity\ntype Order struct{}", "use package ordersentity"},
		// Prevents the value role from retaining its prefix when the option is disabled.
		{"unprefixed value", "  domain:\n    path: internal/domain\n    domain_prefixed_packages: false\n", "internal/domain/orders/value/id.go", "package value\ntype ID int", ""},
		// Prevents the repository role from accepting a prefix when the option is disabled.
		{"unprefixed repository", "  domain:\n    path: internal/domain\n    domain_prefixed_packages: false\n", "internal/domain/orders/repository/orders.go", "package ordersrepository\ntype Orders interface{}", "use package repository"},
		// Prevents a pointer-returning Service constructor from bypassing the value contract.
		{"service constructor", "  domain:\n    path: internal/domain\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc NewService() *Service { return nil }", "Service allowlist"},
		// Prevents state or implementation functions from entering repository contract packages.
		{"repository declarations", "  domain:\n    path: internal/domain\n", "internal/domain/orders/repository/orders.go", "package ordersrepository\ntype Orders interface{}\nvar Cache int", "no architectural concept"},
		// Prevents a correctly named file from bypassing the exported use-case method rule.
		{"app method", "  application:\n    path: internal/application\n", "internal/application/cart/app_read.go", "package cart\ntype App struct{}\nfunc NewApp() App { return App{} }\nfunc (App) Save() {}", "exported method name must include Read"},
		// Prevents a nested anonymous type in a Service signature from bypassing the default.
		{"anonymous service parameter", "  domain:\n    path: internal/domain\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc (Service) Save(input []struct{ ID int }) {}", "domain-signature"},
		// Prevents entity receiver methods from escaping the signature rule.
		{"anonymous entity result", "  domain:\n    path: internal/domain\n", "internal/domain/orders/entity/order.go", "package ordersentity\ntype Order struct{}\nfunc (Order) Details() struct{ ID int } { return struct{ ID int }{} }", "domain-signature"},
		// Prevents repository operations from hiding anonymous types in callback signatures.
		{"anonymous repository callback", "  domain:\n    path: internal/domain\n", "internal/domain/orders/repository/orders.go", "package ordersrepository\ntype Orders interface { Search(func(struct{ ID int })) }", "domain-signature"},
		// Prevents the signature rule from scanning local type declarations or literals.
		{"anonymous body type", "  domain:\n    path: internal/domain\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc (Service) Save() { type row struct{ ID int }; _ = struct{ Value row }{} }", ""},
		// Prevents the explicit override from being ignored.
		{"anonymous signature opt out", "  domain:\n    path: internal/domain\n    allow_anonymous_structs: true\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc (Service) Save(input struct{ ID int }) {}", ""},
		// Prevents an inline interface in a signature from bypassing the placement rule.
		{"inline interface", "  domain:\n    path: internal/domain\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc (Service) Save(input interface{ ID() int }) {}", "domain-interface"},
		// Prevents named interface composition from being mistaken for an inline literal.
		{"named interface embedding", "  domain:\n    path: internal/domain\n    rules:\n      max_types_per_file: 2\n", "internal/domain/orders/repository/orders.go", "package ordersrepository\ntype Reader interface{ ID() int }\ntype Orders interface{ Reader }", ""},
		// Prevents aliases from slipping past the default limit on handwritten files.
		{"domain type count", "  domain:\n    path: internal/domain\n", "internal/domain/orders/value/id.go", "package ordersvalue\ntype ID int\ntype IDAlias = ID", "domain-type-count"},
		// Prevents a local interface from being subjected to a package-level rule.
		{"local interface", "  domain:\n    path: internal/domain\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc (Service) Save() { type reader interface{ ID() int }; var _ reader }", ""},
		// Prevents the interface opt-out from being ignored.
		{"inline interface opt out", "  domain:\n    path: internal/domain\n    allow_unnamed_interfaces: true\n", "internal/domain/orders/service.go", "package orders\ntype Service struct{}\nfunc (Service) Save(input interface{ ID() int }) {}", ""},
		// Prevents the interface default from rejecting an unnamed generic constraint.
		{"default allows unnamed constraint", "  domain:\n    path: internal/domain\n", "internal/domain/orders/value/id.go", "package ordersvalue\ntype ID[T interface{ ~int | ~string }] struct{ Value T }", ""},
		// Prevents allowing interfaces from bypassing the separate constraint policy.
		{"unnamed constraint disallowed", "  domain:\n    path: internal/domain\n    allow_unnamed_interfaces: true\n    allow_unnamed_constraints: false\n", "internal/domain/orders/service.go", "package orders\nfunc parse[T ~int](value T) {}", "domain-constraint"},
		// Prevents prohibiting unnamed constraints from rejecting named built-ins.
		{"named constraint", "  domain:\n    path: internal/domain\n    allow_unnamed_constraints: false\n", "internal/domain/orders/value/id.go", "package ordersvalue\ntype ID[T comparable] struct{ Value T }", ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			root := fixture(t, map[string]string{"go.mod": "module example.com/layers\n\ngo 1.27.1\n", "go-harness.yaml": "plugins:\n" + test.config, test.file: test.body})
			var stdout, stderr bytes.Buffer
			code := runDefault([]string{"check", "--root", root}, &stdout, &stderr)
			if test.want == "" && code != 0 || test.want != "" && (code != 1 || !strings.Contains(stderr.String(), test.want)) {
				t.Fatalf("code %d, stderr %s", code, &stderr)
			}
		})
	}
}

// Fixtures are modules of their own, outside any workspace.
func TestMain(m *testing.M) {
	os.Setenv("GOWORK", "off")
	os.Exit(m.Run())
}

// runDefault runs the command line with the curated plugins.
func runDefault(args []string, stdout, stderr io.Writer) int {
	return harness.Run(args, stdout, stderr, plugins.Default()...)
}

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestTypedEnums(t *testing.T) {
	const domain = "plugins:\n  enums: {}\n  domain:\n    path: internal/domain\n"
	const codec = "func (Kind) MarshalText() ([]byte, error) { return nil, nil }\nfunc (*Kind) UnmarshalText([]byte) error { return nil }\n"
	cases := []struct{ name, config, file, source, want string }{
		// Prevents ordinary typed iota and inherited declarations from requiring go-enum comments.
		{"plain iota", domain, "internal/domain/orders/value/kind.go", "package ordersvalue\ntype Kind uint8\nconst (_ Kind = iota; Ready; Closed)\n" + codec, ""},
		// Prevents: A valid enum in a slice at the depth limit being rejected.
		{"nested enum", domain + "    max_domain_depth: 2\n", "internal/domain/orders/shipping/value/kind.go", "package shippingvalue\ntype Kind uint8\nconst (_ Kind = iota; Ready)\n" + codec, ""},
		// Prevents explicit numbering from being mistaken for a named zero or a non-enum.
		{"explicit numbering", domain, "internal/domain/orders/value/kind.go", "package ordersvalue\ntype Kind uint8\nconst (Ready Kind = 1; Closed Kind = 2)\n" + codec, ""},
		// Prevents builtin, unrelated constants from being treated as enums across the module.
		{"constant limit", "unchecked: [support]\nplugins:\n  enums: {}\n", "support/limits.go", "package support\ntype Limit int\nconst Max Limit = 42", ""},
		// Prevents skipping zero-value approval for a typed enum outside the configured layers.
		{"named zero outside layers", "unchecked: [support]\nplugins:\n  enums: {}\n", "support/kind.go", "package support\ntype Kind uint8\nconst (Ready Kind = iota; Closed)\n" + codec, "[enum-zero]"},
		// Prevents an enum with string members from silently using the empty-string zero.
		{"string zero", domain, "internal/domain/orders/value/kind.go", "package ordersvalue\ntype Kind string\nconst (Empty Kind = \"\"; Ready Kind = \"ready\")\n" + codec, "[enum-zero]"},
		// Prevents an enum in an entity package from being accepted as a domain value.
		{"misplaced", domain, "internal/domain/orders/entity/kind.go", "package ordersentity\ntype Kind uint8\nconst (_ Kind = iota; Ready)\n" + codec, "[enum-location]"},
		// Prevents a variadic method from passing as the standard text decoder.
		{"wrong text method", domain, "internal/domain/orders/value/kind.go", "package ordersvalue\ntype Kind uint8\nconst (_ Kind = iota; Ready)\n" + strings.Replace(codec, "UnmarshalText([]byte)", "UnmarshalText(...byte)", 1), "[enum-marshal]"},
		// Prevents omitted codec overrides from masking an explicitly disabled rule.
		{"codec opt out", "plugins:\n  enums:\n    require_text_marshaling: false\n  domain:\n    path: internal/domain\n", "internal/domain/orders/value/kind.go", "package ordersvalue\ntype Kind uint8\nconst (_ Kind = iota; Ready)", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := fixture(t, map[string]string{"go.mod": "module example.com/enums\n\ngo 1.27.1\n", "go-harness.yaml": tc.config, tc.file: tc.source})
			var stdout, stderr bytes.Buffer
			code := runDefault([]string{"check", "--root", root}, &stdout, &stderr)
			if tc.want == "" && code != 0 || tc.want != "" && (code != 1 || !strings.Contains(stderr.String(), tc.want)) {
				t.Fatalf("exit %d, stderr %s", code, &stderr)
			}
		})
	}
}

func TestValidationReadmesAndSentinels(t *testing.T) {
	const domain = "  domain:\n    path: internal/domain\n"
	const application = "  application:\n    path: internal/application\n"
	const app = `package orders
import "example.com/guards/internal/domain/orders/value"
type App struct{}
func NewApp() App { return App{} }
func (App) Save(input ordersvalue.ID) error {
`
	const nested = "package ordersvalue\ntype Batch struct { IDs []ID }\nfunc (v Batch) Validate() error {\n"
	cases := []struct{ name, layers, file, body, want string }{
		// Prevents operational statements before a domain input guard.
		{"late app guard", domain + application, "internal/application/orders/app.go", app + "println(input); if err := input.Validate(); err != nil { return err }; return nil }", "application-input-validation"},
		// Prevents an accepted canonical guard from becoming unrecognized after porting.
		{"canonical app guard", domain + application, "internal/application/orders/app.go", app + "if err := input.Validate(); err != nil { return err }; return nil }", ""},
		// Prevents disabled App validation from being re-enabled by defaults.
		{"app opt out", domain + application + "    rules:\n      app:\n        require_domain_input_validation: false\n", "internal/application/orders/app.go", app + "return nil }", ""},
		// Prevents a value's validator from ignoring nested collection elements.
		{"unvalidated elements", domain, "internal/domain/orders/value/batch.go", nested + "return nil }", "domain-validation"},
		// Prevents a canonical range guard from being rejected.
		{"validated elements", domain, "internal/domain/orders/value/batch.go", nested + "for _, id := range v.IDs { if err := id.Validate(); err != nil { return err } }; return nil }", ""},
		// Prevents a valid override from being ignored when a value has nested fields.
		{"nested opt out", domain + "    rules:\n      value:\n        require_nested_value_validation: false\n", "internal/domain/orders/value/batch.go", nested + "return nil }", ""},
		// Prevents a slice without Go files or a regular README from bypassing the opt-in rule.
		{"readme required", domain + "    rules:\n      require_slice_readme: true\n", "internal/domain/orders/README.md/notes.txt", "not a regular README", "domain-readme"},
		// Prevents a technical value package from requiring a separate README.
		{"slice readme", domain + "    rules:\n      require_slice_readme: true\n", "internal/domain/orders/README.md", "Orders", ""},
		// Prevents aliased errors imports from qualifying for the canonical DTO exception.
		{"aliased sentinel", domain + application, "internal/application/orders/dto/errors.go", "package dto\nimport errs \"errors\"\nvar ErrUnavailable = errs.New(\"unavailable\")", "canonical errors.go sentinel"},
		// Prevents canonical grouped errors from being rejected in a DTO.
		{"canonical sentinel", domain + application, "internal/application/orders/dto/errors.go", "package dto\nimport \"errors\"\nvar (ErrUnavailable = errors.New(\"unavailable\"); ErrPaused = errors.New(\"paused\"))", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{
				"go.mod":                             "module example.com/guards\n\ngo 1.27.1\n",
				"go-harness.yaml":                    "plugins:\n" + tc.layers,
				"internal/domain/orders/value/id.go": "package ordersvalue\ntype ID int\nfunc (ID) Validate() error { return nil }",
			}
			if strings.Contains(tc.layers, "application:") {
				files["internal/application/orders/app.go"] = "package orders\ntype App struct{}\nfunc NewApp() App { return App{} }"
			}
			files[tc.file] = tc.body
			root := fixture(t, files)
			var stdout, stderr bytes.Buffer
			code := runDefault([]string{"check", "--root", root}, &stdout, &stderr)
			if tc.want == "" && code != 0 || tc.want != "" && (code != 1 || !strings.Contains(stderr.String(), tc.want)) {
				t.Fatalf("exit %d, stderr %s", code, &stderr)
			}
		})
	}
}
