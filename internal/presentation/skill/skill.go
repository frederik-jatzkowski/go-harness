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
	skillvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/skill/value"
)

//go:embed skill.md.tmpl
var document string

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type content struct {
	Name, Description string
	Layout            modelvalue.Layout
	Rules             checksvalue.Rules
	Permissions       []string
}

func Render(output io.Writer, name, purpose string, layout modelvalue.Layout, rules checksvalue.Rules, permissions map[string]string) error {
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
	view := content{Name: name, Description: string(description), Layout: layout, Rules: rules, Permissions: permissionItems(permissions, layout.Domain != nil)}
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

func permissionItems(values map[string]string, hasDomain bool) []string {
	var items []string
	for _, permission := range skillvalue.Permissions() {
		policy, configured := values[permission.Key]
		if !configured && hasDomain && (permission.Key == "config_existence" || permission.Key == "config_definition") {
			policy = "confirm"
		}
		var text string
		switch policy {
		case "":
			continue
		case "free":
			text = "You may " + permission.Action + " within the architecture rules and the user's request."
		case "confirm":
			text = "Before you " + permission.Action + ", obtain the user's explicit approval, preferably by showing the exact proposed changes in a plan snippet. Use the ask tool when a decision needs to be resolved separately."
		case "avoid":
			text = "You may " + permission.Action + " only when the user explicitly requests that specific change. If a broader task depends on it, explain the dependency and wait for an explicit request before making the change."
		}
		items = append(items, fmt.Sprintf("%d. **%s.** %s", len(items)+1, permission.Label, text))
	}
	return items
}
