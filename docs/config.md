# Configuration

go-harness loads `go-harness.yaml` from the target module by default. Use
`--config` to select a different file. Unknown keys and values of the wrong
type fail configuration loading.

## Example

```yaml
unchecked:
  - cmd/**
  - internal/infrastructure/**
  - internal/presentation/**

permissions:
  unchecked_package_existence: confirm

plugins:
  domain:
    path: internal/domain
    max_domain_depth: 0
    unchecked:
      - "**/settings/**"
    permissions:
      service_definition: confirm
      service_private_api: free
      aggregate_root_existence: avoid
  application:
    path: internal/application
    permissions:
      mapping_definition: ""
  enums: {}
```

| Key | Purpose |
|---|---|
| `plugins` | Enable and configure plugins. At least one is required. |
| `unchecked` | Exempt packages from layer rules. |
| `permissions` | Set the [permissions](#skill-permissions) for unchecked packages. |
| `skill.command` | Set the command shown in the generated skill. Defaults to `go tool go-harness`. |

## Plugins

Listing a plugin enables it. Use an empty block, such as `enums: {}`, for its defaults. The
options of a plugin are on its reference page:

| Block | Options |
|---|---|
| `plugins.domain` | [domain](plugins/domain.md#options) |
| `plugins.application` | [application](plugins/application.md#options) |
| `plugins.http_server` | [http_server](plugins/http-server.md#options) |
| `plugins.cobra` | [cobra](plugins/cobra.md#options) |
| `plugins.http_client` | [http_client](plugins/http-client.md#options) |
| `plugins.sql` | [sql](plugins/sql.md#options) |
| `plugins.enums` | [enums](plugins/enums.md#options) |

Every plugin block can also contain [`permissions`](#skill-permissions). Plugins that own a
directory have a `path` option. It must be clean, relative to the module, and exist. See
[Plugins](plugins/README.md#two-kinds-of-plugins) for the rules about these directories.

## Unchecked paths

The `unchecked` paths at the top level are relative to the module root. A layer plugin's
`unchecked` paths are relative to its `path`. Both default to an empty list.
A bare path matches one package. A whole `**` segment matches zero or more
directories, so `**/settings/**` matches a settings directory and its
descendants. Selectors may not overlap, including across the top level and plugins.
Plugins without directories of their own, such as `enums`, still check unchecked packages.

## Ignored directories

go-harness skips `vendor`, `testdata`, nested modules, and directories whose names start with a
dot, like the Go command. To skip others, add Go's `ignore` directive to `go.mod`:

```text
ignore ./frontend/node_modules
```

This is useful for `node_modules`, because some npm packages contain Go files. It also makes
`go build ./...`, `go test ./...`, and go-harness faster, because none of them search the
directory. Without `./`, the path matches at any depth. The directive needs Go 1.25 or later.

## Skill permissions

Set `permissions` in a plugin's block to generate agent guidance. Some keys have a default:
`config_existence` and `config_definition` of `domain` default to `confirm`, and
`migration_existence` and `migration_definition` of `sql` to `avoid`. Other omitted keys skip
the item. Set a permission to an explicit empty string (`""`) to skip that item, including one
with a default.
Unknown keys and nonempty values outside the table below fail configuration
loading. Permissions only affect the generated skill, not the checks.

| Value | Agent behavior |
|---|---|
| `free` | Make the decision within the architecture rules and the user's request. |
| `confirm` | Obtain explicit approval, preferably by showing the exact change in a plan snippet. Use the ask tool for decisions that need to be resolved separately. |
| `avoid` | Make the specific change only when the user explicitly requests it. If a broader task depends on it, explain the dependency and wait for an explicit request. |

The top-level `permissions` block accepts `unchecked_package_existence` and
`unchecked_package_definition`. The keys of each plugin are on its [reference page](plugins/README.md).
A key consists of a concept and an axis. For example, `entity_private_api` governs private
entity operations.

Existence covers introducing or removing the concept. Definition covers its
declaration, state, invariants, ownership, or dependencies. Public and private
API axes cover the corresponding operations, including their names,
signatures, and behavior.

Apply each configured permission to its part of the change. For example,
changing an App dependency and its exported constructor signature applies both
`app_definition` and `app_public_api`. One explicit approval can cover both
when the plan shows both decisions.
