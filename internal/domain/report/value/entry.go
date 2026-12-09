package reportvalue

import "go/ast"

type Entry struct {
	Name, File, Package string
	Line                int
	Snippet             ast.Node
	Modified            bool
	Children            []Entry
	References          []Entry
}
