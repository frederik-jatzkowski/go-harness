package domainlayerentity

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

func (r ValueRule) CheckValidation(declaration plugin.Declaration, layer DomainLayer) []plugin.Finding {
	if !r.config.RequireNestedValueValidation || declaration.Name != "Validate" || declaration.Receiver == "" {
		return nil
	}
	method, info := declaration.Function.Syntax, declaration.Function.Info
	signature, ok := declaration.Type.(*types.Signature)
	if !ok || method == nil || signature.Recv() == nil || signature.Params().Len() != 0 || signature.Results().Len() != 1 || !types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	receiver := unwrapPointer(signature.Recv().Type())
	if !layer.IsDomainValue(receiver) {
		return nil
	}
	structure, ok := receiver.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	var findings []plugin.Finding
	for field := range structure.Fields() {
		direct, collection := validationMode(layer, field.Type())
		if !direct && !collection {
			continue
		}
		var valid bool
		if method.Body != nil {
			for _, statement := range method.Body.List {
				if direct && program.NewService().IsInputGuard(info, statement, signature.Recv(), []*types.Var{field}, signature.Results()) ||
					collection && carriesRangeGuard(info, statement, signature, field) {
					valid = true
					break
				}
			}
		}
		if !valid {
			message := "validate " + field.Name() + " with a direct Validate() guard"
			if collection {
				message = "range over " + field.Name() + " and validate each element with a direct Validate() guard"
			}
			findings = append(findings, declaration.Finding("domain-validation", message))
		}
	}
	return findings
}
func validationMode(layer DomainLayer, typ types.Type) (direct, collection bool) {
	typ = unwrapPointer(typ)
	switch underlying := typ.Underlying().(type) {
	case *types.Slice:
		return false, layer.IsDomainValue(unwrapPointer(underlying.Elem()))
	case *types.Array:
		return false, layer.IsDomainValue(unwrapPointer(underlying.Elem()))
	default:
		return layer.IsDomainValue(typ), false
	}
}
func unwrapPointer(typ types.Type) types.Type {
	for {
		typ = types.Unalias(typ)
		pointer, ok := typ.(*types.Pointer)
		if !ok {
			return typ
		}
		typ = pointer.Elem()
	}
}
func carriesRangeGuard(info *types.Info, statement ast.Stmt, signature *types.Signature, field *types.Var) bool {
	loop, ok := statement.(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || !program.NewService().MatchesSelectorChain(info, loop.X, signature.Recv(), []*types.Var{field}) {
		return false
	}
	id, ok := loop.Value.(*ast.Ident)
	if !ok {
		return false
	}
	element, ok := info.Defs[id].(*types.Var)
	if !ok {
		return false
	}
	for _, statement := range loop.Body.List {
		if program.NewService().IsInputGuard(info, statement, element, nil, signature.Results()) {
			return true
		}
	}
	return false
}
