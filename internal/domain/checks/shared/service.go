package shared

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"go/types"
)

type Service struct{}

func NewService() Service { return Service{} }
func (Service) Finding(d modelvalue.Declaration, rule, message string) modelvalue.Diagnostic {
	return modelvalue.Diagnostic{Position: d.Position, Rule: rule, Message: message}
}
func (Service) NamedStruct(spec *ast.TypeSpec, name string) bool {
	_, ok := spec.Type.(*ast.StructType)
	return ok && spec.Name.Name == name && !spec.Assign.IsValid() && spec.TypeParams == nil
}
func (Service) Constructor(fn *ast.FuncDecl, name string, allowError bool) bool {
	if fn.Type.TypeParams != nil || fn.Type.Results == nil {
		return false
	}
	var results []string
	for _, field := range fn.Type.Results.List {
		id, ok := ast.Unparen(field.Type).(*ast.Ident)
		if !ok {
			return false
		}
		for range max(1, len(field.Names)) {
			results = append(results, id.Name)
		}
	}
	return len(results) == 1 && results[0] == name || allowError && len(results) == 2 && results[0] == name && results[1] == "error"
}
func (Service) FieldVisibility(d modelvalue.Declaration, visibility, role, module string) []modelvalue.Diagnostic {
	var diagnostics []modelvalue.Diagnostic
	spec := d.Node.(*ast.TypeSpec)
	if _, ok := ast.Unparen(spec.Type).(*ast.InterfaceType); ok {
		return []modelvalue.Diagnostic{NewService().Finding(d, role, "put explicit interfaces in the repository package")}
	}
	ast.Inspect(spec.Type, func(node ast.Node) bool {
		structure, ok := node.(*ast.StructType)
		if !ok {
			return true
		}
		for _, field := range structure.Fields.List {
			names := field.Names
			if len(names) == 0 {
				name := embeddedName(field.Type)
				if name == nil || role == "entity" && validEmbedding(d, field, module) {
					continue
				}
				names = []*ast.Ident{name}
			}
			for _, name := range names {
				if name.IsExported() != (visibility == "exported") {
					position := d.Position
					diagnostics = append(diagnostics, modelvalue.Diagnostic{Position: position, Rule: role, Message: "field " + name.Name + " must be " + visibility})
				}
			}
		}
		return true
	})
	return diagnostics
}
func embeddedName(expr ast.Expr) *ast.Ident {
	switch node := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return node
	case *ast.SelectorExpr:
		return node.Sel
	case *ast.StarExpr:
		return embeddedName(node.X)
	case *ast.IndexExpr:
		return embeddedName(node.X)
	case *ast.IndexListExpr:
		return embeddedName(node.X)
	}
	return nil
}
func validEmbedding(d modelvalue.Declaration, field *ast.Field, module string) bool {
	generic, ok := field.Type.(*ast.IndexExpr)
	if !ok {
		return false
	}
	selector, ok := generic.X.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "AggregateRoot" {
		return false
	}
	name, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}
	for _, imp := range d.AST.Imports {
		if imp.Path.Value == "\""+module+"/pkg/ddd\"" && (imp.Name == nil && name.Name == "ddd" || imp.Name != nil && imp.Name.Name == name.Name) {
			if d.Type == nil {
				return true
			}
			named, ok := d.Type.(*types.Named)
			if !ok {
				return false
			}
			structure, ok := named.Underlying().(*types.Struct)
			if !ok {
				return false
			}
			for member := range structure.Fields() {
				marker, ok := member.Type().(*types.Named)
				if member.Embedded() && ok && marker.Obj().Name() == "AggregateRoot" && marker.Obj().Pkg().Path() == module+"/pkg/ddd" {
					return true
				}
			}
		}
	}
	return false
}
