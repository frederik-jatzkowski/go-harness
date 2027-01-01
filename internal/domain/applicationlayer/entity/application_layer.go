package applicationlayerentity

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

// ApplicationLayer owns the recognized Apps in one Go module.
//
//goharness:domain:rootentity
type ApplicationLayer struct {
	root      string
	apps      []App
	unchecked []plugin.Package
}

func NewApplicationLayer(root string, apps []App, unchecked []plugin.Package) ApplicationLayer {
	return ApplicationLayer{root: root, apps: apps, unchecked: unchecked}
}
func (e ApplicationLayer) Root() string                { return e.root }
func (e ApplicationLayer) Apps() []App                 { return e.apps }
func (e ApplicationLayer) Unchecked() []plugin.Package { return e.unchecked }
