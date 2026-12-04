package modelvalue

import (
	"fmt"
	"go/token"
)

type Diagnostic struct {
	Position      token.Position
	Rule, Message string
}

func (d Diagnostic) String() string { return fmt.Sprintf("%s: [%s] %s", d.Position, d.Rule, d.Message) }
