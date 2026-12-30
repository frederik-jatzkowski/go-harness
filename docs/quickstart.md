# Check your first module

This example builds a small `orders` feature, finds an architecture violation,
fixes it, and generates a report and an agent skill.

## Set up the module

Use Go 1.27.1 or later. In a new directory, run:

```sh
go mod init example.com/shop
go get -tool github.com/frederik-jatzkowski/go-harness/cmd/go-harness@latest
```

In an existing module, run only the second command. It records go-harness in `go.mod`,
so contributors and CI use the same version.

Create `go-harness.yaml` in the module root:

```yaml
architecture:
  layers:
    domain:
      path: internal/domain
```

## Add a feature

A feature is a directory, or slice, under the domain root. Its entities live in an
`entity` package named after the slice.

Create `internal/domain/orders/entity/order.go`:

```go
package ordersentity

// Order owns the state of one order.
type Order struct {
	id   int
	paid bool
}

// Pay marks the order as paid.
func (o *Order) Pay() { o.paid = true }
```

Operations belong to the slice's `Service`. Create `internal/domain/orders/service.go`:

```go
package orders

import ordersentity "example.com/shop/internal/domain/orders/entity"

// Service implements order operations.
type Service struct{}

// Pay records the payment of an order.
func (Service) Pay(order *ordersentity.Order) { order.Pay() }
```

## Find and fix a violation

```sh
go tool go-harness check
```

The command exits with status 1 and prints one finding. Yours starts with the absolute
path of your module.

```text
/path/to/shop/internal/domain/orders/service.go:9:16: [service-aggregate-root] Pay parameter 1 uses ordersentity.Order; pass an aggregate root, an ID, or a domain value
```

Exported Service methods accept only entities that are marked as aggregate roots. `Order`
owns its own consistency boundary, so mark it in `order.go`:

```go
// Order owns the state of one order.
//
//goharness:domain:rootentity
type Order struct {
	id   int
	paid bool
}
```

Run the check again. It prints nothing and exits with status 0.

## Read the report

```sh
go tool go-harness report domain
```

The report is Markdown with links into the source. This is its `service` section:

````markdown
### service

- [`Service`](<internal/domain/orders/service.go#L6>)

  ```go
  // Service implements order operations.
  type Service struct{}
  ```

  - [`Pay`](<internal/domain/orders/service.go#L9>)

    ```go
    // Pay records the payment of an order.
    func (Service) Pay(order *ordersentity.Order)
    ```
````

In a Git repository, add `--diff` to see only what your working tree changes.

## Generate a skill for coding agents

```sh
mkdir -p .agents/skills/backend-architecture
go tool go-harness skill generate --name backend-architecture --use "Use when changing Go backend declarations." > .agents/skills/backend-architecture/SKILL.md
```

Use the skill directory your agent reads. The skill describes the rules in your
`go-harness.yaml`, so regenerate it whenever that file changes.

On Windows, run these commands in Git Bash or PowerShell 7. Redirecting with `>` in
Windows PowerShell 5.1 can save the file as UTF-16.

## Apply it to an existing module

1. Point `architecture.layers` at the directories you already have. Leave out a layer you do not use.
2. List packages outside the layers, such as `cmd/**` or `internal/infrastructure/**`,
   under `architecture.unchecked`. Every other package needs a recognized role.
3. Run the check and work through the findings with the [rule reference](reference.md#rules).
   [Configuration](config.md) shows which rules you can relax.
4. [Run the check in CI](ci.md).
