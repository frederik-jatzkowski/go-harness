// Package plugins lists the plugins that ship with go-harness.
package plugins

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins/application"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins/domain"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins/enums"
)

// Default returns the curated plugins. The configuration file decides which of
// them run.
func Default() []plugin.Plugin {
	return []plugin.Plugin{domain.New(), application.New(), enums.New()}
}
