package reportvalue

import "go/token"

type Model struct {
	Positions *token.FileSet
	Module    string
	Layer     string
	Sections  []Section
}
