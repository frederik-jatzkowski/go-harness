package enumsvalue

type Config struct {
	ReserveZeroValue      bool `mapstructure:"reserve_zero_value"`
	RequireTextMarshaling bool `mapstructure:"require_text_marshaling"`
}
