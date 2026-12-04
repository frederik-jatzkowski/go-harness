package modelvalue

import (
	"go/ast"
	"go/token"
	"go/types"
)

type Declaration struct {
	Name, Signature, Comment, File, ImportPath, Receiver string
	Position                                             token.Position
	Node                                                 ast.Node
	Group                                                *ast.GenDecl
	AST                                                  *ast.File
	Type                                                 types.Type
	Methods                                              []Method
	Enum                                                 bool
	Function                                             TypedFunction
}
