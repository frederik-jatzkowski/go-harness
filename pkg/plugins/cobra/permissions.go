package cobra

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

func (cobra) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "command_existence", Label: "Command existence", Action: "introduce or remove commands"},
		{Key: "command_definition", Label: "Command definition", Action: "change command names, arguments, dependencies, or behavior"},
		{Key: "flag_existence", Label: "Flag existence", Action: "introduce or remove command-line flags"},
		{Key: "flag_definition", Label: "Flag definition", Action: "change flag names, types, defaults, or meanings"},
	}
}
