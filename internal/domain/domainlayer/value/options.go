package domainlayervalue

// Options configures the domain layer.
type Options struct {
	Path                    string
	Unchecked               []string
	MaxDomainDepth          int  `yaml:"max_domain_depth"`
	DomainPrefixedPackages  bool `yaml:"domain_prefixed_packages"`
	AllowAnonymousStructs   bool `yaml:"allow_anonymous_structs"`
	AllowUnnamedInterfaces  bool `yaml:"allow_unnamed_interfaces"`
	AllowUnnamedConstraints bool `yaml:"allow_unnamed_constraints"`
	Rules                   RuleOptions
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options {
	return Options{
		MaxDomainDepth: 1, DomainPrefixedPackages: true, AllowUnnamedConstraints: true,
		Rules: RuleOptions{
			MaxTypesPerFile: 1,
			Service:         ServiceOptions{AllowPrivateHelpers: true, AllowConstructorError: true},
			Entity:          EntityOptions{FieldVisibility: "unexported"},
			Value:           ValueOptions{FieldVisibility: "exported", RequireNestedValueValidation: true},
		},
	}
}
