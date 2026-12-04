package dtovalue

type Config struct {
	AllowEnumTypes      bool `mapstructure:"allow_enum_types"`
	AllowErrorSentinels bool `mapstructure:"allow_error_sentinels"`
}

func DefaultConfig() Config { return Config{AllowEnumTypes: true, AllowErrorSentinels: true} }
