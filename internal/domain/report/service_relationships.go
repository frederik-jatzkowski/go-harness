package report

import (
	"go/ast"
	"go/types"
	"path"
	"slices"
	"strings"

	modelvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	reportvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/report/value"
)

func (b *Service) indexTypes(source modelvalue.Source) {
	for dir, files := range b.files {
		for _, file := range files {
			for spec := range ast.Preorder(file.AST) {
				declaration, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				position := source.Positions.Position(declaration.Name.Pos())
				typ := source.Types[position.String()]
				var name *types.TypeName
				switch typ := typ.(type) {
				case *types.Named:
					name = typ.Obj()
				case *types.Alias:
					name = typ.Obj()
				default:
					continue
				}
				// Local type declarations cannot be repository implementations.
				if name.Pkg() == nil || name.Parent() != name.Pkg().Scope() {
					continue
				}
				entry := reportvalue.Entry{Name: path.Join(dir, declaration.Name.Name), File: file.Path, Line: position.Line}
				b.types[name] = entry
				named, concrete := typ.(*types.Named)
				if concrete && !types.IsInterface(named) && strings.HasPrefix(dir, "internal/infrastructure/") {
					entry.Package = dir
					b.implementations = append(b.implementations, reportvalue.Implementation{Type: named, Entry: entry})
				}
			}
		}
	}
}

func (b Service) matches(typ types.Type) []reportvalue.Entry {
	if typ == nil {
		return nil
	}
	contract, ok := typ.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	var result []reportvalue.Entry
	for _, candidate := range b.implementations {
		entry := candidate.Entry
		switch {
		case types.Implements(candidate.Type, contract):
		case types.Implements(types.NewPointer(candidate.Type), contract):
			entry.Name = "*" + entry.Name
		default:
			continue
		}
		result = append(result, entry)
	}
	slices.SortFunc(result, compareEntries)
	return result
}

func (b Service) references(typ types.Type) []reportvalue.Entry {
	if typ == nil {
		return nil
	}
	seen := map[types.Type]bool{typ: true}
	var result []reportvalue.Entry
	var visit func(types.Type)
	visit = func(item types.Type) {
		if item == nil || seen[item] {
			return
		}
		seen[item] = true
		switch item := item.(type) {
		case *types.Named:
			if entry, ok := b.types[item.Obj()]; ok {
				result = append(result, entry)
			}
			for arg := range item.TypeArgs().Types() {
				visit(arg)
			}
		case *types.Alias:
			if entry, ok := b.types[item.Obj()]; ok {
				result = append(result, entry)
			}
			for arg := range item.TypeArgs().Types() {
				visit(arg)
			}
			visit(item.Rhs())
		case *types.Pointer:
			visit(item.Elem())
		case *types.Slice:
			visit(item.Elem())
		case *types.Array:
			visit(item.Elem())
		case *types.Chan:
			visit(item.Elem())
		case *types.Map:
			visit(item.Key())
			visit(item.Elem())
		case *types.Struct:
			for field := range item.Fields() {
				visit(field.Type())
			}
		case *types.Interface:
			for method := range item.ExplicitMethods() {
				visit(method.Type())
			}
			for embedded := range item.EmbeddedTypes() {
				visit(embedded)
			}
		case *types.Signature:
			visit(item.Params())
			visit(item.Results())
		case *types.Tuple:
			for variable := range item.Variables() {
				visit(variable.Type())
			}
		}
	}
	switch typ := typ.(type) {
	case *types.Alias:
		visit(typ.Rhs())
	default:
		delete(seen, typ)
		if named, ok := typ.(*types.Named); ok {
			seen[named] = true
		}
		visit(typ.Underlying())
	}
	slices.SortFunc(result, compareEntries)
	return slices.CompactFunc(result, func(a, b reportvalue.Entry) bool { return a.Name == b.Name })
}
