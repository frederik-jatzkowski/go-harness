// Package row contains the rows that the orders table returns.
package row

type Order struct {
	ID       int64
	Customer string
	Lines    int
}
