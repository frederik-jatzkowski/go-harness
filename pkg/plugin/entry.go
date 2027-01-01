package plugin

import (
	"go/ast"
	"go/token"
)

// Link returns a report entry that links to the declaration.
func (d Declaration) Link() Entry {
	return Entry{Name: d.Name, File: d.File, Line: d.Position.Line}
}

// Snippet returns a report entry that links to the declaration and prints it.
// Functions are printed without their body.
func (d Declaration) Snippet() Entry {
	entry := d.Link()
	switch node := d.Node.(type) {
	case *ast.FuncDecl:
		signature := *node
		signature.Body = nil
		entry.Snippet = &signature
	case *ast.TypeSpec:
		spec := *node
		spec.Doc = nil
		entry.Snippet = &ast.GenDecl{Doc: d.Doc(), TokPos: d.Group.TokPos, Tok: token.TYPE, Specs: []ast.Spec{&spec}}
	case *ast.ValueSpec:
		spec := *node
		spec.Doc = nil
		entry.Snippet = &ast.GenDecl{Doc: d.Doc(), TokPos: d.Group.TokPos, Tok: d.Group.Tok, Specs: []ast.Spec{&spec}}
	}
	return entry
}
