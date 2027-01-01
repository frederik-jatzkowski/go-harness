package domainlayervalue

// RuleOptions configures the rules for domain packages.
type RuleOptions struct {
	MaxTypesPerFile    int  `yaml:"max_types_per_file"`
	RequireSliceReadme bool `yaml:"require_slice_readme"`
	Service            ServiceOptions
	Entity             EntityOptions
	Value              ValueOptions
	Repository         RepositoryOptions
}
