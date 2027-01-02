# cobra

The `cobra` plugin organizes command-line interfaces built with
[cobra](https://github.com/spf13/cobra). Each subcommand has a package in the directory of its
parent command.

The repository contains a [runnable example](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples/cobra).

```yaml
plugins:
  cobra:
    path: internal/presentation/cli
    max_command_depth: 3
```

## Layout

The root directory contains the root command. Each subcommand is a directory of its parent.

```text
internal/presentation/cli/
  command.go               shop
  orders/
    command.go             shop orders
    dryrun/
      command.go           shop orders dry-run
      command_run.go
```

Every directory between the root and a command needs its own command, even if it only groups its
children. Nesting has no limit by default.

## Conventions

### Files and types

- **Main file:** `command.go` contains `NewCommand` and, if needed, the `Command` struct. It can
  also declare interfaces for dependencies.
- **Names:** the package is named after its directory. Directories are compared with commands
  without case, `-`, `_`, and `.`, so `dry-run` belongs in `dryrun`. If the name
  is a Go keyword, append an underscore, as in `import_`. A name that starts
  with a digit is not a valid package name, so mark its package as unchecked.
- **No package state:** constants, variables, and `init` functions are not allowed.

### Commands

- `NewCommand` in `command.go` creates the only `cobra.Command` of the package. `Use` is a
  constant that starts with the name of the directory. The root command can have any name.
- A `Command` struct holds dependencies and flag values. Commands that only group others can
  omit it.
- Each `command_<step>.go` contains an unexported method with the name of the step, such as
  `run`.
- `NewCommand` calls `NewCommand` of each direct child.
- Use `RunE` and the other callbacks that return errors. `os.Exit`, `log.Fatal`, and
  `cobra.CheckErr` are findings, so that errors reach `main`.

## Options

| Key | Default | Effect |
|---|---|---|
| `path` | `internal/presentation/cli` | Directory of the root command. |
| `unchecked` | none | [Paths](../config.md#unchecked-paths) below `path` that are exempt from the rules. |
| `max_command_depth` | `0` | Maximum number of subcommand names after the root command. Use `0` for no limit. |

## Rules

| Rule | How to fix it |
|---|---|
| `cobra-layout` | Add a package to every directory above a command, and stay within `max_command_depth`. |
| `cobra-filename` | Use `command.go` or `command_<step>.go`. |
| `cobra-declaration` | Keep only `Command`, `NewCommand`, methods of `Command`, and interfaces for dependencies. Return only `*cobra.Command` from `NewCommand`. |
| `cobra-operation` | Put an unexported method with the name of the step in the file. |
| `cobra-wiring` | Call `NewCommand` of the child named in the message. |
| `cobra-use` | Create one `cobra.Command` in `NewCommand`, and start `Use` with the name of the directory. |
| `cobra-run` | Use the callback that returns an error, and return errors instead of exiting. |

## Report

```sh
go tool go-harness report cobra
```

The report is a list of all commands. It has one section per command, with its usage line, its
constructor, and links to its steps.

Concepts for `--concepts`: `command`, `unchecked`.

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.

| Key | Governs whether an agent may |
|---|---|
| `command_existence` | introduce or remove commands |
| `command_definition` | change command names, arguments, dependencies, or behavior |
| `flag_existence` | introduce or remove command-line flags |
| `flag_definition` | change flag names, types, defaults, or meanings |

## Limits

- A module can check one command-line interface, because the plugin has one root directory.
- Other packages can still use cobra directly.
