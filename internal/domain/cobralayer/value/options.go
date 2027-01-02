package cobralayervalue

// Options configures the command tree.
type Options struct {
	Path            string
	Unchecked       []string
	MaxCommandDepth int `yaml:"max_command_depth"`
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options { return Options{Path: "internal/presentation/cli"} }
