package plugin

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"strings"
)

// Program is the parsed and type-checked module for the selected build. Paths
// are slash-separated and relative to the module root.
type Program struct {
	// Module is the module path from go.mod.
	Module string
	// Positions resolves the positions of every syntax node.
	Positions *token.FileSet
	// Packages lists the directories with active Go files, including test files.
	Packages []Package
	// Directories lists the module's directories, including those without Go files.
	Directories []Directory
	// Paths lists all files, including inactive Go files and other file types.
	Paths []string
	// Readmes holds the directories with a regular README.md.
	Readmes map[string]bool
	// Enums lists the recognized enums.
	Enums []Enum
	// Definitions maps package-level and local identifiers to the objects they
	// define. Identifiers in test files are absent.
	Definitions map[*ast.Ident]types.Object
	// Functions holds type information for function bodies outside test files.
	Functions map[*ast.FuncDecl]Function
}

// Directory is a directory in the module. Owner and Unchecked have the same
// meaning as in [Package].
type Directory struct{ Path, Owner, Unchecked string }

// Package is a directory with active Go files.
type Package struct {
	Dir, ImportPath string
	// Files includes test files.
	Files []File
	// Owner is the plugin that claimed the package, or empty.
	Owner string
	// Unchecked is the configured path that exempts the package, or empty.
	Unchecked string
}

// File is an active Go source file.
type File struct {
	Path string
	AST  *ast.File
}

// Test reports whether the file is a Go test file.
func (f File) Test() bool { return strings.HasSuffix(f.Path, "_test.go") }

// Production reports whether the file is a Go file other than a test or a
// generated mock.
func (f File) Production() bool {
	return strings.HasSuffix(f.Path, ".go") && !f.Test() && !strings.HasSuffix(f.Path, "_mock.gen.go")
}

// Function is a function declaration with its type information. Use Syntax with
// Info: in files that import "C", it differs from the declaration in File.AST.
type Function struct {
	Syntax *ast.FuncDecl
	Info   *types.Info
}

// Enum is a local integer or string type with a typed constant group that uses
// iota or has several distinct values.
type Enum struct {
	Type *types.Named
	// Dir is the directory of the declaring package.
	Dir      string
	Position token.Position
	Members  []EnumMember
}

// EnumMember is a constant of an enum type.
type EnumMember struct {
	Name     string
	Position token.Position
	// Zero reports whether the constant equals the type's zero value.
	Zero bool
}

// Declaration is one package-level name.
type Declaration struct {
	Name string
	// Receiver is the receiver's type name for methods.
	Receiver string
	// File is the path of the declaring file.
	File, ImportPath string
	Position         token.Position
	// Node is an *ast.FuncDecl, *ast.TypeSpec, or *ast.ValueSpec.
	Node ast.Node
	// Group is the enclosing declaration of a type, constant, or variable.
	Group *ast.GenDecl
	AST   *ast.File
	// Type is the type of a type or function declaration.
	Type types.Type
	// Enum reports whether this is an enum type or one of its members.
	Enum bool
	// Function is set for functions and methods.
	Function Function
}

// Doc returns the declaration's doc comment.
func (d Declaration) Doc() *ast.CommentGroup {
	switch node := d.Node.(type) {
	case *ast.FuncDecl:
		return node.Doc
	case *ast.TypeSpec:
		if node.Doc == nil && !d.Group.Lparen.IsValid() {
			return d.Group.Doc
		}
		return node.Doc
	case *ast.ValueSpec:
		if node.Doc == nil {
			return d.Group.Doc
		}
		return node.Doc
	}
	return nil
}

// Finding returns a finding at the declaration.
func (d Declaration) Finding(rule, message string) Finding {
	return Finding{Position: d.Position, Rule: rule, Message: message}
}

// ImportPath returns the import path of a module directory.
func (p *Program) ImportPath(dir string) string {
	if dir == "." {
		return p.Module
	}
	return p.Module + "/" + dir
}

// Declarations returns the package-level declarations of files in source order.
func (p *Program) Declarations(files ...File) []Declaration {
	enums := map[string]bool{}
	for _, enum := range p.Enums {
		enums[enum.Position.String()] = true
		for _, member := range enum.Members {
			enums[member.Position.String()] = true
		}
	}
	var result []Declaration
	for _, file := range files {
		add := func(node ast.Node, name *ast.Ident, group *ast.GenDecl) *Declaration {
			position := p.Positions.Position(name.Pos())
			declaration := Declaration{
				Name: name.Name, File: file.Path, ImportPath: p.ImportPath(path.Dir(file.Path)),
				Position: position, Node: node, Group: group, AST: file.AST, Enum: enums[position.String()],
			}
			switch object := p.Definitions[name].(type) {
			case *types.TypeName, *types.Func:
				declaration.Type = object.Type()
			}
			result = append(result, declaration)
			return &result[len(result)-1]
		}
		for _, node := range file.AST.Decls {
			switch node := node.(type) {
			case *ast.FuncDecl:
				declaration := add(node, node.Name, nil)
				declaration.Receiver = receiverName(node.Recv)
				declaration.Function = p.Functions[node]
			case *ast.GenDecl:
				for _, spec := range node.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						add(spec, spec.Name, node)
					case *ast.ValueSpec:
						for _, name := range spec.Names {
							add(spec, name, node)
						}
					}
				}
			}
		}
	}
	return result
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
