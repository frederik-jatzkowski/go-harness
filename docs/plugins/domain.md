# domain

The `domain` plugin organizes business logic into slices. Each slice can have a Service with
operations, and supporting packages for entities, values, config structs, and repository
contracts.

```yaml
plugins:
  domain:
    path: internal/domain
    max_domain_depth: 2
```

## Layout

Put a feature in `<path>/<slice>`. A slice's root package matches the directory name.

| Role in an `orders` slice | Directory within the slice | Default package |
|---|---|---|
| Domain operations | Slice root | `orders` |
| Entities | `entity` | `ordersentity` |
| Value types | `value` | `ordersvalue` |
| Config structs | `config` | `ordersconfig` |
| Repository contracts | `repository` | `ordersrepository` |

A top-level slice has depth 1, and its child has depth 2. The supporting directories do not
count, and neither does the domain root. By default, slices do not nest. Set `max_domain_depth`
to allow child slices in the directory of their owner, such as `orders/shipping`.

## Conventions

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

### Aggregate roots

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

### Enums

Declare [enums](enums.md#what-counts-as-an-enum) in `value` packages.

### Domain values in other plugins

If the [`application`](application.md) plugin is also enabled, it checks that Apps validate
inputs whose types come from `value` packages.

## Options

| Key | Default | Effect |
|---|---|---|
| `path` | required | Directory of the domain layer. |
| `unchecked` | none | [Paths](../config.md#unchecked-paths) below `path` that are exempt from the rules. |
| `max_domain_depth` | `1` | Maximum slice nesting depth. Use `0` for unlimited nesting. Negative values are invalid. |
| `domain_prefixed_packages` | `true` | Require names like `ordersentity` and `ordersconfig` using the immediate slice name. Set to `false` for `entity`, `value`, `config`, and `repository`. |
| `allow_anonymous_structs` | `false` | Allow inline structs in package-level signatures, including callbacks and named function types. Named struct fields and function bodies are outside this rule. |
| `allow_unnamed_interfaces` | `false` | Allow inline interfaces in package-level declarations and signatures. Generic constraints have a separate option. |
| `allow_unnamed_constraints` | `true` | Allow inline generic constraints. |
| `rules.max_types_per_file` | `1` | Limit package-level types and aliases per handwritten production file. Use `0` to disable the limit. |
| `rules.require_slice_readme` | `false` | Require a regular `README.md` for each slice, including slices without Go files. |
| `rules.service.allow_private_helpers` | `true` | Allow private free functions in Service packages. |
| `rules.service.allow_constructor_error` | `true` | Allow `NewService` to return `(Service, error)`. |
| `rules.service.allow_non_root_entity_args` | `false` | Allow non-root entities in exported Service parameters. |
| `rules.entity.field_visibility` | `unexported` | Require entity fields to be `exported` or `unexported`. |
| `rules.value.field_visibility` | `exported` | Require value fields to be `exported` or `unexported`. |
| `rules.value.require_nested_value_validation` | `true` | Check nested domain-value validation in existing `Validate() error` methods. |

The repository rules have no options.

## Rules

| Rule | How to fix it |
|---|---|
| `domain-layout` | Move the package to a slice root or one of its supporting directories. Keep slice nesting within `max_domain_depth`. |
| `rootentity` | Attach the directive once, to an original entity type. |
| `service` | Keep only `Service`, `NewService`, Service methods, and permitted private helpers in the package. |
| `service-filename` | Name the file `service.go` or `service_<operation>.go`. |
| `service-aggregate-root` | Accept an aggregate root, an ID, or a domain value. |
| `entity` | Match the configured field visibility. Move interfaces to the `repository` package. |
| `value` | Match the configured field visibility. Move interfaces to the `repository` package. |
| `repository` | Declare an explicit named interface. |
| `domain-signature` | Replace the anonymous struct with a named type. |
| `domain-interface` | Replace the inline interface with a named one. |
| `domain-constraint` | Replace the inline type constraint with a named one. |
| `domain-type-count` | Move the type to its own file. |
| `domain-validation` | Validate the nested domain value in `Validate`. |
| `domain-readme` | Add a `README.md` to the slice. |
| `enum-location` | Move the enum to a `value` package. |

## Report

```sh
go tool go-harness report domain
```

The report has one section per slice, sorted by its path. It shows the definitions of Services,
entities, values, and repository interfaces, and the signatures of public Service methods.
Everything else appears as a link.

Concepts for `--concepts`: `service`, `repo`, `entity`, `value`, `config`, `unchecked`.

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.
`config_existence` and `config_definition` default to `confirm`. The other keys have no default.

| Key | Governs whether an agent may |
|---|---|
| `domain_slice_existence` | introduce or remove domain slices |
| `domain_slice_definition` | rename or move domain slices, or change their scope, nesting, or ownership |
| `service_existence` | introduce or remove Services |
| `service_definition` | change Service type declarations, fields, or dependencies |
| `service_public_api` | add, change, or remove exported Service constructors or methods |
| `service_private_api` | add, change, or remove unexported Service methods or helpers |
| `repository_existence` | introduce or remove repository contracts |
| `repository_definition` | rename repository interfaces or change their responsibility |
| `repository_public_api` | add, change, or remove repository operations, including operations inherited through embedding |
| `aggregate_root_existence` | designate an entity as an aggregate root or remove that designation |
| `aggregate_root_definition` | change which entities an aggregate root owns or which invariants it protects |
| `entity_existence` | introduce or remove entity types |
| `entity_definition` | change entity names, identities, fields, relationships, or invariants |
| `entity_public_api` | add, change, or remove exported entity operations |
| `entity_private_api` | add, change, or remove unexported entity operations or helpers |
| `value_object_existence` | introduce or remove value types |
| `value_object_definition` | change value type names, representations, fields, or invariants |
| `value_object_public_api` | add, change, or remove exported value operations |
| `value_object_private_api` | add, change, or remove unexported value operations or helpers |
| `config_existence` | introduce or remove domain config structs |
| `config_definition` | change domain config struct names, placement, fields, field types, or tags |
