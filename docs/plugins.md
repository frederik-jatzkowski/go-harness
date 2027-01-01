# Writing plugins

go-harness loads the configuration, parses and type-checks the module once, and passes
the result to its plugins. The curated plugins use the same Go interface that is
available to you.

| Plugin | Covers | Report |
|---|---|---|
| `domain` | Slices, services, entities, values, and repositories | Yes |
| `application` | Apps, use cases, DTOs, and mappings | Yes |
| `enums` | Zero values and text marshaling in the whole module | No |

Plugins are compiled in. To add your own, build go-harness from a small Go module in
your repository.

The repository contains a [complete example](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples/custom-plugin)
with a plugin that denies imports per directory. The Go API can change until go-harness
reaches version 1.0.

## Create a tool module

A separate module keeps the tool's dependencies out of your application's `go.mod`.
From your module root, run:

```sh
mkdir -p tools/go-harness/naming
cd tools/go-harness
go mod init example.com/shop/tools/go-harness
```

Create `tools/go-harness/naming/plugin.go`. This plugin limits the length of exported
function names:

```go
// Package naming limits the length of exported function names.
package naming

import (
	"go/ast"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type naming struct{}

// New returns the plugin.
func New() plugin.Plugin { return naming{} }

func (naming) Name() string { return "naming" }

func (naming) New(config plugin.Config) (plugin.Instance, error) {
	settings := instance{MaxLength: 40}
	err := config.Decode(&settings)
	return settings, err
}

type instance struct {
	MaxLength int `yaml:"max_length"`
}

func (i instance) Check(pass *plugin.Pass) {
	for _, pkg := range pass.Program.Packages {
		for _, declaration := range pass.Program.Declarations(pkg.Files...) {
			_, function := declaration.Node.(*ast.FuncDecl)
			if function && ast.IsExported(declaration.Name) && len(declaration.Name) > i.MaxLength {
				pass.Reportf(declaration.Node.Pos(), "name-length", "shorten %s to at most %d characters", declaration.Name, i.MaxLength)
			}
		}
	}
}
```

Create `tools/go-harness/main.go`:

```go
package main

import (
	"example.com/shop/tools/go-harness/naming"
	"github.com/frederik-jatzkowski/go-harness/pkg/harness"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins"
)

func main() {
	harness.Main(append(plugins.Default(), naming.New())...)
}
```

Use `domain.New()` and the other constructors instead of `plugins.Default()` to include
only some of the curated plugins. Then register the module's own command as a tool:

```sh
go mod edit -tool=example.com/shop/tools/go-harness
go mod tidy
cd ../..
```

## Enable and run it

Add the plugin to `go-harness.yaml` in your module root:

```yaml
skill:
  command: go tool -C tools/go-harness go-harness --root ../..

plugins:
  domain:
    path: internal/domain
  naming:
    max_length: 30
```

```sh
go tool -C tools/go-harness go-harness --root ../.. check
```

`-C` runs the tool in its module, and `--root` points back to the module to check.
`skill.command` makes the generated skill show the same command.

If a `go.work` file covers your repository, add the tool module with
`go work use ./tools/go-harness`.

## The run

1. go-harness creates each plugin that has a block under `plugins`, in registration order.
2. It parses the module and assigns every package to the plugin that claims it.
3. Every `Recognize` runs. Findings from this step end the run.
4. Every `Check` runs, or the one requested `Report`.

Generating a skill uses only the first step, so `New` must work without valid Go source.

## Interfaces

`plugin.Plugin` and `plugin.Instance` are required. go-harness detects the others by
their methods.

| Interface | Implemented by | Purpose |
|---|---|---|
| `Plugin` | Plugin | Provide the name and create an instance from the configuration. |
| `Permissioner` | Plugin | Declare keys for the plugin's `permissions` block. |
| `Instance` | Instance | Report rule violations. |
| `Claimer` | Instance | Own directories. Once one plugin does, every package must be claimed or unchecked. |
| `Recognizer` | Instance | Interpret the structure before any check runs. |
| `Documenter` | Instance | Add a section to `SKILL.md` and a file to its `references`. |
| `Reporter` | Instance | Provide `report <plugin>`. |

See the [package documentation](https://pkg.go.dev/github.com/frederik-jatzkowski/go-harness/pkg/plugin)
for every type and method.

- **Options:** `Config.Decode` fills a struct by its `yaml` tags. Set defaults before
  you call it. Unknown options and wrong types are errors that name the key and line.
- **Packages:** `pass.Packages()` returns the packages your plugin claimed, without its
  unchecked paths. `pass.Program` covers the whole module, including unchecked packages
  and test files.
- **Other plugins:** share a value with `plugin.Export` in `Recognize`, and read it with
  `plugin.Import` in `Check` or `Report`. For example, `domain.Values` tells which types
  are domain values. `Import` returns false if the other plugin is not enabled.
- **Reports:** return all entries. go-harness sorts them and handles `--diff`,
  `--concepts`, and `--link-prefix`.

## Test a plugin

`harness.Run` executes a command and returns its exit status. Point it at a directory
with a small module:

```go
var stdout, stderr bytes.Buffer
status := harness.Run([]string{"check", "--root", "testdata/shop"}, &stdout, &stderr, naming.New())
```
