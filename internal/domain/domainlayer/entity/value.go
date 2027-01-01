package domainlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type Value struct{ declaration plugin.Declaration }

func NewValue(declaration plugin.Declaration) Value { return Value{declaration: declaration} }
func (e Value) Declaration() plugin.Declaration     { return e.declaration }
