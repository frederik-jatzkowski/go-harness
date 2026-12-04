package model

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

func discoverEnums(source modelvalue.Source, layout modelvalue.Layout) ([]modelentity.Enum, map[string]bool) {
	members := map[*types.TypeName][]modelvalue.EnumMember{}
	discovered := map[*types.TypeName]bool{}
	for _, file := range source.Files {
		if strings.HasSuffix(file.Path, "_test.go") {
			continue
		}
		owner := packagePath(source.Module, path.Dir(file.Path))
		for _, declaration := range file.AST.Decls {
			group, ok := declaration.(*ast.GenDecl)
			if !ok || group.Tok != token.CONST {
				continue
			}
			values := map[*types.TypeName]map[string]bool{}
			named := map[*types.TypeName]bool{}
			usesIota := map[*types.TypeName]bool{}
			hasIota := false
			for _, entry := range group.Specs {
				spec := entry.(*ast.ValueSpec)
				if len(spec.Values) > 0 {
					hasIota = false
					for _, expr := range spec.Values {
						for node := range ast.Preorder(expr) {
							if id, ok := node.(*ast.Ident); ok && id.Name == "iota" {
								hasIota = true
							}
						}
					}
				}
				for _, id := range spec.Names {
					position := source.Positions.Position(id.Pos())
					object := source.Constants[position.String()]
					if object == nil {
						continue
					}
					typ, ok := types.Unalias(object.Type()).(*types.Named)
					if !ok || typ.Obj().Pkg() == nil || typ.Obj().Pkg().Path() != owner {
						continue
					}
					basic, ok := typ.Underlying().(*types.Basic)
					if !ok || basic.Info()&(types.IsInteger|types.IsString) == 0 {
						continue
					}
					key := typ.Obj()
					if values[key] == nil {
						values[key] = map[string]bool{}
					}
					values[key][object.Val().ExactString()] = true
					named[key] = named[key] || id.Name != "_"
					usesIota[key] = usesIota[key] || hasIota
					zero := false
					if basic.Info()&types.IsString != 0 {
						zero = constant.StringVal(object.Val()) == ""
					} else {
						zero = constant.Sign(object.Val()) == 0
					}
					members[key] = append(members[key], modelvalue.EnumMember{Name: id.Name, Position: position, Zero: zero})
				}
			}
			for key, distinct := range values {
				if named[key] && (usesIota[key] || len(distinct) > 1) {
					discovered[key] = true
				}
			}
		}
	}

	declarations := map[string]bool{}
	var enums []modelentity.Enum
	for _, file := range source.Files {
		for _, node := range file.AST.Decls {
			group, ok := node.(*ast.GenDecl)
			if !ok || group.Tok != token.TYPE {
				continue
			}
			for _, entry := range group.Specs {
				spec := entry.(*ast.TypeSpec)
				if spec.Assign.IsValid() {
					continue
				}
				position := source.Positions.Position(spec.Name.Pos())
				typ, ok := source.Types[position.String()].(*types.Named)
				if !ok || !discovered[typ.Obj()] {
					continue
				}
				role, placed := enumPlacement(layout, path.Dir(file.Path))
				enums = append(enums, modelentity.NewEnum(typ, position, role, placed, members[typ.Obj()]))
				declarations[position.String()] = true
				for _, member := range members[typ.Obj()] {
					declarations[member.Position.String()] = true
				}
			}
		}
	}
	return enums, declarations
}

func enumPlacement(layout modelvalue.Layout, dir string) (string, bool) {
	if uncheckedSelector(layout.Unchecked, dir) != "" {
		return "", true
	}
	if domain := layout.Domain; domain != nil && inside(domain.Path, dir) {
		local := relative(domain.Path, dir)
		if uncheckedSelector(domain.Unchecked, local) != "" {
			return "", true
		}
		_, role, valid := domainRole(local, layout.RecursiveSlices)
		return "value", valid && role == "value"
	}
	if application := layout.Application; application != nil && inside(application.Path, dir) {
		local := relative(application.Path, dir)
		if uncheckedSelector(application.Unchecked, local) != "" {
			return "", true
		}
		parts := strings.Split(local, "/")
		return "dto", len(parts) == 2 && parts[1] == "dto"
	}
	return "", true
}
