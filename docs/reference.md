# CLI and rule reference

The commands below assume go-harness is installed as a Go tool. If you installed the
binary with `go install github.com/frederik-jatzkowski/go-harness/cmd/go-harness@latest`,
replace `go tool go-harness` with `go-harness`. In a checkout of go-harness,
`go tool go-harness` runs the checked-out source.

## Commands

| Command | Result |
|---|---|
| `go tool go-harness check` | Check the module with the configured plugins. |
| `go tool go-harness report <plugin>` | Print a plugin's report as Markdown, such as `report domain` or `report http_server`. |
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
when go-harness cannot [recognize the structure](#shared-rules).

## Build constraints

Checks and reports cover the files that are active for the current platform and the
given `--tags`. Check each build configuration separately:

```sh
go tool go-harness check
go tool go-harness check --tags debug,preview
```

Test files must follow layout and naming rules. Their declarations are not checked.

## Rules

Findings have the form `file:line:column: [rule] message`. Findings about a whole file
or package omit the line and column.

### Shared rules

go-harness first recognizes the structure of all layers. Fix these findings to see those of the
other rules. This also applies to the rules that end in `-layout` and to `rootentity`.

| Rule | How to fix it |
|---|---|
| `recognition` | Give the package or declaration a role from the [conventions of its plugin](plugins/README.md), or list the package as [unchecked](config.md#unchecked-paths). |
| `package-name` | Rename the package to the name in the message. |

### Rule index

| Rules | Plugin |
|---|---|
| `domain-*`, `entity`, `repository`, `rootentity`, `service`, `service-*`, `value` | [`domain`](plugins/domain.md#rules) |
| `app`, `app-*`, `application-*`, `dto`, `mapping` | [`application`](plugins/application.md#rules) |
| `http-server-*` | [`http_server`](plugins/http-server.md#rules) |
| `cobra-*` | [`cobra`](plugins/cobra.md#rules) |
| `http-client-*` | [`http_client`](plugins/http-client.md#rules) |
| `sql-*` | [`sql`](plugins/sql.md#rules) |
| `enum-zero`, `enum-marshal` | [`enums`](plugins/enums.md#rules) |
| `enum-location` | [`domain`](plugins/domain.md#enums) or [`application`](plugins/application.md#rules), depending on the directory |

Plugins you [write yourself](plugins/custom.md) can add rules. The options of each plugin can
change or disable some of its rules.
