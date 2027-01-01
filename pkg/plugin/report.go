package plugin

import "go/ast"

// Report is a plugin's view of the module. go-harness sorts sections by path,
// groups by concept, and entries by name, and leaves out empty sections.
type Report struct {
	Title    string
	Sections []Section
}

// Section covers one feature or directory.
type Section struct {
	Path   string
	Groups []Group
}

// Group lists the entries of one concept in a section.
type Group struct {
	// Concept is one of the names returned by [Reporter].
	Concept string
	// Directory optionally distinguishes groups of the same concept.
	Directory string
	Entries   []Entry
}

// Entry links to one declaration or file.
type Entry struct {
	Name string
	// File is relative to the module root. Line can be zero to link to the file.
	File string
	Line int
	// Package optionally names a directory. The entry counts as changed if any
	// production file in it changed.
	Package string
	// Snippet is optional syntax to print below the link.
	Snippet  ast.Node
	Children []Entry
	// Modified is set by go-harness in reports with --diff.
	Modified bool
}
