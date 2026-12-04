package modelentity

type DomainLayer struct {
	root      string
	packages  []Package
	slices    []DomainSlice
	unchecked []Unchecked
}

func NewDomainLayer(root string, packages []Package, slices []DomainSlice, unchecked []Unchecked) DomainLayer {
	return DomainLayer{root: root, packages: packages, slices: slices, unchecked: unchecked}
}
func (e DomainLayer) Root() string           { return e.root }
func (e DomainLayer) Packages() []Package    { return e.packages }
func (e DomainLayer) Slices() []DomainSlice  { return e.slices }
func (e DomainLayer) Unchecked() []Unchecked { return e.unchecked }
