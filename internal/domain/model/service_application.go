package model

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"maps"
	"path"
	"slices"
	"strings"
)

func applicationLayer(source modelvalue.Source, layout modelvalue.LayerLayout, groups map[string][]modelvalue.File, docs map[string]string) (modelentity.ApplicationLayer, []modelvalue.Diagnostic) {
	var packages []modelentity.Package
	var diagnostics []modelvalue.Diagnostic
	areas := map[string][]string{}
	allApps := map[string]bool{}
	entriesByApp := map[string][]modelvalue.Declaration{}
	filesByApp := map[string][]modelvalue.File{}
	dtos := map[string][]modelentity.DTO{}
	mappings := map[string][]modelentity.Mapping{}
	for _, dir := range slices.Sorted(maps.Keys(groups)) {
		files := groups[dir]
		local := relative(layout.Path, dir)
		if selector := uncheckedSelector(layout.Unchecked, local); selector != "" {
			areas[selector] = append(areas[selector], dir)
			continue
		}
		parts := strings.Split(local, "/")
		if local == "." || parts[0] == "dto" || parts[0] == "mapping" || len(parts) > 2 || len(parts) == 2 && parts[1] != "dto" && parts[1] != "mapping" {
			diagnostics = append(diagnostics, diagnostic(source.Positions.Position(files[0].AST.Package), "application-layout", "use an App directory with optional dto and mapping packages"))
			continue
		}
		role := "app"
		if len(parts) == 2 {
			role = parts[1]
		}
		app := parts[0]
		allApps[app] = true
		diagnostics = append(diagnostics, packageNames(source, files, path.Base(dir))...)
		entries, findings := declarations(source, files, role, docs)
		diagnostics = append(diagnostics, findings...)
		switch role {
		case "app":
			entriesByApp[app] = entries
			filesByApp[app] = files
		case "dto":
			for _, entry := range entries {
				dtos[app] = append(dtos[app], modelentity.NewDTO(entry))
			}
		case "mapping":
			for _, entry := range entries {
				mappings[app] = append(mappings[app], modelentity.NewMapping(entry))
			}
		}
		packages = append(packages, modelentity.NewPackage(dir, packagePath(source.Module, dir), role, nil))
	}
	for _, file := range source.Paths {
		dir := path.Dir(file)
		if !inside(layout.Path, dir) || dir == layout.Path || path.Dir(dir) != layout.Path || strings.HasSuffix(file, ".go") {
			continue
		}
		name := path.Base(dir)
		if allApps[name] {
			filesByApp[name] = append(filesByApp[name], modelvalue.File{Path: file})
		}
	}
	var apps []modelentity.App
	for _, app := range slices.Sorted(maps.Keys(allApps)) {
		apps = append(apps, modelentity.NewApp(path.Join(layout.Path, app), entriesByApp[app], filesByApp[app], dtos[app], mappings[app]))
	}
	return modelentity.NewApplicationLayer(layout.Path, packages, apps, uncheckedAreas(layout.Unchecked, areas)), diagnostics
}
