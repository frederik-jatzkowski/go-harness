package httpserverentity

import (
	"go/ast"
	"go/types"

	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// MiddlewareRule checks a middleware package. Besides middleware, it can export
// functions that read what the middleware stored in the request context.
type MiddlewareRule struct{}

func (MiddlewareRule) Check(role slicetreeentity.Role) []plugin.Finding {
	var findings []plugin.Finding
	for _, d := range role.Declarations() {
		message := ""
		switch node := d.Node.(type) {
		case *ast.TypeSpec:
			if node.Name.IsExported() {
				message = "make the type unexported"
			}
		case *ast.FuncDecl:
			if node.Recv == nil && (node.Name.Name == "init" || node.Name.IsExported() && !middleware(d.Type)) {
				message = "export only functions that are middleware, return middleware, or read a context.Context"
			}
		case *ast.ValueSpec:
			if !d.Enum {
				message = "move the declaration into a function"
			}
		}
		if message != "" {
			findings = append(findings, d.Finding("http-server-middleware", message))
		}
	}
	return findings
}

func middleware(typ types.Type) bool {
	signature, ok := typ.(*types.Signature)
	if !ok {
		return false
	}
	if wraps(signature) {
		return true
	}
	if signature.Params().Len() > 0 && types.Unalias(signature.Params().At(0).Type()).String() == "context.Context" {
		return true
	}
	if signature.Results().Len() != 1 {
		return false
	}
	result, ok := signature.Results().At(0).Type().Underlying().(*types.Signature)
	return ok && wraps(result)
}

func wraps(signature *types.Signature) bool {
	const handler = "net/http.Handler"
	return signature.Params().Len() == 1 && signature.Results().Len() == 1 &&
		types.Unalias(signature.Params().At(0).Type()).String() == handler && types.Unalias(signature.Results().At(0).Type()).String() == handler
}
