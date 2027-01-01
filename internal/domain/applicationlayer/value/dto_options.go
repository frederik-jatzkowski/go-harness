package applicationlayervalue

// DTOOptions configures the DTO rules.
type DTOOptions struct {
	AllowEnumTypes      bool `yaml:"allow_enum_types"`
	AllowErrorSentinels bool `yaml:"allow_error_sentinels"`
}
