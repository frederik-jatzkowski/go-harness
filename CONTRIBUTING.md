# Contributing

## How you can contribute

go-harness is an early prototype and does not currently accept pull requests. Please open
a [GitHub issue](https://github.com/frederik-jatzkowski/go-harness/issues) to report a
wrong or missing finding, or to share feedback.

## Build and check the repository

Use the Go version in [go.mod](go.mod) or later. Run these commands from the repository root:

```sh
go build ./cmd/go-harness
go vet ./...
go test ./...
go tool go-harness check
```

The last command checks go-harness against its own [configuration](go-harness.yaml).

The [examples](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples) are
modules of their own. Check them after changing a package under `pkg`. For example:

```sh
go -C examples/custom-plugin/tools/go-harness vet ./...
go -C examples/http-server test ./...
go tool go-harness --root examples/http-server check
```

If a `go.work` file covers your checkout, set `GOWORK=off` for these commands.

## Regenerate the architecture skill

Run this after changing `go-harness.yaml`, the skill template, or a plugin's reference
template. CI fails if the committed skill is out of date.

```sh
go tool go-harness skill generate --name backend-architecture --use "Use when adding or changing Go declarations, packages, or signatures in go-harness." --output .agents/skills/backend-architecture
```

## Preview the documentation site

With Python 3.12 available, preferably in a virtual environment, run:

```sh
python -m pip install -r requirements-docs.txt
python -m mkdocs serve --watch README.md --watch CONTRIBUTING.md --watch LICENSE
```

MkDocs prints the local preview URL. The homepage comes from the root README and the
guides from `docs/`. Run `python -m mkdocs build --strict` to check the production build.

### Enable GitHub Pages deployment

Set the Pages source to **GitHub Actions** in the repository settings, then set the
repository Actions variable `DEPLOY_DOCS_PAGES` to `true`. The next push to `main`
deploys the site after a strict build.

## Write commit messages

Use [conventional commits](https://www.conventionalcommits.org/), such as
`fix(report): omit reference rows from Markdown`.
