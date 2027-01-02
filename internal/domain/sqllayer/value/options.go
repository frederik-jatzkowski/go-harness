package sqllayervalue

// Options configures the databases.
type Options struct {
	Path          string
	Unchecked     []string
	MaxTableDepth int `yaml:"max_table_depth"`
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options { return Options{Path: "internal/infrastructure/sql", MaxTableDepth: 1} }
