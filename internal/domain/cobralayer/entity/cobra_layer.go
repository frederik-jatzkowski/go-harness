package cobralayerentity

import (
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// CobraLayer owns the recognized commands of one command-line interface.
//
//goharness:domain:rootentity
type CobraLayer struct {
	root      string
	commands  []slicetreeentity.Slice
	unchecked []plugin.Package
}

func NewCobraLayer(root string, commands []slicetreeentity.Slice, unchecked []plugin.Package) CobraLayer {
	return CobraLayer{root: root, commands: commands, unchecked: unchecked}
}
func (e CobraLayer) Root() string                      { return e.root }
func (e CobraLayer) Commands() []slicetreeentity.Slice { return e.commands }
func (e CobraLayer) Unchecked() []plugin.Package       { return e.unchecked }
