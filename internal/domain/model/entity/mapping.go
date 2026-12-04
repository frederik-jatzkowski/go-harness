package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type Mapping struct{ declaration modelvalue.Declaration }

func NewMapping(declaration modelvalue.Declaration) Mapping { return Mapping{declaration: declaration} }
func (e Mapping) Declaration() modelvalue.Declaration       { return e.declaration }
