# enums

The `enums` plugin makes enums safe to store and transfer: an unset value is distinguishable, and
values are written as text. It owns no directory and checks the whole module, including
[unchecked](../config.md#unchecked-paths) packages.

```yaml
plugins:
  enums: {}
```

## Conventions

### What counts as an enum

go-harness recognizes enums from package-level constants of a locally defined integer or string
type. A constant group that uses `iota`, or one with several distinct values and at least one
named member, identifies an enum.

### What an enum needs

- Reserve the Go zero value for an unset enum, for example with `_ Kind = iota`.
- Provide `MarshalText() ([]byte, error)` on the value and `UnmarshalText([]byte) error` on its
  pointer. Handwritten and generated methods qualify.

### Where enums belong

The [`domain`](domain.md) plugin expects enums in `value` packages, and the
[`application`](application.md) plugin in `dto` packages. They report `enum-location` for others,
even if the `enums` plugin is not enabled.

## Options

| Key | Default | Effect |
|---|---|---|
| `reserve_zero_value` | `true` | Require the Go zero value to be reserved. |
| `require_text_marshaling` | `true` | Require the standard text marshal and unmarshal signatures. |

The plugin has no `path` and no `unchecked` option.

## Rules

| Rule | How to fix it |
|---|---|
| `enum-zero` | Reserve the zero value for an unset enum. |
| `enum-marshal` | Implement `MarshalText` and `UnmarshalText`. |

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.

| Key | Governs whether an agent may |
|---|---|
| `enum_existence` | introduce or remove enum types |
| `enum_definition` | change enum type names, membership, member names, or underlying values |

## Limits

The plugin does not provide a report.
