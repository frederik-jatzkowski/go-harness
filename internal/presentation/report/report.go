package report

import (
	"bytes"
	"fmt"
	"go/format"
	"go/token"
	"io"
	"net/url"
	"strconv"
	"strings"

	reportvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/report/value"
)

func Render(output io.Writer, model reportvalue.Model, linkPrefix string) error {
	var buffer bytes.Buffer
	title := map[string]string{"domain": "Domain", "application": "Application"}[model.Layer]
	fmt.Fprintf(&buffer, "# %s\n\nModule %s\n", title, code(model.Module))
	for _, section := range model.Sections {
		fmt.Fprintf(&buffer, "\n## %s\n", section.Path)
		for _, group := range section.Groups {
			heading := group.Concept
			if group.Directory != "" {
				heading += " — " + group.Directory
			}
			fmt.Fprintf(&buffer, "\n### %s\n\n", heading)
			for _, entry := range group.Entries {
				if err := renderEntry(&buffer, model.Positions, entry, "", linkPrefix); err != nil {
					return err
				}
			}
		}
	}
	_, err := buffer.WriteTo(output)
	return err
}

func renderEntry(buffer *bytes.Buffer, positions *token.FileSet, entry reportvalue.Entry, indent, prefix string) error {
	fmt.Fprintf(buffer, "%s- %s", indent, link(entry, prefix))
	if entry.Modified {
		buffer.WriteString(" (modified)")
	}
	buffer.WriteByte('\n')
	indent += "  "
	if entry.Snippet != nil {
		var declaration bytes.Buffer
		if err := format.Node(&declaration, positions, entry.Snippet); err != nil {
			return fmt.Errorf("format %s: %w", entry.File, err)
		}
		fence := "```"
		for strings.Contains(declaration.String(), fence) {
			fence += "`"
		}
		fmt.Fprintf(buffer, "\n%s%sgo\n", indent, fence)
		for line := range strings.SplitSeq(strings.TrimRight(declaration.String(), "\n"), "\n") {
			fmt.Fprintf(buffer, "%s%s\n", indent, line)
		}
		fmt.Fprintf(buffer, "%s%s\n\n", indent, fence)
	}
	if len(entry.References) > 0 {
		links := make([]string, 0, len(entry.References))
		for _, reference := range entry.References {
			links = append(links, link(reference, prefix))
		}
		fmt.Fprintf(buffer, "\n%sReferences %s\n\n", indent, strings.Join(links, ", "))
	}
	for _, child := range entry.Children {
		if err := renderEntry(buffer, positions, child, indent, prefix); err != nil {
			return err
		}
	}
	return nil
}

func code(label string) string {
	delimiter := "`"
	for strings.Contains(label, delimiter) {
		delimiter += "`"
	}
	return delimiter + label + delimiter
}

func link(entry reportvalue.Entry, prefix string) string {
	target := url.URL{Path: prefix + entry.File}
	if entry.Line > 0 {
		target.Fragment = "L" + strconv.Itoa(entry.Line)
	}
	return "[" + code(entry.Name) + "](<" + target.String() + ">)"
}
