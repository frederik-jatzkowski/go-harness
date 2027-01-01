package report

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Service arranges and filters plugin reports.
type Service struct{}

func NewService() Service { return Service{} }

// ValidateConcepts rejects names that a report cannot contain.
func (Service) ValidateConcepts(name string, selected, known []string) error {
	for _, concept := range selected {
		if !slices.Contains(known, concept) {
			return fmt.Errorf("unknown %s report concept %q", name, concept)
		}
	}
	return nil
}

// Arrange sorts a report and rejects groups with undeclared concepts.
func (s Service) Arrange(report plugin.Report, concepts []string) (plugin.Report, error) {
	report.Sections = slices.Clone(report.Sections)
	for i := range report.Sections {
		groups := slices.Clone(report.Sections[i].Groups)
		for j := range groups {
			if !slices.Contains(concepts, groups[j].Concept) {
				return plugin.Report{}, fmt.Errorf("report section %q uses undeclared concept %q", report.Sections[i].Path, groups[j].Concept)
			}
			groups[j].Entries = sortEntries(groups[j].Entries)
		}
		slices.SortStableFunc(groups, func(a, b plugin.Group) int {
			return cmp.Or(slices.Index(concepts, a.Concept)-slices.Index(concepts, b.Concept), strings.Compare(a.Directory, b.Directory))
		})
		report.Sections[i].Groups = groups
	}
	slices.SortStableFunc(report.Sections, func(a, b plugin.Section) int { return strings.Compare(a.Path, b.Path) })
	return report, nil
}

func sortEntries(entries []plugin.Entry) []plugin.Entry {
	entries = slices.Clone(entries)
	for i := range entries {
		entries[i].Children = sortEntries(entries[i].Children)
	}
	slices.SortStableFunc(entries, func(a, b plugin.Entry) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.File, b.File))
	})
	return entries
}

// Select filters an arranged report. Empty concepts select all of them, and a nil
// changed set selects unchanged entries too.
func (Service) Select(report plugin.Report, concepts []string, changed map[string]bool) plugin.Report {
	result := plugin.Report{Title: report.Title}
	packages := map[string]bool{}
	for file := range changed {
		if (plugin.File{Path: file}).Production() {
			packages[path.Dir(file)] = true
		}
	}
	for _, section := range report.Sections {
		next := plugin.Section{Path: section.Path}
		for _, group := range section.Groups {
			if len(concepts) > 0 && !slices.Contains(concepts, group.Concept) {
				continue
			}
			group.Entries = selectEntries(group.Entries, changed, packages)
			if len(group.Entries) > 0 {
				next.Groups = append(next.Groups, group)
			}
		}
		if len(next.Groups) > 0 {
			result.Sections = append(result.Sections, next)
		}
	}
	return result
}

func selectEntries(entries []plugin.Entry, changed, packages map[string]bool) []plugin.Entry {
	if changed == nil {
		return entries
	}
	var result []plugin.Entry
	for _, entry := range entries {
		entry.Children = selectEntries(entry.Children, changed, packages)
		entry.Modified = changed[entry.File] || packages[entry.Package]
		if !entry.Modified && len(entry.Children) == 0 {
			continue
		}
		if !changed[entry.File] {
			entry.Snippet = nil
		}
		result = append(result, entry)
	}
	return result
}
