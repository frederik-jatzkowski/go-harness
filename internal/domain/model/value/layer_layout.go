package modelvalue

import "errors"

type LayerLayout struct {
	Path      string
	Unchecked []string
}

func (l *LayerLayout) Validate() error {
	if l != nil && l.Path == "" {
		return errors.New("configured layer requires a path")
	}
	return nil
}
