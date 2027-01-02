// Package session loads the module that a command works on.
package session

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"

	"github.com/frederik-jatzkowski/go-harness/internal/application/harness"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/config"
	"github.com/frederik-jatzkowski/go-harness/internal/infrastructure/source"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Session holds the compiled-in plugins and the flags that all commands share.
type Session struct {
	Root, Filename, Tags string

	plugins []plugin.Plugin
}

func New(plugins []plugin.Plugin) *Session { return &Session{plugins: plugins} }

// Settings makes the root absolute and loads the configuration.
func (s *Session) Settings() (config.Config, error) {
	root, err := filepath.Abs(s.Root)
	if err != nil {
		return config.Config{}, err
	}
	s.Root = root
	settings, err := config.Load(root, s.Path(cmp.Or(s.Filename, "go-harness.yaml")), s.plugins)
	if err != nil {
		return config.Config{}, fmt.Errorf("config: %w", err)
	}
	return settings, nil
}

// Path resolves a path relative to the root.
func (s *Session) Path(name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(s.Root, name)
}

// Recognize loads the source and prints recognition findings.
func (s *Session) Recognize(app *harness.App, withoutVCS bool, output io.Writer) (*plugin.Program, error) {
	program, err := source.Parse(s.Root, s.Tags, withoutVCS)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	return program, PrintFindings(output, app.Recognize(program))
}
