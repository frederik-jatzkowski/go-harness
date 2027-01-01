package domainlayer

import (
	"go/types"
	"path"
	"strings"

	domainlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Report describes the slices of a recognized layer.
func (Service) Report(layer domainlayerentity.DomainLayer, source *plugin.Program) plugin.Report {
	syntax := program.NewService()
	implementations := infrastructureTypes(source)
	sections := map[string][]plugin.Group{}
	for slice := range layer.AllSlices() {
		var services, repositories, entities, values, configs []plugin.Entry
		if service := slice.Service(); service != nil {
			services = syntax.OperationEntries(service.Declarations(), "Service", service.Path())
		}
		for _, item := range slice.Repositories() {
			entry := item.Declaration().Snippet()
			entry.Children = implementing(item.Declaration().Type, implementations)
			repositories = append(repositories, entry)
		}
		for _, item := range slice.Entities() {
			entities = append(entities, item.Declaration().Snippet())
		}
		for _, item := range slice.Values() {
			values = append(values, item.Declaration().Snippet())
		}
		for _, item := range slice.Configs() {
			configs = append(configs, item.Snippet())
		}
		sections[slice.Path()] = []plugin.Group{
			{Concept: "service", Entries: services}, {Concept: "repo", Entries: repositories},
			{Concept: "entity", Entries: entities}, {Concept: "value", Entries: values}, {Concept: "config", Entries: configs},
		}
	}
	for _, pkg := range layer.Unchecked() {
		local := syntax.Relative(layer.Root(), pkg.Dir)
		section := "."
		for candidate := path.Dir(local); candidate != "."; candidate = path.Dir(candidate) {
			if _, ok := sections[candidate]; ok {
				section = candidate
				break
			}
		}
		sections[section] = append(sections[section], plugin.Group{Concept: "unchecked", Directory: local, Entries: syntax.FileEntries(pkg)})
	}
	report := plugin.Report{Title: "Domain"}
	for name, groups := range sections {
		report.Sections = append(report.Sections, plugin.Section{Path: name, Groups: groups})
	}
	return report
}

func infrastructureTypes(source *plugin.Program) []plugin.Declaration {
	var result []plugin.Declaration
	for _, pkg := range source.Packages {
		if !strings.HasPrefix(pkg.Dir, "internal/infrastructure/") {
			continue
		}
		for _, file := range pkg.Files {
			if !file.Production() {
				continue
			}
			for _, declaration := range source.Declarations(file) {
				if named, ok := declaration.Type.(*types.Named); ok && !types.IsInterface(named) {
					result = append(result, declaration)
				}
			}
		}
	}
	return result
}

func implementing(typ types.Type, candidates []plugin.Declaration) []plugin.Entry {
	if typ == nil {
		return nil
	}
	contract, ok := typ.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	var result []plugin.Entry
	for _, candidate := range candidates {
		entry := candidate.Link()
		entry.Package = path.Dir(candidate.File)
		entry.Name = path.Join(entry.Package, candidate.Name)
		switch {
		case types.Implements(candidate.Type, contract):
		case types.Implements(types.NewPointer(candidate.Type), contract):
			entry.Name = "*" + entry.Name
		default:
			continue
		}
		result = append(result, entry)
	}
	return result
}
