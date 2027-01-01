package program

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (Service) IsInputGuard(info *types.Info, statement ast.Stmt, rootParam *types.Var, chain []*types.Var, results *types.Tuple) bool {
	guard, ok := statement.(*ast.IfStmt)
	if !ok || guard.Else != nil || len(guard.Body.List) != 1 || results.Len() == 0 || !types.Identical(results.At(results.Len()-1).Type(), types.Universe.Lookup("error").Type()) {
		return false
	}

	assignment, ok := guard.Init.(*ast.AssignStmt)
	if !ok || assignment.Tok != token.DEFINE || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
		return false
	}

	errName, ok := assignment.Lhs[0].(*ast.Ident)
	if !ok || errName.Name != "err" {
		return false
	}

	call, ok := assignment.Rhs[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}

	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Validate" {
		return false
	}

	// Verify the selector matches the nested chain (e.g. in.Player)
	if !NewService().MatchesSelectorChain(info, selector.X, rootParam, chain) {
		return false
	}

	selection := info.Selections[selector]
	if selection == nil {
		return false
	}

	method, ok := selection.Obj().(*types.Func)
	if !ok {
		return false
	}

	signature := method.Type().(*types.Signature)

	if signature.Results().Len() != 1 || !types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return false
	}

	condition, ok := guard.Cond.(*ast.BinaryExpr)
	if !ok || condition.Op != token.NEQ {
		return false
	}

	left, ok := condition.X.(*ast.Ident)
	if !ok || info.Uses[left] != info.Defs[errName] {
		return false
	}

	right, ok := condition.Y.(*ast.Ident)
	if !ok || info.Uses[right] != types.Universe.Lookup("nil") {
		return false
	}

	returned, ok := guard.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(returned.Results) != results.Len() {
		return false
	}

	errorResult, ok := returned.Results[len(returned.Results)-1].(*ast.Ident)
	if !ok || info.Uses[errorResult] != info.Defs[errName] {
		return false
	}

	for _, result := range returned.Results[:len(returned.Results)-1] {
		if !isZeroResult(info, result) {
			return false
		}
	}

	return true
}

// matchesSelectorChain checks if an ast.Expr matches a root parameter and its nested struct fields
// e.g. validates that `in.Player` matches root="in", chain=["Player"]
func (Service) MatchesSelectorChain(info *types.Info, expr ast.Expr, root *types.Var, chain []*types.Var) bool {
	// Base case: no chain, so the expression must be exactly the root identifier (e.g. `in`)
	if len(chain) == 0 {
		ident, ok := expr.(*ast.Ident)
		return ok && info.Uses[ident] == root
	}

	// Recursive case: there is a chain, so the expression must be a SelectorExpr (e.g. `in.Player`)
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	// The selector's name (e.g. `Player`) must match the last element in the chain
	lastInChain := chain[len(chain)-1]
	if info.Uses[selector.Sel] != lastInChain {
		return false
	}

	// Recurse to check the left side (e.g. `in`) against the rest of the chain
	return NewService().MatchesSelectorChain(info, selector.X, root, chain[:len(chain)-1])
}

func isZeroResult(info *types.Info, expression ast.Expr) bool {
	switch value := expression.(type) {
	case *ast.Ident:
		return (value.Name == "nil" || value.Name == "false") && info.Uses[value] == types.Universe.Lookup(value.Name)
	case *ast.BasicLit:
		return value.Value == "0" || value.Value == `""`
	case *ast.CompositeLit:
		return len(value.Elts) == 0
	case *ast.CallExpr:
		indexed, ok := value.Fun.(*ast.IndexExpr)
		if !ok || len(value.Args) != 0 {
			return false
		}

		selector, ok := indexed.X.(*ast.SelectorExpr)
		if !ok {
			return false
		}

		function, ok := info.Uses[selector.Sel].(*types.Func)

		return ok && function.Pkg() != nil && function.Pkg().Path() == "github.com/samber/mo" && function.Name() == "None"
	}

	return false
}
