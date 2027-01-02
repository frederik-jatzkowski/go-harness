# http_server

The `http_server` plugin organizes `net/http` handlers so that directories mirror the route and
each HTTP method has its own file. It checks that every registered pattern matches its place.

The repository contains a [runnable example](https://github.com/frederik-jatzkowski/go-harness/tree/main/examples/http-server).

```yaml
plugins:
  http_server:
    path: internal/presentation/http
    base_path: /api/v1
    max_route_depth: 4
```

## Layout

Directories mirror the route. A wildcard segment `{id}` has the directory `byid`.

```text
internal/presentation/http/
  handler.go               Handler, NewHandler, Register
  middleware/
  orders/
    handler.go
    handler_get.go         GET  /orders
    handler_post.go        POST /orders
    dto/
    byid/
      handler.go
      handler_get.go       GET  /orders/{id}
```

Every directory between the root and a handler needs its own `Handler`, even if it only registers
its children. Nesting has no limit by default. `dto` and `middleware` do not count toward depth.

## Conventions

### Files and types

- **Main file:** `handler.go` contains the `Handler` struct, `NewHandler`, and `Register`. It can
  also declare interfaces for dependencies. `NewHandler` returns `Handler` or
  `(Handler, error)`.
- **Operations:** helpers are unexported methods of `Handler`.
- **Names:** the package is named after its directory. Directories are compared with routes
  without case, `-`, `_`, and `.`, so `/line-items` belongs in `lineitems`. If the
  name is a Go keyword, `dto`, or `middleware`, append an underscore, as in `import_`. A name that starts
  with a digit is not a valid package name, so mark its package as unchecked.
- **No package state:** constants, variables, and `init` functions are not allowed.

### Routes

- Each `handler_<method>.go` exports one method with the name of the HTTP method, such as
  `Get(http.ResponseWriter, *http.Request)`.
- `Register(*http.ServeMux)` in `handler.go` registers each of these methods once and calls
  `Register` of each direct child.
- Patterns are constants with the method and the full path, such as `"GET /orders/{id}"`.
  They must match the directory and the filename. Hosts and trailing slashes are not
  supported. Use `/{$}` for the root and `{path...}` in the directory `bypath` for a catch-all.
- `dto` contains concrete types, enums, and functions that convert them.
- `middleware` exports functions with the signature `func(http.Handler) http.Handler`,
  functions that return one, and functions that read a `context.Context`. Apply middleware in
  `Register`.

```go
func (h Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders", h.Get)
	mux.Handle("POST /orders", middleware.RequireJSON(http.HandlerFunc(h.Post)))
	h.byID.Register(mux)
}
```

If all routes share a prefix, set `base_path: /api/v1` instead of creating directories for it.

## Options

| Key | Default | Effect |
|---|---|---|
| `path` | `internal/presentation/http` | Directory of the root handler. |
| `unchecked` | none | [Paths](../config.md#unchecked-paths) below `path` that are exempt from the rules. |
| `max_route_depth` | `0` | Maximum number of route segments below `base_path`. Use `0` for no limit. |
| `base_path` | `/` | Path that all routes start with. It has no directory. |

## Rules

| Rule | How to fix it |
|---|---|
| `http-server-layout` | Add a package to every directory above a handler, keep `dto` and `middleware` free of other packages, and stay within `max_route_depth`. |
| `http-server-filename` | Use `handler.go` or `handler_<method>.go` with an HTTP method. |
| `http-server-declaration` | Keep only `Handler`, `NewHandler`, methods of `Handler`, and interfaces for dependencies. Put exported methods other than `Register` in their own file. |
| `http-server-operation` | Export exactly one method with the name of the file and the handler signature. |
| `http-server-wiring` | Call `Register` of the child named in the message. |
| `http-server-route` | Register each method once in `Register`, with the constant pattern that matches its directory and file. |
| `http-server-middleware` | Export only middleware, functions that return middleware, and functions that read a context. |
| `http-server-dto` | Use concrete types, enums, and functions. |

## Report

```sh
go tool go-harness report http_server
```

The report is a list of all routes. It has one section per path, with the pattern and signature
of each operation and links to DTOs and middleware.

Concepts for `--concepts`: `route`, `dto`, `middleware`, `unchecked`.

## Skill permissions

Set these keys under `permissions` in the plugin's block to `free`, `confirm`, or `avoid`. See
[Skill permissions](../config.md#skill-permissions) for their meaning.

| Key | Governs whether an agent may |
|---|---|
| `handler_existence` | introduce or remove HTTP handler packages |
| `handler_definition` | change Handler fields, dependencies, or constructors |
| `route_existence` | introduce or remove routes |
| `route_definition` | change route paths, HTTP methods, status codes, or behavior |
| `dto_existence` | introduce or remove request and response types of the HTTP server |
| `dto_definition` | change request and response types of the HTTP server |
| `middleware_existence` | introduce or remove HTTP middleware |
| `middleware_definition` | change middleware behavior or the routes it applies to |

## Limits

- A module can check one HTTP server, because the plugin has one root directory.
- Hosts in patterns and subtree patterns with a trailing slash are not supported.
- Other packages can still use `net/http` directly.
