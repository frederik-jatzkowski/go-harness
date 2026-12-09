# go-harness

Check a Go module against built-in domain and application conventions, or print
its derived architecture as Markdown.

```sh
go run ./cmd/go-harness check
go run -buildvcs=false ./cmd/go-harness report domain
go run -buildvcs=false ./cmd/go-harness report application --root ../project-archimedes
go run ./cmd/go-harness skill generate --name backend-architecture --use "Use when changing Go backend declarations."
```

The commands accept `--root` and `--config`. Config defaults to
`go-harness.yaml` in the target module. Relative config paths start at that
module. Reports go to stdout. Exit status 1 means recognition or approval
failed. Exit status 2 means invocation, config, parsing, or type loading failed.

`skill generate` prints a complete `SKILL.md` from the effective config.
`--use` sets the discovery description and `--name` sets the skill name.
Save stdout to a skill directory named after the skill. The generator
can run before Go source compiles or passes architecture checks.

The optional `architecture.layers.domain` and `architecture.layers.application`
sections specify module-relative paths. Domain `recursive_slices` defaults to
false. Domain `domain_prefixed_packages` defaults to true, requiring names like
`ordersentity`, `ordersvalue`, and `ordersrepository` based on the immediate
owning slice. Set it to false to require `entity`, `value`, and `repository`.
Domain `allow_anonymous_structs` defaults to false. It rejects inline struct
types in package-level function and method signatures, including repository
methods and named function types. Function bodies and named struct fields are
outside this rule.
Domain `allow_unnamed_interfaces` defaults to false. It rejects inline
interface literals in package-level declarations and signatures. Generic
constraints have their own setting, `allow_unnamed_constraints`, which defaults
to true. Named repository interfaces can still embed other named interfaces.
Function bodies are outside both rules.
Domain `rules.max_types_per_file` defaults to 1. It counts package-level type
definitions and aliases in handwritten production files. Use 0 to disable the
limit.

Domain `rules.require_slice_readme` defaults to false. Enabling it requires a
regular `README.md` in each domain slice. Domain
`rules.value.require_nested_value_validation` defaults to true and checks
that a value's existing `Validate() error` validates nested values and
array or slice elements that are domain values. Application
`rules.app.require_domain_input_validation` defaults to true and requires
leading domain-value validation guards on exported App operations. Both
validation rules use active, type-checked Go source. The DTO sentinel option
allows `ErrName = errors.New("message")` in `dto/errors.go` using the unaliased
standard-library import.

Enum discovery uses resolved package-level constants of locally defined
integer or string types in the active Go build context. An `iota` group or a
group with multiple distinct values and at least one named member identifies
the type as an enum. Domain enums belong in value packages and application
enums in DTO packages. Module-wide `architecture.enums.reserve_zero_value`
and `require_text_marshaling` both default to true. They require a reserved Go
zero value and the standard text marshal and unmarshal method signatures,
including outside configured layers. Run the harness in additional build
contexts to check their enum variants.
Override individual rule settings under the layer's `rules` key. Omitted
settings use defaults. See the expanded Archimedes config for every supported
rule option.

An explicit `unchecked` path covers that package's declarations. Layer-local
selectors start at the layer path. Architecture-wide selectors start at the
module root. A whole `**` segment matches zero or more directory segments.
For example, `**/settings/**` includes the settings directory itself.

A `//goharness:domain:rootentity` doc directive on an original entity type marks
it as an aggregate root. Canonical services may use those roots in exported
parameter signatures by default. Aliases refer back to the original type.

Both `check` and `report` select source with the Go build constraints for the
current platform and the tags passed to `--tags`. The default is an empty
custom tag list. For example, run `go-harness check --tags debug,preview`.
Use one invocation per build configuration. Inactive files are excluded from
syntax checks, type checks, and reports. Active test files follow layout and
naming, with production declaration approval skipped.

The Archimedes settings policies remain in its existing backendcheck tool.

## Layer reports

Use `go-harness report domain` or `go-harness report application` to print one
layer as Markdown. Filter to a subset with a comma-separated concept list.
Domain concepts are `service,repo,entity,value,unchecked`. Application concepts
are `app,dto,mapping,unchecked`. Use `--link-prefix=../` when saving under
`docs/` so source links resolve from the report.

Full reports require no version control. Add `--diff` to filter the current
model to changes against `HEAD`, or supply `--base=<commit>` alongside
`--diff`. Diff reports show a declaration snippet only when its own file
changed. Add new files to the index with `git add --intent-to-add` to include
them. Each directory selected by the layer's unchecked selectors lists its own
production Go files.