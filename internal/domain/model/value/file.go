package modelvalue

import (
	"errors"
	"go/ast"
)

type File struct {
	Path string
	AST  *ast.File
}

func (f File) Validate() error {
	if f.Path == "" || f.AST == nil {
		return errors.New("source file requires a path and parsed AST")
	}
	return nil
}
