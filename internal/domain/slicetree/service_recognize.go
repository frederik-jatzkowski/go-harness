package slicetree

import (
	"fmt"
	"go/token"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize returns the slices below the layout's root, ordered by path. Every
// directory between the root and a slice must be a slice as well.
func (Service) Recognize(pass *plugin.Pass, layout slicetreevalue.Layout) ([]slicetreeentity.Slice, []plugin.Finding) {
	syntax := program.NewService()
	var findings []plugin.Finding
	packages := map[string]plugin.Package{}
	roles := map[string][]slicetreeentity.Role{}
	positions := map[string]token.Position{}
	for _, pkg := range pass.Packages() {
		position := pass.Program.Positions.Position(pkg.Files[0].AST.Package)
		invalid := func(format string, args ...any) {
			findings = append(findings, plugin.Finding{Position: position, Rule: layout.Rule, Message: fmt.Sprintf(format, args...)})
		}
		var parts []string
		if local := syntax.Relative(layout.Root, pkg.Dir); local != "." {
			parts = strings.Split(local, "/")
		}
		role := ""
		if len(parts) > 0 && slices.Contains(layout.Roles, parts[len(parts)-1]) {
			role = parts[len(parts)-1]
			parts = parts[:len(parts)-1]
		}
		if nested := slices.IndexFunc(parts, func(part string) bool { return slices.Contains(layout.Roles, part) }); nested >= 0 {
			invalid("move the package out of the %s directory, which cannot contain other packages", parts[nested])
			continue
		}
		depth := len(parts)
		if layout.Container {
			depth--
		}
		if depth < 0 {
			invalid("move the package to a directory below %s", layout.Root)
			continue
		}
		if layout.MaxDepth > 0 && depth > layout.MaxDepth {
			invalid("nesting exceeds %s of %d", layout.DepthOption, layout.MaxDepth)
			continue
		}
		findings = append(findings, syntax.PackageNames(pass.Program, pkg.Files, path.Base(pkg.Dir))...)
		slicePath := path.Join(append([]string{"."}, parts...)...)
		if _, seen := positions[slicePath]; !seen {
			positions[slicePath] = position
		}
		if role == "" {
			packages[slicePath] = pkg
			continue
		}
		declarations, misplaced := syntax.Declarations(pass.Program, pkg.Files, "dto")
		findings = append(findings, misplaced...)
		roles[slicePath] = append(roles[slicePath], slicetreeentity.NewRole(role, pkg, declarations))
	}

	missing := map[string]bool{}
	for _, slicePath := range slices.Sorted(maps.Keys(positions)) {
		for current := slicePath; ; current = path.Dir(current) {
			if _, ok := packages[current]; !ok && !missing[current] && !(layout.Container && current == ".") {
				missing[current] = true
				findings = append(findings, plugin.Finding{Position: positions[slicePath], Rule: layout.Rule, Message: "add a package in " + path.Join(layout.Root, current) + ", which contains this one"})
			}
			if current == "." {
				break
			}
		}
	}

	children := map[string][]plugin.Package{}
	var result []slicetreeentity.Slice
	for _, slicePath := range slices.Backward(slices.Sorted(maps.Keys(packages))) {
		pkg := packages[slicePath]
		declarations, misplaced := syntax.Declarations(pass.Program, pkg.Files, "slice")
		findings = append(findings, misplaced...)
		slices.Reverse(children[slicePath])
		result = append(result, slicetreeentity.NewSlice(slicePath, pkg, pass.Program.Positions, declarations, roles[slicePath], children[slicePath]))
		if slicePath != "." {
			parent := path.Dir(slicePath)
			children[parent] = append(children[parent], pkg)
		}
	}
	slices.Reverse(result)
	return result, findings
}
