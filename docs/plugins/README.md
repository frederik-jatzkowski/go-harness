# Plugins

go-harness parses a module once and passes the result to its plugins. Each plugin enforces
one set of conventions. It can also provide a report and a part of the agent skill.

| Group | Plugin | Covers | Default directory |
|---|---|---|---|
| Domain | [`domain`](domain.md) | Slices with services, entities, values, and repository contracts | none |
| Application | [`application`](application.md) | Apps with use cases, DTOs, and mappings | none |
| Presentation | [`http_server`](http-server.md) | `net/http` handlers in directories that mirror the route | `internal/presentation/http` |
| Presentation | [`cobra`](cobra.md) | Command trees with one package per subcommand | `internal/presentation/cli` |
| Infrastructure | [`http_client`](http-client.md) | `net/http` clients for remote APIs | `internal/infrastructure/http` |
| Infrastructure | [`sql`](sql.md) | `database/sql` access per database and table, with embedded statements | `internal/infrastructure/sql` |
| Cross-cutting | [`enums`](enums.md) | Zero values and text marshaling of enums | the whole module |

- **Domain** contains the business rules, and **application** the use cases built on them.
- **Presentation** is how people and other systems call the application.
- **Infrastructure** is how the application reaches databases and other systems.
- **Cross-cutting** plugins apply to every layer.

The groups only organize the documentation. In the configuration, all plugins are listed
directly under `plugins`.

You can also [write your own plugin](custom.md). Plugins for testify, mockery, OpenTelemetry,
sqlc, oapi-codegen, and gRPC are on the [roadmap](../roadmap.md).

## Enable plugins

A plugin runs only if `go-harness.yaml` has a block for it under `plugins`. Use an empty block
for the defaults.

```yaml
unchecked:
  - cmd/**

plugins:
  domain:
    path: internal/domain
  application:
    path: internal/application
  http_server:
    base_path: /api/v1
  sql: {}
  enums: {}
```

Start with the plugins that match your module. You can add others later, because they do not
depend on each other.

## Two kinds of plugins

**Layer plugins** own the directory in their `path` option. All plugins above except `enums`
are layer plugins.

- The directory must exist, and the directories of two plugins cannot overlap.
- Once a layer plugin is enabled, every package in the module must belong to a layer or be
  [unchecked](../config.md#unchecked-paths).

**Module-wide plugins** own no directory and check every package, including unchecked ones.
`enums` is a module-wide plugin.

## Feature slices

Layer plugins divide their directory into slices, so the code for one feature, route, table, or
command stays together. Large features grow by adding nested slices instead of larger packages.
Each plugin except `application` has an option that limits the nesting:

| Plugin | A slice is | Nested slice | Depth option | Default |
|---|---|---|---|---|
| `domain` | a feature | `orders/shipping` | `max_domain_depth` | `1` |
| `application` | an App | not supported | none | |
| `http_server` | a route segment | `orders/byid/lines` | `max_route_depth` | `0` |
| `cobra` | a command | `orders/dryrun` | `max_command_depth` | `0` |
| `http_client` | a resource of an API | `payments/invoices/byid` | `max_resource_depth` | `0` |
| `sql` | a table | `shop/orders/lines` | `max_table_depth` | `1` |

`0` means no limit. Supporting directories such as `entity`, `dto`, or `row` do not count.

## How the references are organized

Each plugin page describes the directory layout, the conventions, all options with their
defaults, all rules with their fixes, the report, and the skill permissions. To look up a rule
from a finding, start at the [rule index](../reference.md#rules).
