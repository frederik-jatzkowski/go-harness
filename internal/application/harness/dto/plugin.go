package dto

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

// Plugin is an enabled plugin with its validated configuration.
type Plugin struct {
	Name     string
	Instance plugin.Instance
	Claims   []plugin.Claim
}
