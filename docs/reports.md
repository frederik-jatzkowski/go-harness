# Reports

A report is a Markdown map of the module from the view of one plugin. The `domain` and
`application` plugins each describe their layer, and [your own plugins](plugins.md) can
add reports. Use a diff report at
the start of a code review to find the affected domain slices and application
use cases, then open the linked declarations and read the patch.

## Start a review

From the target module, run:

```sh
go tool go-harness report domain --diff
go tool go-harness report application --diff
```

- In the domain report, scan the affected slices and their services, repository
  contracts, entities, and values. Follow the links into implementations to see where a change crosses a package boundary.
- In the application report, find the affected App operations, then follow DTO
  and mapping links to check how data enters and leaves the use case.
- Open the declaration's source and its Git diff for implementation details,
  including method bodies. Use a full report for context on nearby code when
  the change view has only a method signature or a link.

## How reports are built

go-harness recognizes the complete architecture from active, type-checked Go
source before applying the report selection. Full reports do no version control
work. Like [checks](reference.md#build-constraints), they honor Go build
constraints and the supplied `--tags`.

Domain reports sort slices by their full path relative to the domain root.
Application reports group concepts under each App. Unchecked directories
selected in a layer each get a subsection linking their active production Go
files. Empty sections are omitted.

The Go snippets are App and Service type definitions, entity and value type
definitions, repository interface definitions, and public App and Service
method signatures. DTOs, sentinels, mappings, and implementations appear as links.

## Full reports and filters

Omit `--diff` to see the full current layer. To narrow it further, pass a
comma-separated list with `--concepts`.

| Report | Concepts |
|---|---|
| `domain` | `service,repo,entity,value,config,unchecked` |
| `application` | `app,dto,mapping,unchecked` |

For example, save a repository contract report under an existing `docs/`
directory with source links relative to the report location.

```sh
go tool go-harness report domain --concepts=repo --link-prefix=../ > docs/repositories.md
```

## What a diff shows

`--diff` filters the completed model to changes against `HEAD`, including
staged and unstaged changes. Use `--base=<commit>` alongside `--diff` to choose
another comparison point. To include a new untracked file, register it in the
index with `git add --intent-to-add -- <path>`.

A snippet appears only when its declaration file changed. A public method can
appear under its owning App or Service with the unchanged type shown as a
link. An implementation change can surface an unchanged repository contract
as a link. Unchecked subsections list only changed production files that are
active in the selected build. Deleted declarations are absent from the model,
so use the Git patch to review removals.
