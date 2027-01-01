package applicationlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type Mapping struct{ declaration plugin.Declaration }

func NewMapping(declaration plugin.Declaration) Mapping { return Mapping{declaration: declaration} }
func (e Mapping) Declaration() plugin.Declaration       { return e.declaration }
