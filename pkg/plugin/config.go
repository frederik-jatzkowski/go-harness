package plugin

// Config is a plugin's block in the configuration file, without `permissions`.
type Config struct {
	decode func(target any) error
}

// NewConfig returns a Config backed by decode. go-harness creates the Config for
// a run; use NewConfig to test a plugin on its own.
func NewConfig(decode func(target any) error) Config { return Config{decode: decode} }

// Decode writes the options into target, a pointer to a struct with `yaml` field
// tags. Omitted options keep the value already in target, so set defaults first.
// Unknown options and values of the wrong type are errors.
func (c Config) Decode(target any) error {
	if c.decode == nil {
		return nil
	}
	return c.decode(target)
}
