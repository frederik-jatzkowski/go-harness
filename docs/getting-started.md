# Getting started

Use Go 1.27.1 or later. From a checkout of go-harness, install the CLI with
`go install ./cmd/go-harness`. Make sure Go's binary installation directory
is on your PATH. To try the harness on its own source from the checkout, run
`go run ./cmd/go-harness check`.

## Check a module

1. In the target module, create a `go-harness.yaml` using the
   [configuration example](config.md#example). Include only the layers you use
   and point them at existing directories.
2. Place checked code according to the [conventions](conventions.md). List
   other packages, such as infrastructure and command adapters, under
   `architecture.unchecked`.
3. Run `go-harness check` from the target module or pass its directory with
   `go-harness check --root /path/to/module`.
4. Run `go-harness report domain` or `go-harness report application` to see how
   the harness recognized the code. See [Reports](reports.md) for a review
   workflow.

Use `--root` (`-R`) to select the module directory and `--config` (`-c`) to
select the config file. The default is `go-harness.yaml` at the selected module
root. Relative config paths start at that root.

Checks and reports use the current platform and Go build constraints. Pass
`--tags` (`-t`) with a comma- or space-separated list of custom tags, for example
`go-harness check --tags debug,preview`. Run each build configuration you want
to verify separately. Inactive files are excluded. Active test files follow
layout and naming rules, with production declaration approval skipped.

| Exit status | Meaning |
|---|---|
| `0` | Command succeeded. |
| `1` | The harness printed recognition diagnostics or check violations. A report can still render when the model is recognized and only approval rules fail. |
| `2` | The invocation failed, for example while loading config or source, resolving types, or reading Git changes. |

## Generate an architecture skill

Run the following command from the target module to print a complete
`SKILL.md` based on its configuration.

```sh
go-harness skill generate --name backend-architecture --use "Use when changing Go backend declarations."
```

Save stdout as `backend-architecture/SKILL.md` in your agent's skill directory.
Regenerate it when the configuration changes. Skill generation reads the
configuration and works before the source compiles or passes checks.
