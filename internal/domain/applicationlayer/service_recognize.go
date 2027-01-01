package applicationlayer

import (
	"maps"
	"path"
	"slices"
	"strings"

	applicationlayerentity "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/entity"
	applicationlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/applicationlayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize assigns a role to every checked package and declaration.
func (Service) Recognize(pass *plugin.Pass, options applicationlayervalue.Options) (applicationlayerentity.ApplicationLayer, []plugin.Finding) {
	source, syntax := pass.Program, program.NewService()
	var diagnostics []plugin.Finding
	allApps := map[string]bool{}
	entriesByApp := map[string][]plugin.Declaration{}
	filesByApp := map[string][]plugin.File{}
	dtos := map[string][]applicationlayerentity.DTO{}
	mappings := map[string][]applicationlayerentity.Mapping{}
	for _, pkg := range pass.Packages() {
		files := pkg.Files
		local := syntax.Relative(options.Path, pkg.Dir)
		parts := strings.Split(local, "/")
		if local == "." || parts[0] == "dto" || parts[0] == "mapping" || len(parts) > 2 || len(parts) == 2 && parts[1] != "dto" && parts[1] != "mapping" {
			diagnostics = append(diagnostics, plugin.Finding{Position: source.Positions.Position(files[0].AST.Package), Rule: "application-layout", Message: "use an App directory with optional dto and mapping packages"})
			continue
		}
		role := "app"
		if len(parts) == 2 {
			role = parts[1]
		}
		app := parts[0]
		allApps[app] = true
		diagnostics = append(diagnostics, syntax.PackageNames(source, files, path.Base(pkg.Dir))...)
		entries, findings := syntax.Declarations(source, files, role)
		diagnostics = append(diagnostics, findings...)
		switch role {
		case "app":
			entriesByApp[app] = entries
			filesByApp[app] = files
		case "dto":
			for _, entry := range entries {
				dtos[app] = append(dtos[app], applicationlayerentity.NewDTO(entry))
			}
		case "mapping":
			for _, entry := range entries {
				mappings[app] = append(mappings[app], applicationlayerentity.NewMapping(entry))
			}
		}
	}
	for _, file := range source.Paths {
		dir := path.Dir(file)
		if path.Dir(dir) != options.Path || strings.HasSuffix(file, ".go") {
			continue
		}
		name := path.Base(dir)
		if allApps[name] {
			filesByApp[name] = append(filesByApp[name], plugin.File{Path: file})
		}
	}
	var apps []applicationlayerentity.App
	for _, app := range slices.Sorted(maps.Keys(allApps)) {
		apps = append(apps, applicationlayerentity.NewApp(path.Join(options.Path, app), entriesByApp[app], filesByApp[app], dtos[app], mappings[app]))
	}
	return applicationlayerentity.NewApplicationLayer(options.Path, apps, pass.UncheckedPackages()), diagnostics
}
