# go-harness

![A Go gopher inspects service architecture and generates checks, reports, and agent skills.](docs/images/go-harness-hero.png)

**Keep the architecture of your Go services checkable, for people and coding agents.**

go-harness checks Go modules that have domain and application layers. It reads your
source, recognizes feature slices, services, entities, values, repositories, and use
cases, and reports every declaration that is in the wrong place or breaks a rule.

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

## Documentation

- [Quickstart](docs/quickstart.md)
- [Architecture conventions](docs/conventions.md)
- [Reviewing changes with reports](docs/reports.md)
- [Running in CI](docs/ci.md)
- [Writing plugins](docs/plugins.md)
- [Configuration](docs/config.md)
- [CLI and rule reference](docs/reference.md)
- [Migrating to plugins](docs/migration.md)
- [Contributing](CONTRIBUTING.md)

go-harness checks itself. See its [configuration](go-harness.yaml) and
[generated skill](.agents/skills/backend-architecture/SKILL.md) for a working setup.

## License

Copyright © 2026 Frederik Jatzkowski. Licensed under the [MIT License](LICENSE).
