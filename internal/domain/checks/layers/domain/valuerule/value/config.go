package valuerulevalue

type Config struct {
	FieldVisibility              string `mapstructure:"field_visibility"`
	RequireNestedValueValidation bool   `mapstructure:"require_nested_value_validation"`
}

func DefaultConfig() Config {
	return Config{FieldVisibility: "exported", RequireNestedValueValidation: true}
}
