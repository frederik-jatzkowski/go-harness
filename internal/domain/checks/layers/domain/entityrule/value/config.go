package entityrulevalue

type Config struct {
	FieldVisibility string `mapstructure:"field_visibility"`
}

func DefaultConfig() Config { return Config{FieldVisibility: "unexported"} }
