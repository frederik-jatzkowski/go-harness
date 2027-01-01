package applicationlayervalue

// Options configures the application layer.
type Options struct {
	Path      string
	Unchecked []string
	Rules     RuleOptions
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options {
	return Options{Rules: RuleOptions{
		App: AppOptions{AllowConstructorError: true, RequireUseCaseNameInExportedMethods: true, RequireDomainInputValidation: true},
		DTO: DTOOptions{AllowEnumTypes: true, AllowErrorSentinels: true},
	}}
}
