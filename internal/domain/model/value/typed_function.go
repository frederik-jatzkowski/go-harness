package modelvalue

import (
	"go/ast"
	"go/types"
)

type TypedFunction struct {
	Syntax *ast.FuncDecl
	Info   *types.Info
}
