# Architecture conventions

The curated plugins recognize the roles below. Every package they check and every
package-level declaration in it needs one. These conventions describe the defaults. See [Configuration](config.md) for
the rules a module can override.

## Domain

Put a feature in `<domain-root>/<slice>`. Domain slices are flat by default.
Set `max_domain_depth` to allow child slices under their owning slice. The
default of `1` allows only top-level slices, `2` allows one level of children,
and `0` allows unlimited nesting. Technical role directories do not count toward
the depth limit.
A slice's root package matches the directory name.

| Role in an `orders` slice | Directory within the slice | Default package |
|---|---|---|
| Domain operations | Slice root | `orders` |
| Entities | `entity` | `ordersentity` |
| Value types | `value` | `ordersvalue` |
| Config structs | `config` | `ordersconfig` |
| Repository contracts | `repository` | `ordersrepository` |

- Define a non-generic `Service` struct when the slice needs one. Put
  operations in `service.go` or `service_<operation>.go` as methods on
  `Service` or `*Service`. An optional `NewService` returns `Service` or
  `(Service, error)`. Private free helpers are allowed by default.
- Keep entity struct fields unexported and value struct fields exported.
  Repository packages contain named interface definitions.
- Limit config packages to named struct definitions and imports. Aliases,
  other types, constants, variables, functions, and methods are rejected.
- Use named types in signatures and package-level declarations wherever the
  anonymous struct and unnamed interface rules apply. This includes callbacks
  and repository method signatures. Named interfaces may embed named
  interfaces. Inline generic constraints are allowed by default.
- Keep at most one package-level type definition or alias per handwritten
  production file. If a value implements `Validate() error`, propagate
  validation errors from its nested domain-value fields and validate
  domain-value elements in arrays and slices.

Services can accept an aggregate root in an exported parameter by default.
Mark the original entity type with the root directive in its doc comment.
Aliases and containers preserve the underlying entity identity.

```go
// Order owns the state of one order.
//
//goharness:domain:rootentity
type Order struct {
    id int
}
```

## Application

Put each App directly under `<application-root>/<feature>`, with matching
directory and package names. Use `dto` and `mapping` subpackages when needed.

- Define a non-generic `App` and a `NewApp` constructor in `app.go`. Return
  `App` or `(App, error)`.
- Put use cases in `app_<use_case>.go`. Each production use-case file needs
  an exported method, and each exported method includes the UpperCamelCase
  use-case name. For example, put `ReadOrderStatus` in `app_order_status.go`.
  A file with an explicit build constraint can use one final variant suffix
  such as `app_order_status_preview.go`.
- Start exported operations with direct validation guards for domain-value
  inputs and nested fields, in declaration order. Return the validation
  error and zero values for other results.
- Use explicit structs, interfaces, and permitted enums in `dto`. For an
  error sentinel, use `var ErrUnavailable = errors.New("unavailable")` in
  `dto/errors.go` with the unaliased standard-library `errors` import.
- Keep `mapping` packages to free functions and imports. Declare mapper
  constants inside functions.

## Enums

go-harness recognizes enums from resolved package-level constants of a
locally defined integer or string type. An `iota` group, or a group with
multiple distinct values and at least one named member, identifies an enum.
Place domain enums in `value` and application enums in `dto`.

By default, reserve the Go zero value and provide
`MarshalText() ([]byte, error)` on the enum value and
`UnmarshalText([]byte) error` on its pointer. Handwritten and generated
methods qualify. The `enums` plugin enforces these rules, also in unchecked packages.
