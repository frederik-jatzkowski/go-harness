package cobralayerentity

import "go/ast"

// commandLiteral is a cobra.Command in the source.
type commandLiteral struct {
	node        *ast.CompositeLit
	use         string
	constructor bool
}
