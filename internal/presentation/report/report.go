package report

import (
	"bytes"
	_ "embed"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"io"
	"strings"
	"text/template"
)

//go:embed report.md.tmpl
var markdown string

func Render(output io.Writer, architecture modelentity.Architecture) error {
	compiled, err := template.New("report").Funcs(template.FuncMap{
		"indent": func(prefix, text string) string {
			return prefix + strings.ReplaceAll(text, "\n", "\n"+prefix)
		},
		"inline": func(text string) string {
			delimiter := "`"
			for strings.Contains(text, delimiter) {
				delimiter += "`"
			}
			return delimiter + " " + text + " " + delimiter
		},
	}).Parse(markdown)
	if err != nil {
		return err
	}
	var buffer bytes.Buffer
	if err := compiled.Execute(&buffer, architecture); err != nil {
		return err
	}
	_, err = buffer.WriteTo(output)
	return err
}
