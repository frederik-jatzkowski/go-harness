package model

import (
	"bytes"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"
)

func declarations(source modelvalue.Source, files []modelvalue.File, role string, docs map[string]string) ([]modelvalue.Declaration, []modelvalue.Diagnostic) {
	var result []modelvalue.Declaration
	var diagnostics []modelvalue.Diagnostic
	for _, file := range files {
		if strings.HasSuffix(file.Path, "_test.go") || generated(file, role) {
			continue
		}

		allowedDirectives := make(map[*ast.Comment]bool)
		for _, node := range file.AST.Decls {
			switch decl := node.(type) {
			case *ast.FuncDecl:
				entry := sourceDeclaration(source, file, decl, decl.Name, decl.Doc)
				entry.Receiver = receiverName(decl.Recv)
				entry.Signature = "func " + qualified(entry) + strings.TrimPrefix(signature(source.Positions, decl.Type), "func")
				result = append(result, entry)
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					switch item := spec.(type) {
					case *ast.TypeSpec:
						comment := item.Doc
						if comment == nil && !decl.Lparen.IsValid() {
							comment = decl.Doc
						}
						entry := sourceDeclaration(source, file, item, item.Name, comment)
						entry.Group = decl
						entry.Signature = "type " + qualified(entry)
						entry.Methods = publicMethods(entry.Type, source.TypePositions, docs)
						marks := rootDirectives(comment)
						if len(marks) == 1 && role == "entity" && !item.Assign.IsValid() {
							allowedDirectives[marks[0]] = true
						}
						result = append(result, entry)
					case *ast.ValueSpec:
						for _, name := range item.Names {
							comment := item.Doc
							if comment == nil {
								comment = decl.Doc
							}
							entry := sourceDeclaration(source, file, item, name, comment)
							entry.Group = decl
							entry.Signature = decl.Tok.String() + " " + qualified(entry)
							result = append(result, entry)
						}
					}
				}
			}
		}
		for _, group := range file.AST.Comments {
			for _, mark := range rootDirectives(group) {
				if !allowedDirectives[mark] {
					diagnostics = append(diagnostics, diagnostic(source.Positions.Position(mark.Pos()), "rootentity", "attach one rootentity directive to an original entity type declaration"))
				}
			}
		}
	}
	direct := make(map[string][]modelvalue.Method)
	for _, entry := range result {
		if function, ok := entry.Node.(*ast.FuncDecl); ok && entry.Receiver != "" && function.Name.IsExported() {
			method := modelvalue.Method{
				Signature: entry.Name + strings.TrimPrefix(signature(source.Positions, function.Type), "func"),
				Comment:   entry.Comment,
			}
			direct[entry.Receiver] = append(direct[entry.Receiver], method)
		}
	}
	for i := range result {
		entry := &result[i]
		if _, ok := entry.Node.(*ast.TypeSpec); ok && entry.Type == nil {
			entry.Methods = direct[entry.Name]
		}
	}
	return result, diagnostics
}

func sourceDeclaration(source modelvalue.Source, file modelvalue.File, node ast.Node, name *ast.Ident, doc *ast.CommentGroup) modelvalue.Declaration {
	pos := source.Positions.Position(name.Pos())
	return modelvalue.Declaration{Name: name.Name, Comment: strings.TrimSpace(doc.Text()), File: file.Path, ImportPath: packagePath(source.Module, path.Dir(file.Path)), Position: pos, Node: node, AST: file.AST, Type: source.Types[pos.String()], Enum: source.EnumDeclarations[pos.String()], Function: source.Functions[pos.String()]}
}

func packagePath(module, dir string) string {
	if dir == "." {
		return module
	}
	return module + "/" + dir
}

func qualified(entry modelvalue.Declaration) string { return entry.ImportPath + "." + entry.Name }
func signature(positions *token.FileSet, node ast.Node) string {
	var buffer bytes.Buffer
	_ = format.Node(&buffer, positions, node)
	return strings.TrimSpace(buffer.String())
}

func publicMethods(typ types.Type, positions *token.FileSet, docs map[string]string) []modelvalue.Method {
	if typ == nil {
		return nil
	}
	methodSet := types.NewMethodSet(types.NewPointer(typ))
	if types.IsInterface(typ) {
		methodSet = types.NewMethodSet(typ)
	}
	var methods []modelvalue.Method
	for method := range methodSet.Methods() {
		object := method.Obj().(*types.Func)
		if !object.Exported() {
			continue
		}
		sig := strings.TrimPrefix(types.TypeString(method.Type(), (*types.Package).Name), "func")
		short := object.Name() + sig
		methods = append(methods, modelvalue.Method{Signature: short, Comment: docs[positions.Position(object.Pos()).String()]})
	}
	slices.SortFunc(methods, func(a, b modelvalue.Method) int { return strings.Compare(a.Signature, b.Signature) })
	return methods
}

func receiverName(receiver *ast.FieldList) string {
	if receiver == nil || len(receiver.List) != 1 {
		return ""
	}
	expr := ast.Unparen(receiver.List[0].Type)
	if pointer, ok := expr.(*ast.StarExpr); ok {
		expr = ast.Unparen(pointer.X)
	}
	switch index := expr.(type) {
	case *ast.IndexExpr:
		expr = index.X
	case *ast.IndexListExpr:
		expr = index.X
	}
	if name, ok := expr.(*ast.Ident); ok {
		return name.Name
	}
	return ""
}

func rootDirectives(doc *ast.CommentGroup) []*ast.Comment {
	var directives []*ast.Comment
	if doc != nil {
		for _, comment := range doc.List {
			if strings.TrimSpace(comment.Text) == "//goharness:domain:rootentity" {
				directives = append(directives, comment)
			}
		}
	}
	return directives
}

func generated(file modelvalue.File, role string) bool {
	if !ast.IsGenerated(file.AST) {
		return false
	}
	for _, group := range file.AST.Comments {
		for _, comment := range group.List {
			if role != "service" && role != "mapping" && role != "config" && strings.HasSuffix(file.Path, "_mock.gen.go") && comment.Text == "// Code generated by mockery; DO NOT EDIT." {
				return true
			}
			if (role == "value" || role == "dto") && strings.HasSuffix(file.Path, "_enum.gen.go") && comment.Text == "// Code generated by go-enum DO NOT EDIT." {
				return true
			}
		}
	}
	return false
}
