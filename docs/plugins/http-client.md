# http_client

The `http_client` plugin organizes clients of remote APIs built with `net/http`. Directories
follow the resources of the API, and each HTTP method has its own file.

The repository contains a [runnable example](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples/http-client).

```yaml
plugins:
  http_client:
    path: internal/infrastructure/http
    max_resource_depth: 4
```

## Layout

The first directory names the remote API. The directories below it follow its resources in
the same way as for the server.

```text
internal/infrastructure/http/
  payments/
    client.go              Client for the whole API
    invoices/
      client.go
      client_post.go       POST /invoices
      dto/
      byid/
        client.go
        client_get.go      GET  /invoices/{id}
```

Every directory between an API and a resource needs its own `Client`, even if it only creates its
children. The directory of the API has depth 0, and `dto` does not count.

## Conventions

### Files and types

- **Main file:** `client.go` contains the `Client` struct and `NewClient`. It can also declare
  interfaces for dependencies. `NewClient` returns `Client` or `(Client, error)`.
- **Operations:** helpers are unexported methods of `Client`.
- **DTOs:** `dto` contains concrete types, enums, and functions that convert them.
- **Names:** the package is named after its directory. Use `byid` for a path parameter `id`. If
  the name is a Go keyword or `dto`, append an underscore, as in `import_`.
- **No package state:** constants, variables, and `init` functions are not allowed.

### Requests

- Each `client_<method>.go` exports one method with the name of the HTTP method. Its first
  parameter is a `context.Context`.
- Create requests with `http.NewRequestWithContext` and the method of the file.
- Pass an `*http.Client` to the constructor. `http.DefaultClient` and shortcuts such as
  `http.Get` are findings.
- `NewClient` calls `NewClient` of each direct child. Exported fields make calls such as
  `client.Invoices.ByID.Get(ctx, id)` possible.

Request paths are usually built at run time, so go-harness does not compare them with the
directory.

## Options

| Key | Default | Effect |
|---|---|---|
| `path` | `internal/infrastructure/http` | Directory that contains one directory per remote API. |
| `unchecked` | none | [Paths](../config.md#unchecked-paths) below `path` that are exempt from the rules. |
| `max_resource_depth` | `0` | Maximum number of path segments below an API. Use `0` for no limit. |

## Rules

| Rule | How to fix it |
|---|---|
| `http-client-layout` | Put clients in a directory per API, add a package to every directory above a client, keep `dto` free of other packages, and stay within `max_resource_depth`. |
| `http-client-filename` | Use `client.go` or `client_<method>.go` with an HTTP method. |
| `http-client-declaration` | Keep only `Client`, `NewClient`, methods of `Client`, and interfaces for dependencies. Put exported methods in their own file. |
| `http-client-operation` | Export exactly one method with the name of the file, and accept a `context.Context` first. |
| `http-client-wiring` | Call `NewClient` of the child named in the message. |
| `http-client-request` | Create requests with `http.NewRequestWithContext` and the method of the file, and send them with the injected client. |
| `http-client-dto` | Use concrete types, enums, and functions. |

## Report

```sh
go tool go-harness report http_client
```

The report has one section per resource, with the signature of each request and links to DTOs.

Concepts for `--concepts`: `request`, `dto`, `unchecked`.

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.

| Key | Governs whether an agent may |
|---|---|
| `client_existence` | introduce or remove HTTP client packages |
| `client_definition` | change Client fields, dependencies, or constructors |
| `request_existence` | introduce or remove requests to remote APIs |
| `request_definition` | change the path, headers, parameters, or error handling of requests |
| `dto_existence` | introduce or remove request and response types of remote APIs |
| `dto_definition` | change request and response types of remote APIs |

## Limits

- Request paths are not compared with the directory.
- Other packages can still use `net/http` directly.
