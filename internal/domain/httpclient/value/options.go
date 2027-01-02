package httpclientvalue

// Options configures the HTTP clients.
type Options struct {
	Path             string
	Unchecked        []string
	MaxResourceDepth int `yaml:"max_resource_depth"`
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options { return Options{Path: "internal/infrastructure/http"} }
