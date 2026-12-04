package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type DTO struct{ declaration modelvalue.Declaration }

func NewDTO(declaration modelvalue.Declaration) DTO { return DTO{declaration: declaration} }
func (e DTO) Declaration() modelvalue.Declaration   { return e.declaration }
