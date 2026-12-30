# Configuration

go-harness loads `go-harness.yaml` from the target module by default. Use
`--config` to select a different file. Unknown keys and values of the wrong
type fail configuration loading.

## Example

```yaml
architecture:
  layers:
    domain:
      path: internal/domain
      max_domain_depth: 0
      unchecked:
        - "**/settings/**"
    application:
      path: internal/application
  unchecked:
    - cmd/**
    - internal/infrastructure/**
    - internal/presentation/**

skill:
  permissions:
    service_definition: confirm
    service_public_api: confirm
    service_private_api: free
    aggregate_root_existence: avoid
    mapping_definition: ""
```

Both layers are optional. A configured layer needs a clean, module-relative
`path` to an existing directory. Layer roots cannot overlap.

## Unchecked paths

`architecture.unchecked` paths are relative to the module root. A layer's
`unchecked` paths are relative to that layer. Both default to an empty list.
A bare path matches one package. A whole `**` segment matches zero or more
directories, so `**/settings/**` matches a settings directory and its
descendants. Selectors may not overlap, including across module and layer
lists. The module-wide enum rules still apply in unchecked packages.

## Domain options

Keys are relative to `architecture.layers.domain`.

| Key | Default | Effect |
|---|---|---|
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

A top-level slice has depth 1, and its child has depth 2. Technical role
directories (`entity`, `value`, `repository`, and `config`) do not count toward
slice depth. The domain root is depth 0. Unchecked packages remain exempt from
layout rules.

To migrate an existing configuration, replace `recursive_slices: false` with
`max_domain_depth: 1` (or omit the setting), and `recursive_slices: true` with
`max_domain_depth: 0`. The previous key is no longer accepted.

The repository rules have no configurable options.

## Application options

Keys are relative to `architecture.layers.application`.

| Key | Default | Effect |
|---|---|---|
| `rules.app.allow_constructor_error` | `true` | Allow `NewApp` to return `(App, error)`. |
| `rules.app.require_use_case_name_in_exported_methods` | `true` | Require exported operations in use-case files to include the use-case name. |
| `rules.app.require_domain_input_validation` | `true` | Check for leading domain-value validation guards in exported App operations. |
| `rules.dto.allow_enum_types` | `true` | Allow recognized enums in DTO packages. |
| `rules.dto.allow_error_sentinels` | `true` | Allow canonical `errors.New` sentinels in `dto/errors.go`. |

The mapping rules have no configurable options.

## Module-wide enum options

Keys are relative to `architecture.enums`.

| Key | Default | Effect |
|---|---|---|
| `reserve_zero_value` | `true` | Require the Go zero value to be reserved. |
| `require_text_marshaling` | `true` | Require the standard text marshal and unmarshal signatures. |

See the [conventions](conventions.md#enums) for enum recognition and placement.

## Skill permissions

Set `skill.permissions` to generate agent guidance. With a configured domain
layer, omitted `config_existence` and `config_definition` both default to
`confirm`. Other omitted keys skip the item. Set a permission to an explicit
empty string (`""`) to skip that item, including one with a default.
Unknown keys and nonempty values outside the table below fail configuration
loading. Architecture checks use the `architecture` rules.

| Value | Agent behavior |
|---|---|
| `free` | Make the decision within the architecture rules and the user's request. |
| `confirm` | Obtain explicit approval, preferably by showing the exact change in a plan snippet. Use the ask tool for decisions that need to be resolved separately. |
| `avoid` | Make the specific change only when the user explicitly requests it. If a broader task depends on it, explain the dependency and wait for an explicit request. |

Join a concept prefix and an axis with an underscore. For example,
`entity_private_api` governs private entity operations.

| Concept prefix | Supported axes |
|---|---|
| `domain_slice` | `existence`, `definition` |
| `service` | `existence`, `definition`, `public_api`, `private_api` |
| `repository` | `existence`, `definition`, `public_api` |
| `aggregate_root` | `existence`, `definition` |
| `entity` | `existence`, `definition`, `public_api`, `private_api` |
| `value_object` | `existence`, `definition`, `public_api`, `private_api` |
| `config` | `existence`, `definition` |
| `app` | `existence`, `definition`, `public_api`, `private_api` |
| `use_case` | `existence`, `definition` |
| `dto` | `existence`, `definition` |
| `dto_error_sentinel` | `existence`, `definition` |
| `mapping` | `existence`, `definition` |
| `enum` | `existence`, `definition` |
| `unchecked_package` | `existence`, `definition` |

Existence covers introducing or removing the concept. Definition covers its
declaration, state, invariants, ownership, or dependencies. Public and private
API axes cover the corresponding operations, including their names,
signatures, and behavior.

Apply each configured permission to its part of the change. For example,
changing an App dependency and its exported constructor signature applies both
`app_definition` and `app_public_api`. One explicit approval can cover both
when the plan shows both decisions.
