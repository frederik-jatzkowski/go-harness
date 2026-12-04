package skill

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"text/template"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

//go:embed skill.md.tmpl
var document string

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type content struct {
	Name, Description string
	Layout            modelvalue.Layout
	Rules             checksvalue.Rules
}

func Render(output io.Writer, name, purpose string, layout modelvalue.Layout, rules checksvalue.Rules) error {
	if len(name) >= 64 || !validName.MatchString(name) {
		return fmt.Errorf("skill name must be under 64 characters and use lowercase letters, digits, or single hyphens between words")
	}
	purpose = strings.Join(strings.Fields(purpose), " ")
	if purpose == "" {
		return fmt.Errorf("skill description must not be empty")
	}
	description, err := json.Marshal(purpose)
	if err != nil {
		return err
	}
	view := content{Name: name, Description: string(description), Layout: layout, Rules: rules}
	compiled, err := template.New("skill").Parse(strings.ReplaceAll(document, "\r\n", "\n"))
	if err != nil {
		return err
	}
	var buffer bytes.Buffer
	if err := compiled.Execute(&buffer, view); err != nil {
		return err
	}
	_, err = buffer.WriteTo(output)
	return err
}
