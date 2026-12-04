package modelvalue

type Layout struct {
	Domain, Application    *LayerLayout
	RecursiveSlices        bool
	DomainPrefixedPackages bool
	Unchecked              []string
}

func (l Layout) Validate() error {
	if err := l.Domain.Validate(); err != nil {
		return err
	}
	if err := l.Application.Validate(); err != nil {
		return err
	}
	return nil
}
