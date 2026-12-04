package modelvalue

import (
	"errors"
	"go/token"
	"go/types"
)

type Source struct {
	Module                   string
	Positions, TypePositions *token.FileSet
	Files                    []File
	Types                    map[string]types.Type
	Constants                map[string]*types.Const
	EnumDeclarations         map[string]bool
	Paths                    []string
	Directories              []string
	Readmes                  map[string]bool
	Functions                map[string]TypedFunction
}

func (s Source) Validate() error {
	if s.Module == "" || s.Positions == nil || s.TypePositions == nil {
		return errors.New("source requires a module path and source positions")
	}
	for _, file := range s.Files {
		if err := file.Validate(); err != nil {
			return err
		}
	}
	return nil
}
