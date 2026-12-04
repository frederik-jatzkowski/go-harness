package modelvalue

import "go/token"

type EnumMember struct {
	Name     string
	Position token.Position
	Zero     bool
}
