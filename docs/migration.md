# Migrating to plugins

go-harness now runs as a set of plugins. Update `go-harness.yaml`, the skill command,
and any stored skill in one commit. An `architecture` key stops the run with a link to
this page.

## Configuration

| Previous key | New key |
|---|---|
| `architecture.layers.domain` | `plugins.domain` |
| `architecture.layers.application` | `plugins.application` |
| `architecture.enums` | `plugins.enums` |
| `architecture.unchecked` | `unchecked` |
| `skill.permissions.unchecked_package_*` | `permissions.unchecked_package_*` |
| `skill.permissions.enum_*` | `plugins.enums.permissions.enum_*` |
| `skill.permissions` for `app`, `use_case`, `dto`, and `mapping` keys | `plugins.application.permissions` |
| `skill.permissions` for all other keys | `plugins.domain.permissions` |

Options keep their names and defaults. For example, this configuration:

```yaml
architecture:
  layers:
    domain:
      path: internal/domain
  unchecked:
    - cmd/**

skill:
  permissions:
    service_existence: free
```

becomes:

```yaml
unchecked:
  - cmd/**

plugins:
  domain:
    path: internal/domain
    permissions:
      service_existence: free
  enums: {}
```

**Add the enums plugin.** The zero-value and marshaling rules for enums used to run in every
module. They now run only if `plugins` contains `enums`. Use `enums: {}` for the default
options.

If your file still has `recursive_slices`, replace `false` with `max_domain_depth: 1` and `true`
with `max_domain_depth: 0`.

Configuration files must be YAML or JSON. TOML files are no longer supported.

## Generated skill

`skill generate` now writes a directory instead of printing one file. Replace the
redirect with `--output`:

```sh
go tool go-harness skill generate --name backend-architecture --use "Use when changing Go backend declarations." --output .agents/skills/backend-architecture
```

The command replaces a previously generated `SKILL.md`. Commit the new `references`
directory as well.

## Checks and reports

Commands, rule names, and exit statuses are unchanged. `report` now accepts the name of
any plugin that provides a report.
