package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

const maxDepth = 100

var (
	errorLine    = regexp.MustCompile(`^(?:yaml: )?line (\d+): (.*)$`)
	collection   = regexp.MustCompile(`^cannot unmarshal !!(map|seq) `)
	unknownField = regexp.MustCompile(`^field .* not found in type .*$`)
)

// location is a key's path and line in the configuration file.
type location struct {
	path string
	line int
}

// decode strictly decodes a mapping and describes errors by configuration key.
// The YAML library supports strict decoding only from text, so the node is
// written in block style, which puts every key on its own line.
func decode(node *yaml.Node, prefix string, target any) error {
	if node == nil || node.Tag == "!!null" {
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: %s must be a mapping", node.Line, prefix)
	}
	if err := checkScalars(node, reflect.TypeOf(target), prefix); err != nil {
		return err
	}
	text, err := yaml.Marshal(blockStyle(node))
	if err != nil {
		return err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(text))
	decoder.KnownFields(true)
	err = decoder.Decode(target)
	if err == nil || errors.Is(err, io.EOF) {
		return nil
	}
	var copied yaml.Node
	if yaml.Unmarshal(text, &copied) != nil || len(copied.Content) == 0 {
		return fmt.Errorf("%s: %w", prefix, err)
	}
	locations, containers := map[int]location{}, map[int]location{}
	locate(copied.Content[0], node, prefix, locations, containers)
	messages := []string{strings.TrimPrefix(err.Error(), "yaml: ")}
	var mismatch *yaml.TypeError
	if errors.As(err, &mismatch) {
		messages = mismatch.Errors
	}
	for i, message := range messages {
		parts := errorLine.FindStringSubmatch(message)
		if parts == nil {
			continue
		}
		line, _ := strconv.Atoi(parts[1])
		place, ok := locations[line]
		// The library reports a nonempty mapping or list at its first child.
		if container, found := containers[line]; found && collection.MatchString(parts[2]) {
			place = container
		}
		switch {
		case !ok:
			messages[i] = prefix + ": " + parts[2]
		case unknownField.MatchString(parts[2]):
			messages[i] = fmt.Sprintf("line %d: unknown option %s", place.line, place.path)
		default:
			messages[i] = fmt.Sprintf("line %d: %s: %s", place.line, place.path, parts[2])
		}
	}
	return errors.New(strings.Join(messages, "\n"))
}

// blockStyle copies a node without flow style, comments, or aliases.
func blockStyle(node *yaml.Node) *yaml.Node {
	if node.Kind == yaml.AliasNode {
		return blockStyle(node.Alias)
	}
	result := &yaml.Node{Kind: node.Kind, Tag: node.Tag, Value: node.Value, Style: node.Style &^ yaml.FlowStyle}
	for _, child := range node.Content {
		result.Content = append(result.Content, blockStyle(child))
	}
	return result
}

func locate(copied, original *yaml.Node, path string, locations, containers map[int]location) {
	if original.Kind == yaml.AliasNode {
		original = original.Alias
	}
	if len(copied.Content) > 0 {
		if _, seen := containers[copied.Content[0].Line]; !seen {
			containers[copied.Content[0].Line] = location{path, original.Line}
		}
	}
	for i := 0; i < len(copied.Content); i++ {
		child, source, name := copied.Content[i], original.Content[i], fmt.Sprintf("%s[%d]", path, i)
		if copied.Kind == yaml.MappingNode {
			name = strings.TrimPrefix(path+"."+child.Value, ".")
			locations[child.Line] = location{name, source.Line}
			i++
			child, source = copied.Content[i], original.Content[i]
		} else {
			locations[child.Line] = location{name, source.Line}
		}
		locate(child, source, name, locations, containers)
	}
}

// checkDepth rejects aliases that refer to their own ancestors.
func checkDepth(node *yaml.Node, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("line %d: configuration is nested too deeply", node.Line)
	}
	if node.Kind == yaml.AliasNode {
		return checkDepth(node.Alias, depth+1)
	}
	for _, child := range node.Content {
		if err := checkDepth(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}
