package applicationlayerentity

import (
	"go/ast"
	"go/token"
	"path"
	"strings"

	applicationlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type DTORule struct {
	config applicationlayervalue.DTOOptions
}

func NewDTORule(config applicationlayervalue.DTOOptions) DTORule { return DTORule{config: config} }
func (r DTORule) Check(dto DTO) []plugin.Finding {
	d := dto.Declaration()
	if d.Enum && r.config.AllowEnumTypes {
		return nil
	}
	switch node := d.Node.(type) {
	case *ast.TypeSpec:
		switch node.Type.(type) {
		case *ast.StructType, *ast.InterfaceType:
			if !node.Assign.IsValid() {
				return nil
			}
		}
	case *ast.ValueSpec:
		if r.config.AllowErrorSentinels && path.Base(d.File) == "errors.go" && d.Group.Tok == token.VAR && validSentinel(d, node) {
			return nil
		}
	}
	return []plugin.Finding{d.Finding("dto", "use an allowed DTO type or canonical errors.go sentinel")}
}
func validSentinel(d plugin.Declaration, spec *ast.ValueSpec) bool {
	if spec.Type != nil || len(spec.Names) != 1 || len(spec.Values) != 1 || !strings.HasPrefix(d.Name, "Err") || len(d.Name) == 3 {
		return false
	}
	call, ok := spec.Values[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return false
	}
	literal, ok := call.Args[0].(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "New" {
		return false
	}
	qualifier, ok := selector.X.(*ast.Ident)
	if !ok || qualifier.Name != "errors" {
		return false
	}
	for _, imp := range d.AST.Imports {
		if imp.Path.Value == "\"errors\"" && imp.Name == nil {
			return true
		}
	}
	return false
}
