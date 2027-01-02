# Cobra example

A command-line tool built with cobra and checked by the `cobra` plugin. The directories
below `internal/presentation/cli` mirror the command tree.

```text
cli/
  command.go               shop
  orders/
    command.go             shop orders
    dryrun/
      command.go           shop orders dry-run
      command_run.go
    import_/
      command.go           shop orders import
      command_parse.go
      command_run.go
```

`import` is a Go keyword, so its directory ends with an underscore.

Run these commands from the root of the go-harness repository:

```sh
go tool go-harness --root examples/cobra check
go tool go-harness --root examples/cobra report cobra
go -C examples/cobra test ./...
```

Try it with `go -C examples/cobra run ./cmd/shop orders dry-run tea --quantity 2`.

In a checkout covered by a `go.work` file, set `GOWORK=off`. See the
[`cobra` reference](../../docs/plugins/cobra.md) for all rules.
