package modelentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/token"
	"go/types"
)

type Enum struct {
	typ          *types.Named
	position     token.Position
	expectedRole string
	placed       bool
	members      []modelvalue.EnumMember
}

func NewEnum(typ *types.Named, position token.Position, expectedRole string, placed bool, members []modelvalue.EnumMember) Enum {
	return Enum{typ, position, expectedRole, placed, members}
}
func (e Enum) Type() *types.Named               { return e.typ }
func (e Enum) Position() token.Position         { return e.position }
func (e Enum) ExpectedRole() string             { return e.expectedRole }
func (e Enum) Placed() bool                     { return e.placed }
func (e Enum) Members() []modelvalue.EnumMember { return e.members }
