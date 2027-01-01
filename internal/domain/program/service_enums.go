package program

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// RecognizeEnums finds the enums declared outside test files.
func (Service) RecognizeEnums(program *plugin.Program) []plugin.Enum {
	members := map[*types.TypeName][]plugin.EnumMember{}
	discovered := map[*types.TypeName]bool{}
	files := productionFiles(program)
	for _, file := range files {
		owner := program.ImportPath(path.Dir(file.Path))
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
					position := program.Positions.Position(id.Pos())
					object, ok := program.Definitions[id].(*types.Const)
					if !ok {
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
					members[key] = append(members[key], plugin.EnumMember{Name: id.Name, Position: position, Zero: zero})
				}
			}
			for key, distinct := range values {
				if named[key] && (usesIota[key] || len(distinct) > 1) {
					discovered[key] = true
				}
			}
		}
	}

	var enums []plugin.Enum
	for _, file := range files {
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
				object, ok := program.Definitions[spec.Name].(*types.TypeName)
				if !ok {
					continue
				}
				typ, ok := object.Type().(*types.Named)
				if !ok || !discovered[typ.Obj()] {
					continue
				}
				enums = append(enums, plugin.Enum{Type: typ, Dir: path.Dir(file.Path), Position: program.Positions.Position(spec.Name.Pos()), Members: members[typ.Obj()]})
			}
		}
	}
	return enums
}

func productionFiles(program *plugin.Program) []plugin.File {
	var files []plugin.File
	for _, pkg := range program.Packages {
		for _, file := range pkg.Files {
			if !file.Test() {
				files = append(files, file)
			}
		}
	}
	return files
}
