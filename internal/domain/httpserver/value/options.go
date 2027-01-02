package httpservervalue

// Options configures the HTTP server.
type Options struct {
	Path          string
	Unchecked     []string
	MaxRouteDepth int    `yaml:"max_route_depth"`
	BasePath      string `yaml:"base_path"`
}

// DefaultOptions returns the options for omitted keys.
func DefaultOptions() Options { return Options{Path: "internal/presentation/http", BasePath: "/"} }
