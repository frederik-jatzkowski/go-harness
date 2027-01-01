package applicationlayervalue

// AppOptions configures the App rules.
type AppOptions struct {
	AllowConstructorError               bool `yaml:"allow_constructor_error"`
	RequireUseCaseNameInExportedMethods bool `yaml:"require_use_case_name_in_exported_methods"`
	RequireDomainInputValidation        bool `yaml:"require_domain_input_validation"`
}
