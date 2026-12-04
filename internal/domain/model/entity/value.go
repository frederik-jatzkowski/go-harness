package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type Value struct{ declaration modelvalue.Declaration }

func NewValue(declaration modelvalue.Declaration) Value { return Value{declaration: declaration} }
func (e Value) Declaration() modelvalue.Declaration     { return e.declaration }
