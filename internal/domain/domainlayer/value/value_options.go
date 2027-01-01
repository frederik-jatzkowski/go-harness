package domainlayervalue

// ValueOptions configures the value rules.
type ValueOptions struct {
	FieldVisibility              string `yaml:"field_visibility"`
	RequireNestedValueValidation bool   `yaml:"require_nested_value_validation"`
}
