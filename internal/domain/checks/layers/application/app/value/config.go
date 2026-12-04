package appvalue

type Config struct {
	AllowConstructorError               bool `mapstructure:"allow_constructor_error"`
	RequireUseCaseNameInExportedMethods bool `mapstructure:"require_use_case_name_in_exported_methods"`
	RequireDomainInputValidation        bool `mapstructure:"require_domain_input_validation"`
}

func DefaultConfig() Config {
	return Config{AllowConstructorError: true, RequireUseCaseNameInExportedMethods: true, RequireDomainInputValidation: true}
}
