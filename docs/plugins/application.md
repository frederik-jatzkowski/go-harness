# application

The `application` plugin gives each feature one App whose methods are the use cases, with
optional packages for data transfer objects (DTOs) and mappings.

```yaml
plugins:
  application:
    path: internal/application
```

## Layout

```text
internal/application/
  orders/
    app.go                 App, NewApp
    app_order_status.go    the use case ReadOrderStatus
    dto/
    mapping/
```

Put each App directly under `<path>/<feature>`, with matching directory and package names. Apps
do not nest.

## Conventions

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

A type is a domain value if the [`domain`](domain.md) plugin is enabled and the type is declared in
a `value` package. Without that plugin, go-harness does not check input validation.

## Options

| Key | Default | Effect |
|---|---|---|
| `path` | required | Directory of the application layer. |
| `unchecked` | none | [Paths](../config.md#unchecked-paths) below `path` that are exempt from the rules. |
| `rules.app.allow_constructor_error` | `true` | Allow `NewApp` to return `(App, error)`. |
| `rules.app.require_use_case_name_in_exported_methods` | `true` | Require exported operations in use-case files to include the use-case name. |
| `rules.app.require_domain_input_validation` | `true` | Check for leading domain-value validation guards in exported App operations. |
| `rules.dto.allow_enum_types` | `true` | Allow recognized enums in DTO packages. |
| `rules.dto.allow_error_sentinels` | `true` | Allow canonical `errors.New` sentinels in `dto/errors.go`. |

The mapping rules have no options.

## Rules

| Rule | How to fix it |
|---|---|
| `application-layout` | Use an App directory with optional `dto` and `mapping` packages. |
| `app` | Define one `App` and one `NewApp`, and make every other function an App method. |
| `app-filename` | Name the file `app.go` or `app_<use_case>.go`. |
| `app-use-case` | Export a method that includes the use-case name from the filename. |
| `application-input-validation` | Start the method with the `Validate()` guard named in the message. |
| `dto` | Use an explicit struct or interface, a permitted enum, or an error sentinel in `errors.go`. |
| `mapping` | Use a free function. |
| `enum-location` | Move the enum to a `dto` package. |

## Report

```sh
go tool go-harness report application
```

The report has one section per App, with its type definition and the signatures of its use
cases. DTOs, error sentinels, and mappings appear as links.

Concepts for `--concepts`: `app`, `dto`, `mapping`, `unchecked`.

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.

| Key | Governs whether an agent may |
|---|---|
| `app_existence` | introduce or remove Apps |
| `app_definition` | change App type declarations, fields, dependencies, or use-case ownership |
| `app_public_api` | add, change, or remove exported App constructors or methods |
| `app_private_api` | add, change, or remove unexported App methods or helpers |
| `use_case_existence` | introduce or remove application use cases |
| `use_case_definition` | change use-case names, responsibilities, business inputs, or outcomes |
| `dto_existence` | introduce or remove DTO types |
| `dto_definition` | change DTO names, fields, tags, or request and response shapes |
| `dto_error_sentinel_existence` | introduce or remove DTO error sentinels |
| `dto_error_sentinel_definition` | change DTO error sentinel names, messages, or meanings |
| `mapping_existence` | introduce or remove mapping functions |
| `mapping_definition` | change mapping names, signatures, or conversions |
