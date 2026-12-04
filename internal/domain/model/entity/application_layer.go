package modelentity

type ApplicationLayer struct {
	root      string
	packages  []Package
	apps      []App
	unchecked []Unchecked
}

func NewApplicationLayer(root string, packages []Package, apps []App, unchecked []Unchecked) ApplicationLayer {
	return ApplicationLayer{root: root, packages: packages, apps: apps, unchecked: unchecked}
}
func (e ApplicationLayer) Root() string           { return e.root }
func (e ApplicationLayer) Packages() []Package    { return e.packages }
func (e ApplicationLayer) Apps() []App            { return e.apps }
func (e ApplicationLayer) Unchecked() []Unchecked { return e.unchecked }
