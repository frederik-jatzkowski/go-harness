package appentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/shared"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"go/types"
	"slices"
)

type inputTarget struct {
	root  *types.Var
	chain []*types.Var
}

func checkInputs(declaration modelvalue.Declaration, architecture modelentity.Architecture) []modelvalue.Diagnostic {
	method, info := declaration.Function.Syntax, declaration.Function.Info
	signature, ok := declaration.Type.(*types.Signature)
	if !ok || method == nil || declaration.Receiver != "App" || !method.Name.IsExported() || isDebugOnlyStub(info, declaration, method) {
		return nil
	}
	var inputs []inputTarget
	for parameter := range signature.Params().Variables() {
		inputs = appendDomainValueFields(architecture, inputs, inputTarget{root: parameter}, parameter.Type(), map[types.Type]bool{})
	}
	var findings []modelvalue.Diagnostic
	for i, input := range inputs {
		if method.Body != nil && i < len(method.Body.List) && shared.NewService().IsInputGuard(info, method.Body.List[i], input.root, input.chain, signature.Results()) {
			continue
		}
		name := input.root.Name()
		for _, field := range input.chain {
			name += "." + field.Name()
		}
		findings = append(findings, shared.NewService().Finding(declaration, "application-input-validation", method.Name.Name+" must begin with a direct "+name+".Validate() guard that returns its error"))
	}
	return findings
}

func isDebugOnlyStub(info *types.Info, declaration modelvalue.Declaration, method *ast.FuncDecl) bool {
	if !slices.ContainsFunc(declaration.AST.Comments, func(group *ast.CommentGroup) bool {
		return group.End() < declaration.AST.Package && slices.ContainsFunc(group.List, func(comment *ast.Comment) bool {
			return comment.Text == "//go:build !debug || production"
		})
	}) || method.Body == nil || len(method.Body.List) != 1 {
		return false
	}
	returned, ok := method.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(returned.Results) != 1 {
		return false
	}
	sentinel, ok := returned.Results[0].(*ast.SelectorExpr)
	if !ok || sentinel.Sel.Name != "ErrDebugOnly" {
		return false
	}
	object, ok := info.Uses[sentinel.Sel].(*types.Var)
	return ok && object.Pkg() != nil && object.Pkg().Path() == declaration.ImportPath+"/dto"
}

func appendDomainValueFields(architecture modelentity.Architecture, inputs []inputTarget, target inputTarget, typ types.Type, visited map[types.Type]bool) []inputTarget {
	typ = types.Unalias(typ)
	if architecture.IsDomainValue(typ) {
		return append(inputs, target)
	}
	if visited[typ] {
		return inputs
	}
	visited[typ] = true
	defer delete(visited, typ)
	if pointer, ok := typ.(*types.Pointer); ok {
		return appendDomainValueFields(architecture, inputs, target, pointer.Elem(), visited)
	}
	if named, ok := typ.(*types.Named); ok {
		name := named.Obj()
		if name.Pkg() != nil && name.Pkg().Path() == "github.com/samber/mo" && name.Name() == "Option" {
			return inputs
		}
	}
	structure, ok := typ.Underlying().(*types.Struct)
	if !ok {
		return inputs
	}
	for field := range structure.Fields() {
		nested := inputTarget{root: target.root, chain: append(slices.Clone(target.chain), field)}
		inputs = appendDomainValueFields(architecture, inputs, nested, field.Type(), visited)
	}
	return inputs
}
