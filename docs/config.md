# Configuration

go-harness loads `go-harness.yaml` from the target module by default. Use
`--config` to select a different file. Unknown keys and values of the wrong
type fail configuration loading.

Coming from the `architecture` format? See [Migrating to plugins](migration.md).

## Example

```yaml
unchecked:
  - cmd/**
  - internal/infrastructure/**
  - internal/presentation/**

permissions:
  unchecked_package_existence: confirm

plugins:
  domain:
    path: internal/domain
    max_domain_depth: 0
    unchecked:
      - "**/settings/**"
    permissions:
      service_definition: confirm
      service_private_api: free
      aggregate_root_existence: avoid
  application:
    path: internal/application
    permissions:
      mapping_definition: ""
  enums: {}
```

| Key | Purpose |
|---|---|
| `plugins` | Enable and configure plugins. At least one is required. |
| `unchecked` | Exempt packages from layer rules. |
| `permissions` | Set the [permissions](#skill-permissions) for unchecked packages. |
| `skill.command` | Set the command shown in the generated skill. Defaults to `go tool go-harness`. |

## Plugins

Listing a plugin enables it. Use an empty block, such as `enums: {}`, for its defaults.
go-harness includes `domain`, `application`, and `enums`. You can also
[write your own](plugins.md).

The `domain` and `application` plugins need a clean, module-relative `path` to an existing
directory. These directories cannot overlap. Once a layer is configured, every package
must belong to a layer or be unchecked.

## Unchecked paths

The `unchecked` paths at the top level are relative to the module root. A layer plugin's
`unchecked` paths are relative to its `path`. Both default to an empty list.
A bare path matches one package. A whole `**` segment matches zero or more
directories, so `**/settings/**` matches a settings directory and its
descendants. Selectors may not overlap, including across the top level and plugins.
Plugins without directories of their own, such as `enums`, still check unchecked packages.

## Domain options

Keys are relative to `plugins.domain`.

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

The repository rules have no configurable options.

## Application options

Keys are relative to `plugins.application`.

| Key | Default | Effect |
|---|---|---|
| `rules.app.allow_constructor_error` | `true` | Allow `NewApp` to return `(App, error)`. |
| `rules.app.require_use_case_name_in_exported_methods` | `true` | Require exported operations in use-case files to include the use-case name. |
| `rules.app.require_domain_input_validation` | `true` | Check for leading domain-value validation guards in exported App operations. |
| `rules.dto.allow_enum_types` | `true` | Allow recognized enums in DTO packages. |
| `rules.dto.allow_error_sentinels` | `true` | Allow canonical `errors.New` sentinels in `dto/errors.go`. |

The mapping rules have no configurable options.

## Enum options

Keys are relative to `plugins.enums`.

| Key | Default | Effect |
|---|---|---|
| `reserve_zero_value` | `true` | Require the Go zero value to be reserved. |
| `require_text_marshaling` | `true` | Require the standard text marshal and unmarshal signatures. |

See the [conventions](conventions.md#enums) for enum recognition and placement.

## Skill permissions

Set `permissions` in a plugin's block to generate agent guidance. With the domain
plugin enabled, omitted `config_existence` and `config_definition` both default to
`confirm`. Other omitted keys skip the item. Set a permission to an explicit
empty string (`""`) to skip that item, including one with a default.
Unknown keys and nonempty values outside the table below fail configuration
loading. Permissions only affect the generated skill, not the checks.

| Value | Agent behavior |
|---|---|
| `free` | Make the decision within the architecture rules and the user's request. |
| `confirm` | Obtain explicit approval, preferably by showing the exact change in a plan snippet. Use the ask tool for decisions that need to be resolved separately. |
| `avoid` | Make the specific change only when the user explicitly requests it. If a broader task depends on it, explain the dependency and wait for an explicit request. |

Join a concept prefix and an axis with an underscore. For example,
`entity_private_api` governs private entity operations.

| Block | Concept prefix | Supported axes |
|---|---|---|
| `plugins.domain.permissions` | `domain_slice` | `existence`, `definition` |
| `plugins.domain.permissions` | `service` | `existence`, `definition`, `public_api`, `private_api` |
| `plugins.domain.permissions` | `repository` | `existence`, `definition`, `public_api` |
| `plugins.domain.permissions` | `aggregate_root` | `existence`, `definition` |
| `plugins.domain.permissions` | `entity` | `existence`, `definition`, `public_api`, `private_api` |
| `plugins.domain.permissions` | `value_object` | `existence`, `definition`, `public_api`, `private_api` |
| `plugins.domain.permissions` | `config` | `existence`, `definition` |
| `plugins.application.permissions` | `app` | `existence`, `definition`, `public_api`, `private_api` |
| `plugins.application.permissions` | `use_case` | `existence`, `definition` |
| `plugins.application.permissions` | `dto` | `existence`, `definition` |
| `plugins.application.permissions` | `dto_error_sentinel` | `existence`, `definition` |
| `plugins.application.permissions` | `mapping` | `existence`, `definition` |
| `plugins.enums.permissions` | `enum` | `existence`, `definition` |
| `permissions` | `unchecked_package` | `existence`, `definition` |

Existence covers introducing or removing the concept. Definition covers its
declaration, state, invariants, ownership, or dependencies. Public and private
API axes cover the corresponding operations, including their names,
signatures, and behavior.

Apply each configured permission to its part of the change. For example,
changing an App dependency and its exported constructor signature applies both
`app_definition` and `app_public_api`. One explicit approval can cover both
when the plan shows both decisions.
