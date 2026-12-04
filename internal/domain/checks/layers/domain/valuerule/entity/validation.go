package valueruleentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/shared"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"go/token"
	"go/types"
)

func (r Rule) CheckValidation(declaration modelvalue.Declaration, architecture modelentity.Architecture) []modelvalue.Diagnostic {
	if !r.config.RequireNestedValueValidation || declaration.Name != "Validate" || declaration.Receiver == "" {
		return nil
	}
	method, info := declaration.Function.Syntax, declaration.Function.Info
	signature, ok := declaration.Type.(*types.Signature)
	if !ok || method == nil || signature.Recv() == nil || signature.Params().Len() != 0 || signature.Results().Len() != 1 || !types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	receiver := unwrapPointer(signature.Recv().Type())
	if !architecture.IsDomainValue(receiver) {
		return nil
	}
	structure, ok := receiver.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	var findings []modelvalue.Diagnostic
	for field := range structure.Fields() {
		direct, collection := validationMode(architecture, field.Type())
		if !direct && !collection {
			continue
		}
		var valid bool
		if method.Body != nil {
			for _, statement := range method.Body.List {
				if direct && shared.NewService().IsInputGuard(info, statement, signature.Recv(), []*types.Var{field}, signature.Results()) ||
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
			findings = append(findings, shared.NewService().Finding(declaration, "domain-validation", message))
		}
	}
	return findings
}
func validationMode(architecture modelentity.Architecture, typ types.Type) (direct, collection bool) {
	typ = unwrapPointer(typ)
	switch underlying := typ.Underlying().(type) {
	case *types.Slice:
		return false, architecture.IsDomainValue(unwrapPointer(underlying.Elem()))
	case *types.Array:
		return false, architecture.IsDomainValue(unwrapPointer(underlying.Elem()))
	default:
		return architecture.IsDomainValue(typ), false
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
	if !ok || loop.Tok != token.DEFINE || !shared.NewService().MatchesSelectorChain(info, loop.X, signature.Recv(), []*types.Var{field}) {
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
		if shared.NewService().IsInputGuard(info, statement, element, nil, signature.Results()) {
			return true
		}
	}
	return false
}
