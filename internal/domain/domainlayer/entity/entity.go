package domainlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type Entity struct {
	declaration plugin.Declaration
	root        bool
}

func NewEntity(declaration plugin.Declaration, root bool) Entity {
	return Entity{declaration: declaration, root: root}
}
func (e Entity) Declaration() plugin.Declaration { return e.declaration }
func (e Entity) Root() bool                      { return e.root }
