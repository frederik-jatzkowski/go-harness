// Package imports provides a go-harness plugin that denies imports per directory.
package imports

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type options struct {
	Deny []rule
}

type rule struct {
	Directory string
	Packages  []string
}

type imports struct{}

// New returns the plugin.
func New() plugin.Plugin { return imports{} }

func (imports) Name() string { return "imports" }

func (imports) New(config plugin.Config) (plugin.Instance, error) {
	var settings options
	if err := config.Decode(&settings); err != nil {
		return nil, err
	}
	for _, denied := range settings.Deny {
		if denied.Directory == "" || len(denied.Packages) == 0 {
			return nil, fmt.Errorf("each deny entry needs a directory and packages")
		}
	}
	return instance{settings}, nil
}

type instance struct{ options options }

// Check reports denied imports. The plugin claims no directories, so it looks at
// the whole module.
func (i instance) Check(pass *plugin.Pass) {
	for _, pkg := range pass.Program.Packages {
		for _, file := range pkg.Files {
			for _, spec := range file.AST.Imports {
				if name := importPath(spec.Path.Value); i.denied(pkg.Dir, name) {
					pass.Reportf(spec.Pos(), "denied-import", "%s cannot import %s", pkg.Dir, name)
				}
			}
		}
	}
}

func (i instance) denied(dir, name string) bool {
	return slices.ContainsFunc(i.options.Deny, func(denied rule) bool {
		inside := dir == denied.Directory || strings.HasPrefix(dir, denied.Directory+"/")
		return inside && slices.Contains(denied.Packages, name)
	})
}

// Skill is optional. It adds the plugin's conventions to the generated skill.
func (i instance) Skill(plugin.SkillContext) (plugin.Skill, error) {
	var text strings.Builder
	text.WriteString("# Denied imports\n\n")
	for _, denied := range i.options.Deny {
		fmt.Fprintf(&text, "- Packages in `%s` cannot import `%s`.\n", denied.Directory, strings.Join(denied.Packages, "`, `"))
	}
	return plugin.Skill{Title: "Imports", Summary: "Some directories cannot import certain packages.", Reference: text.String()}, nil
}

// Concepts and Report are optional. They provide `go-harness report imports`.
func (instance) Concepts() []string { return []string{"import"} }

func (instance) Report(pass *plugin.Pass) (plugin.Report, error) {
	report := plugin.Report{Title: "Imports"}
	for _, pkg := range pass.Program.Packages {
		var entries []plugin.Entry
		for _, file := range pkg.Files {
			for _, spec := range file.AST.Imports {
				position := pass.Program.Positions.Position(spec.Pos())
				entries = append(entries, plugin.Entry{Name: importPath(spec.Path.Value), File: file.Path, Line: position.Line})
			}
		}
		report.Sections = append(report.Sections, plugin.Section{Path: pkg.Dir, Groups: []plugin.Group{{Concept: "import", Entries: entries}}})
	}
	return report, nil
}

func importPath(literal string) string {
	name, _ := strconv.Unquote(literal)
	return name
}
