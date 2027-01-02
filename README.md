# go-harness

![A Go gopher inspects service architecture and generates checks, reports, and agent skills.](docs/images/go-harness-hero.png)

**Keep the architecture of your Go services checkable, for people and coding agents.**

go-harness checks Go modules against strict conventions. It reads your source, recognizes
services, entities, use cases, HTTP routes, SQL tables, and commands, and reports every
declaration that is in the wrong place or breaks a rule.

- **Check** the architecture locally and in CI.
- **Report** a layer, or only what a change touches, as Markdown for code review.
- **Generate a skill** that teaches coding agents the conventions your module enforces.
- **Extend it** with your own plugins, written in Go against the same interface as the
  built-in ones.

## Check your first module

With Go 1.27.1 or later, add go-harness to your module:

```sh
go get -tool github.com/frederik-jatzkowski/go-harness/cmd/go-harness@latest
```

Enable plugins in `go-harness.yaml` at the module root:

```yaml
plugins:
  domain:
    path: internal/domain
  enums: {}
```

Then run the check:

```sh
go tool go-harness check
```

A violation names the position, the rule, and what to do:

```text
/path/to/shop/internal/domain/orders/service.go:9:16: [service-aggregate-root] Pay parameter 1 uses ordersentity.Order; pass an aggregate root, an ID, or a domain value
```

Follow the [quickstart](docs/quickstart.md) to build this example, fix the violation,
and generate a report and a skill.

## Choose your plugins

| Group | Plugin | Covers |
|---|---|---|
| Domain | [`domain`](docs/plugins/domain.md) | Slices with services, entities, values, and repository contracts |
| Application | [`application`](docs/plugins/application.md) | Apps with use cases, DTOs, and mappings |
| Presentation | [`http_server`](docs/plugins/http-server.md) | `net/http` handlers in directories that mirror the route |
| Presentation | [`cobra`](docs/plugins/cobra.md) | Command trees with one package per subcommand |
| Infrastructure | [`http_client`](docs/plugins/http-client.md) | `net/http` clients for remote APIs |
| Infrastructure | [`sql`](docs/plugins/sql.md) | `database/sql` access per database and table, with embedded statements |
| Cross-cutting | [`enums`](docs/plugins/enums.md) | Zero values and text marshaling of enums |

The [examples](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples) show a
small module for each library. Plugins for testify, mockery, OpenTelemetry, sqlc,
oapi-codegen, and gRPC are on the [roadmap](docs/roadmap.md).

## Documentation

- [Quickstart](docs/quickstart.md)
- [Plugins](docs/plugins/README.md), with a reference page for each
- [Reviewing changes with reports](docs/reports.md)
- [Running in CI](docs/ci.md)
- [Writing plugins](docs/plugins/custom.md)
- [Configuration](docs/config.md)
- [CLI and rule reference](docs/reference.md)
- [Migrating to plugins](docs/migration.md)
- [Roadmap](docs/roadmap.md)
- [Contributing](CONTRIBUTING.md)

go-harness checks itself. See its [configuration](go-harness.yaml) and
[generated skill](.agents/skills/backend-architecture/SKILL.md) for a working setup.

## License

Copyright © 2026 Frederik Jatzkowski. Licensed under the [MIT License](LICENSE).
