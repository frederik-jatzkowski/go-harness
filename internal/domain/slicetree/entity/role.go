package slicetreeentity

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

// Role is a supporting package of a slice, such as its DTOs.
type Role struct {
	name         string
	pkg          plugin.Package
	declarations []plugin.Declaration
}

func NewRole(name string, pkg plugin.Package, declarations []plugin.Declaration) Role {
	return Role{name: name, pkg: pkg, declarations: declarations}
}
func (e Role) Name() string                       { return e.name }
func (e Role) Package() plugin.Package            { return e.pkg }
func (e Role) Declarations() []plugin.Declaration { return e.declarations }
