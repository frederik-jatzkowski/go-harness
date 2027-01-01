package applicationlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type DTO struct{ declaration plugin.Declaration }

func NewDTO(declaration plugin.Declaration) DTO { return DTO{declaration: declaration} }
func (e DTO) Declaration() plugin.Declaration   { return e.declaration }
