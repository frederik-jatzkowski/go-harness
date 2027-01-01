package domainlayervalue

// ServiceOptions configures the Service rules.
type ServiceOptions struct {
	AllowPrivateHelpers    bool `yaml:"allow_private_helpers"`
	AllowConstructorError  bool `yaml:"allow_constructor_error"`
	AllowNonRootEntityArgs bool `yaml:"allow_non_root_entity_args"`
}
