package slicetreeentity

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// Callee returns the full name of a called function or method, such as
// "(*net/http.Client).Do". It is empty for other calls.
func Callee(info *types.Info, call *ast.CallExpr) string {
	if function, ok := typeutil.Callee(info, call).(*types.Func); ok {
		return function.FullName()
	}
	return ""
}
