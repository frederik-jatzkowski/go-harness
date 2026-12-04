package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type Entity struct {
	declaration modelvalue.Declaration
	root        bool
}

func NewEntity(declaration modelvalue.Declaration, root bool) Entity {
	return Entity{declaration: declaration, root: root}
}
func (e Entity) Declaration() modelvalue.Declaration { return e.declaration }
func (e Entity) Root() bool                          { return e.root }
