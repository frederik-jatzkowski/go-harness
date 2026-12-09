# go-harness

go-harness checks the architecture of Go modules with domain and application
layers. It recognizes feature slices, their types and contracts, and application
use cases from active Go source. The same model powers Markdown reports for
code review and architecture skills tailored to a module's configuration.

## Documentation

- [Getting started](docs/getting-started.md) covers setup, the first check, and skill generation.
- [Conventions](docs/conventions.md) explains where declarations belong and what the checker expects.
- [Configuration](docs/config.md) lists supported keys and defaults.
- [Reports](docs/reports.md) shows how to orient yourself in a change and follow it into the source.
- [Generated architecture skill](.agents/skills/backend-architecture/SKILL.md) shows the conventions enforced in this repository.
