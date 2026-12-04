package servicevalue

type Config struct {
	AllowPrivateHelpers    bool `mapstructure:"allow_private_helpers"`
	AllowConstructorError  bool `mapstructure:"allow_constructor_error"`
	AllowNonRootEntityArgs bool `mapstructure:"allow_non_root_entity_args"`
}

func DefaultConfig() Config {
	return Config{AllowPrivateHelpers: true, AllowConstructorError: true, AllowNonRootEntityArgs: false}
}
