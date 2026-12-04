package signatureentity

import (
	"go/ast"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/signature/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

type Rule struct {
	config signaturevalue.Config
}

func NewRule(config signaturevalue.Config) Rule {
	return Rule{config: config}
}

func (r Rule) Check(pkg modelentity.Package) []modelvalue.Diagnostic {
	if r.config.AllowAnonymousStructs && r.config.AllowUnnamedInterfaces && r.config.AllowUnnamedConstraints {
		return nil
	}

	var findings []modelvalue.Diagnostic
	for _, declaration := range pkg.Declarations() {
		if !r.config.AllowAnonymousStructs && usesAnonymousStruct(declaration.Node) {
			findings = append(findings, modelvalue.Diagnostic{
				Position: declaration.Position,
				Rule:     "domain-signature",
				Message:  "use a named type in the signature of " + declaration.Name + " instead of an anonymous struct",
			})
		}
		if !r.config.AllowUnnamedInterfaces && usesUnnamedInterface(declaration.Node) {
			findings = append(findings, modelvalue.Diagnostic{
				Position: declaration.Position,
				Rule:     "domain-interface",
				Message:  "use a named repository interface instead of an inline interface in " + declaration.Name,
			})
		}
		if !r.config.AllowUnnamedConstraints && usesUnnamedConstraint(declaration.Node) {
			findings = append(findings, modelvalue.Diagnostic{
				Position: declaration.Position,
				Rule:     "domain-constraint",
				Message:  "use a named type constraint for " + declaration.Name,
			})
		}
	}
	return findings
}

func usesUnnamedInterface(node ast.Node) bool {
	switch declaration := node.(type) {
	case *ast.FuncDecl:
		return containsInterface(declaration.Type.Params, nil) ||
			declaration.Type.Results != nil && containsInterface(declaration.Type.Results, nil)
	case *ast.TypeSpec:
		outer, _ := ast.Unparen(declaration.Type).(*ast.InterfaceType)
		return containsInterface(declaration.Type, outer)
	default:
		return false
	}
}

func usesUnnamedConstraint(node ast.Node) bool {
	var parameters *ast.FieldList
	switch declaration := node.(type) {
	case *ast.FuncDecl:
		parameters = declaration.Type.TypeParams
	case *ast.TypeSpec:
		parameters = declaration.TypeParams
	}
	if parameters == nil {
		return false
	}
	for _, field := range parameters.List {
		switch ast.Unparen(field.Type).(type) {
		case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
			if containsInterface(field.Type, nil) {
				return true
			}
		default:
			return true
		}
	}
	return false
}

func containsInterface(node ast.Node, outer *ast.InterfaceType) bool {
	for descendant := range ast.Preorder(node) {
		if literal, ok := descendant.(*ast.InterfaceType); ok && literal != outer {
			return true
		}
	}
	return false
}

func usesAnonymousStruct(node ast.Node) bool {
	switch declaration := node.(type) {
	case *ast.FuncDecl:
		return hasStructLiteral(declaration.Type)
	case *ast.TypeSpec:
		switch declared := ast.Unparen(declaration.Type).(type) {
		case *ast.FuncType:
			return hasStructLiteral(declared)
		case *ast.InterfaceType:
			for _, member := range declared.Methods.List {
				if signature, ok := ast.Unparen(member.Type).(*ast.FuncType); ok && hasStructLiteral(signature) {
					return true
				}
			}
		}
	}
	return false
}

func hasStructLiteral(signature *ast.FuncType) bool {
	for node := range ast.Preorder(signature) {
		if _, ok := node.(*ast.StructType); ok {
			return true
		}
	}
	return false
}
