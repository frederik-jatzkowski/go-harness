package program

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// ValidateOwnership rejects malformed or overlapping claims and unchecked paths.
// Unchecked paths are relative to the module root.
func (Service) ValidateOwnership(claims map[string][]plugin.Claim, unchecked []string) error {
	selectors := slices.Clone(unchecked)
	var roots []string
	for _, name := range slices.Sorted(maps.Keys(claims)) {
		for _, claim := range claims[name] {
			if !validPath(claim.Path, false) || claim.Path == "." {
				return fmt.Errorf("invalid layer directory %q", claim.Path)
			}
			for _, root := range roots {
				if inside(root, claim.Path) || inside(claim.Path, root) {
					return fmt.Errorf("overlapping layer roots %q and %q", root, claim.Path)
				}
			}
			roots = append(roots, claim.Path)
			for _, selector := range claim.Unchecked {
				if !validPath(selector, true) {
					return fmt.Errorf("invalid unchecked selector %q", selector)
				}
				selectors = append(selectors, path.Join(claim.Path, selector))
			}
		}
	}
	for i, selector := range selectors {
		if !validPath(selector, true) {
			return fmt.Errorf("invalid unchecked selector %q", selector)
		}
		for _, other := range selectors[:i] {
			if overlaps(strings.Split(selector, "/"), strings.Split(other, "/")) {
				return fmt.Errorf("overlapping unchecked selectors %q and %q", selector, other)
			}
		}
	}
	return nil
}

// Assign records the owner and exemption of every directory and package. If any
// plugin claims a directory, each remaining package is a finding.
func (Service) Assign(program *plugin.Program, claims map[string][]plugin.Claim, unchecked []string) []plugin.Finding {
	for i := range program.Directories {
		dir := &program.Directories[i]
		dir.Owner, dir.Unchecked = ownership(dir.Path, claims, unchecked)
	}
	var findings []plugin.Finding
	for i := range program.Packages {
		pkg := &program.Packages[i]
		pkg.Owner, pkg.Unchecked = ownership(pkg.Dir, claims, unchecked)
		if pkg.Owner == "" && pkg.Unchecked == "" && len(claims) > 0 {
			findings = append(findings, plugin.Finding{Position: program.Positions.Position(pkg.Files[0].AST.Package), Rule: "recognition", Message: "package needs a configured layer or an explicit unchecked path"})
		}
	}
	return findings
}

func ownership(dir string, claims map[string][]plugin.Claim, unchecked []string) (owner, selector string) {
	if selector := matchingSelector(unchecked, dir); selector != "" {
		return "", selector
	}
	for name, owned := range claims {
		for _, claim := range owned {
			if inside(claim.Path, dir) {
				return name, matchingSelector(claim.Unchecked, NewService().Relative(claim.Path, dir))
			}
		}
	}
	return "", ""
}

// Relative returns dir relative to one of its ancestors.
func (Service) Relative(root, dir string) string {
	if root == dir {
		return "."
	}
	return strings.TrimPrefix(dir, root+"/")
}

func inside(root, dir string) bool { return root == dir || strings.HasPrefix(dir, root+"/") }

func matchingSelector(selectors []string, dir string) string {
	for _, selector := range selectors {
		if matchPath(strings.Split(selector, "/"), strings.Split(dir, "/")) {
			return selector
		}
	}
	return ""
}

func matchPath(pattern, dir []string) bool {
	if len(pattern) == 0 {
		return len(dir) == 0
	}
	if pattern[0] == "**" {
		return matchPath(pattern[1:], dir) || len(dir) > 0 && matchPath(pattern, dir[1:])
	}
	return len(dir) > 0 && pattern[0] == dir[0] && matchPath(pattern[1:], dir[1:])
}

func validPath(input string, glob bool) bool {
	if input == "" || path.IsAbs(input) || path.Clean(input) != input || strings.ContainsAny(input, "\\:") {
		return false
	}
	for _, segment := range strings.Split(input, "/") {
		if segment == ".." || strings.ContainsAny(segment, "*?[]") && !(glob && segment == "**") {
			return false
		}
	}
	return true
}
func overlaps(a, b []string) bool {
	visited := map[[2]int]bool{}
	var match func(int, int) bool
	match = func(i, j int) bool {
		state := [2]int{i, j}
		if visited[state] {
			return false
		}
		visited[state] = true
		if i == len(a) && j == len(b) {
			return true
		}
		starA := i < len(a) && a[i] == "**"
		starB := j < len(b) && b[j] == "**"
		if starA && match(i+1, j) || starB && match(i, j+1) {
			return true
		}
		if i == len(a) || j == len(b) {
			return false
		}
		switch {
		case starA:
			return match(i, j+1)
		case starB:
			return match(i+1, j)
		case a[i] == b[j]:
			return match(i+1, j+1)
		default:
			return false
		}
	}
	return match(0, 0)
}
