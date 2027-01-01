# CLI and rule reference

The commands below assume go-harness is installed as a Go tool. If you installed the
binary with `go install github.com/frederik-jatzkowski/go-harness/cmd/go-harness@latest`,
replace `go tool go-harness` with `go-harness`. In a checkout of go-harness,
`go tool go-harness` runs the checked-out source.

## Commands

| Command | Result |
|---|---|
| `go tool go-harness check` | Check the module with the configured plugins. |
| `go tool go-harness report <plugin>` | Print a plugin's report as Markdown, such as `report domain` or `report application`. |
| `go tool go-harness skill generate` | Write an agent skill for the module's configuration. |

## Flags

These flags work with every command:

| Flag | Default | Purpose |
|---|---|---|
| `--root`, `-R` | `.` | Select the target module directory. |
| `--config`, `-c` | `go-harness.yaml` | Select the config file. Relative paths start at the module root. |
| `--tags`, `-t` | none | Set custom Go build tags, separated by commas or spaces. Affects `check` and `report`. |

These flags work with `report`. See [Reports](reports.md) for examples.

| Flag | Default | Purpose |
|---|---|---|
| `--diff` | off | Show only entries affected by working-tree changes. |
| `--base` | `HEAD` | Choose the commit to compare with. Requires `--diff`. |
| `--concepts` | all | Limit the report to a comma-separated list of concepts. |
| `--link-prefix` | none | Prefix source links, for example with `../` when saving under `docs/`. |

`skill generate` requires all of these flags:

| Flag | Purpose |
|---|---|
| `--name` | Set the skill name in lowercase hyphenated form. |
| `--use` | Describe when agents should use the skill. |
| `--output`, `-o` | Select the skill directory. Relative paths start at the module root. |

The command writes `SKILL.md` and one file per plugin under `references`. It deletes
references it generated earlier and no longer needs, and refuses to overwrite a file that
go-harness did not generate.

Skill generation reads only the configuration, so it works before the source compiles
or passes the check.

## Exit statuses

| Status | Meaning |
|---|---|
| `0` | The command succeeded. |
| `1` | go-harness printed findings. |
| `2` | The command could not run, for example because of an invalid config, source that does not type-check, or a failed Git comparison. |

A report still renders when the code only breaks approval rules. It fails with status 1
when go-harness cannot [recognize the structure](#recognition-rules).

## Build constraints

Checks and reports cover the files that are active for the current platform and the
given `--tags`. Check each build configuration separately:

```sh
go tool go-harness check
go tool go-harness check --tags debug,preview
```

Test files must follow layout and naming rules. Their declarations are not checked.

## Directive

| Directive | Purpose |
|---|---|
| `//goharness:domain:rootentity` | Mark an entity as an aggregate root, so exported Service operations can accept it. Put it in the doc comment of the original type, not an alias. |

## Rules

Findings have the form `file:line:column: [rule] message`. Findings about a whole file
or package omit the line and column.

### Recognition rules

These run first, for all plugins. Fix them to see the findings of the other rules.

| Rule | How to fix it |
|---|---|
| `recognition` | Give the package or declaration a role from the [conventions](conventions.md), or list the package as [unchecked](config.md#unchecked-paths). |
| `package-name` | Rename the package to the name in the message. |
| `domain-layout` | Move the package to a slice root or one of its role directories. Keep slice nesting within `max_domain_depth`. |
| `application-layout` | Use an App directory with optional `dto` and `mapping` packages. |
| `rootentity` | Attach the directive once, to an original entity type. |

### Domain rules

The `domain` plugin reports these rules and `enum-location`.

| Rule | How to fix it |
|---|---|
| `service` | Keep only `Service`, `NewService`, Service methods, and permitted private helpers in the package. |
| `service-filename` | Name the file `service.go` or `service_<operation>.go`. |
| `service-aggregate-root` | Accept an aggregate root, an ID, or a domain value. |
| `entity` | Match the configured field visibility. Move interfaces to the `repository` package. |
| `value` | Match the configured field visibility. Move interfaces to the `repository` package. |
| `repository` | Declare an explicit named interface. |
| `domain-signature` | Replace the anonymous struct with a named type. |
| `domain-interface` | Replace the inline interface with a named one. |
| `domain-constraint` | Replace the inline type constraint with a named one. |
| `domain-type-count` | Move the type to its own file. |
| `domain-validation` | Validate the nested domain value in `Validate`. |
| `domain-readme` | Add a `README.md` to the slice. |

### Application rules

The `application` plugin reports these rules and `enum-location`.

| Rule | How to fix it |
|---|---|
| `app` | Define one `App` and one `NewApp`, and make every other function an App method. |
| `app-filename` | Name the file `app.go` or `app_<use_case>.go`. |
| `app-use-case` | Export a method that includes the use-case name from the filename. |
| `application-input-validation` | Start the method with the `Validate()` guard named in the message. |
| `dto` | Use an explicit struct or interface, a permitted enum, or an error sentinel in `errors.go`. |
| `mapping` | Use a free function. |

### Enum rules

The `enums` plugin reports `enum-zero` and `enum-marshal`.

| Rule | How to fix it |
|---|---|
| `enum-location` | Move the enum to the package role named in the message. |
| `enum-zero` | Reserve the zero value for an unset enum. |
| `enum-marshal` | Implement `MarshalText` and `UnmarshalText`. |

Plugins you [write yourself](plugins.md) can add rules.

See [Configuration](config.md) for the options that change or disable rules.
