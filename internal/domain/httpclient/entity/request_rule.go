package httpcliententity

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// RequestRule checks how clients create and send requests.
type RequestRule struct{}

func (RequestRule) Check(client slicetreeentity.Slice) []plugin.Finding {
	var findings []plugin.Finding
	methods := []string{"get", "head", "post", "put", "patch", "delete", "connect", "options", "trace"}
	files := map[string]string{}
	for _, operation := range client.Operations("client") {
		if !slices.Contains(methods, operation.Name()) {
			findings = append(findings, plugin.Finding{Position: token.Position{Filename: operation.File().Path}, Rule: "http-client-filename", Message: "name the file after an HTTP method, such as client_get.go"})
			continue
		}
		files[operation.File().Path] = strings.ToUpper(operation.Name())
		if method, ok := operation.Method("Client"); ok && !acceptsContext(method.Type) {
			findings = append(findings, method.Finding("http-client-operation", "accept a context.Context as the first parameter"))
		}
	}
	shortcuts := []string{"Get", "Head", "Post", "PostForm"}
	client.Inspect(func(d plugin.Declaration, info *types.Info, node ast.Node) {
		report := func(message string) {
			findings = append(findings, client.Finding(node, "http-client-request", message))
		}
		wrong := func(method string) bool {
			expected, ok := files[d.File]
			return ok && method != expected
		}
		switch node := node.(type) {
		case *ast.Ident:
			object := info.Uses[node]
			if object == nil || object.Pkg() == nil || object.Pkg().Path() != "net/http" {
				return
			}
			if node.Name == "DefaultClient" {
				report("use the *http.Client passed to the constructor")
			}
			if method, ok := object.(*types.Const); ok && strings.HasPrefix(node.Name, "Method") && wrong(constant.StringVal(method.Val())) {
				report("use the HTTP method that the file is named after")
			}
		case *ast.CallExpr:
			name := slicetreeentity.Callee(info, node)
			for _, shortcut := range shortcuts {
				if name == "net/http."+shortcut || name == "(*net/http.Client)."+shortcut {
					report("create the request with http.NewRequestWithContext")
				}
			}
			if name == "net/http.NewRequest" {
				report("use http.NewRequestWithContext")
			}
			if name == "net/http.NewRequestWithContext" && len(node.Args) > 1 {
				if literal, ok := ast.Unparen(node.Args[1]).(*ast.BasicLit); ok && wrong(constant.StringVal(info.Types[literal].Value)) {
					report("use the HTTP method that the file is named after")
				}
			}
		}
	})
	return findings
}

func acceptsContext(typ types.Type) bool {
	signature, ok := typ.(*types.Signature)
	return ok && signature.Params().Len() > 0 && types.Unalias(signature.Params().At(0).Type()).String() == "context.Context"
}
