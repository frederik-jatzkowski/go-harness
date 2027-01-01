package enumsvalue

// Options configures the enum rules.
type Options struct {
	ReserveZeroValue      bool `yaml:"reserve_zero_value"`
	RequireTextMarshaling bool `yaml:"require_text_marshaling"`
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options { return Options{ReserveZeroValue: true, RequireTextMarshaling: true} }
