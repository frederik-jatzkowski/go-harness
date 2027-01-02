# HTTP client example

A client for a payments API built with `net/http` and checked by the `http_client` plugin.
The directories below `payments` follow the resources of the remote API.

```text
payments/
  client.go                NewClient for the whole API
  invoices/
    client_post.go         POST /invoices
    dto/
    byid/
      client_get.go        GET  /invoices/{id}
      refunds/
        client_post.go     POST /invoices/{id}/refunds
```

Child clients are exported fields, so a call reads
`client.Invoices.ByID.Refunds.Post(ctx, id)`.

Run these commands from the root of the go-harness repository:

```sh
go tool go-harness --root examples/http-client check
go tool go-harness --root examples/http-client report http_client
go -C examples/http-client test ./...
```

In a checkout covered by a `go.work` file, set `GOWORK=off`. See the
[`http_client` reference](../../docs/plugins/http-client.md) for all rules.
