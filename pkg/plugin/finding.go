package plugin

import (
	"fmt"
	"go/token"
)

// Finding is one violation. A position without a line refers to a whole file or
// package.
type Finding struct {
	Position      token.Position
	Rule, Message string
}

func (f Finding) String() string { return fmt.Sprintf("%s: [%s] %s", f.Position, f.Rule, f.Message) }
