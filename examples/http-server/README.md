# HTTP server example

A shop API built with `net/http` and checked by the `http_server` plugin. The directories
below `internal/presentation/http` mirror the routes below `/api/v1`.

```text
http/
  handler.go               NewHandler and routes
  handler_get.go           GET  /api/v1
  middleware/              RequireJSON
  orders/
    handler_get.go         GET  /api/v1/orders
    handler_post.go        POST /api/v1/orders
    dto/
    byid/
      handler_get.go       GET  /api/v1/orders/{id}
      lines/
        handler_post.go    POST /api/v1/orders/{id}/lines
        dto/
```

Each handler declares the small `Store` interface that it needs. `internal/store` stands in
for an application layer and is unchecked.

Run these commands from the root of the go-harness repository:

```sh
go tool go-harness --root examples/http-server check
go tool go-harness --root examples/http-server report http_server
go -C examples/http-server test ./...
```

Start the server with `go -C examples/http-server run ./cmd/server`. It listens on
`localhost:8080`.

In a checkout covered by a `go.work` file, set `GOWORK=off`. See the
[`http_server` reference](../../docs/plugins/http-server.md) for all rules.
