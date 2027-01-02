# Custom plugin example

This module checks itself with the curated `domain` plugin and its own
[`imports`](tools/go-harness/imports/plugin.go) plugin, which denies imports per directory.

Run it from this directory. In a checkout covered by a `go.work` file, set `GOWORK=off`.

```sh
go tool -C tools/go-harness go-harness --root ../.. check
go tool -C tools/go-harness go-harness --root ../.. report imports
```

The check exits with status 1, because the order service deliberately imports `net/http`.

In your own repository, drop the `replace` directive from
[`tools/go-harness/go.mod`](tools/go-harness/go.mod). See
[Writing plugins](../../docs/plugins/custom.md) for a walkthrough.
