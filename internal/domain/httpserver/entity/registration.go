package httpserverentity

import "go/ast"

// Registration is a call that adds a route to a ServeMux.
type Registration struct {
	call               *ast.CallExpr
	pattern, operation string
}

func NewRegistration(call *ast.CallExpr, pattern, operation string) Registration {
	return Registration{call: call, pattern: pattern, operation: operation}
}
func (e Registration) Call() *ast.CallExpr { return e.call }

// Pattern is empty if it is not constant.
func (e Registration) Pattern() string { return e.pattern }

// Operation is the Handler method, or empty if the call does not use exactly one.
func (e Registration) Operation() string { return e.operation }
