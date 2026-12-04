package modelentity

type Unchecked struct {
	selector string
	packages []string
}

func NewUnchecked(selector string, packages []string) Unchecked {
	return Unchecked{selector: selector, packages: packages}
}
func (e Unchecked) Selector() string   { return e.selector }
func (e Unchecked) Packages() []string { return e.packages }
