package config

import (
	"encoding"
	"fmt"
	"reflect"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	yamlUnmarshaler = reflect.TypeFor[yaml.Unmarshaler]()
	textUnmarshaler = reflect.TypeFor[encoding.TextUnmarshaler]()
)

// checkScalars rejects conversions that the YAML library performs silently, such
// as truncating 1.5 to an integer or reading a number as a string.
func checkScalars(node *yaml.Node, target reflect.Type, path string) error {
	if node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	for target.Kind() == reflect.Pointer {
		target = target.Elem()
	}
	pointer := reflect.PointerTo(target)
	if node.Tag == "!!null" || pointer.Implements(yamlUnmarshaler) || pointer.Implements(textUnmarshaler) {
		return nil
	}
	switch target.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if node.Tag == "!!float" {
			return fmt.Errorf("line %d: %s must be an integer", node.Line, path)
		}
	case reflect.String:
		if node.Kind == yaml.ScalarNode && node.Tag != "!!str" {
			return fmt.Errorf("line %d: %s must be a string", node.Line, path)
		}
	case reflect.Slice, reflect.Array:
		if node.Kind == yaml.SequenceNode {
			for i, child := range node.Content {
				if err := checkScalars(child, target.Elem(), fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	case reflect.Map, reflect.Struct:
		if node.Kind != yaml.MappingNode {
			return nil
		}
		for i := 0; i+1 < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			element, name := target, path
			if key.Tag != "!!merge" {
				name = strings.TrimPrefix(path+"."+key.Value, ".")
				if target.Kind() == reflect.Map {
					element = target.Elem()
				} else if element = fieldType(target, key.Value); element == nil {
					continue
				}
			}
			if err := checkScalars(value, element, name); err != nil {
				return err
			}
		}
	}
	return nil
}

// fieldType returns the type of the field that the YAML library selects for key.
func fieldType(target reflect.Type, key string) reflect.Type {
	for field := range target.Fields() {
		name, options, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if !field.IsExported() || name == "-" {
			continue
		}
		if strings.Contains(options, "inline") && field.Type.Kind() == reflect.Struct {
			if nested := fieldType(field.Type, key); nested != nil {
				return nested
			}
			continue
		}
		if name == key || name == "" && strings.ToLower(field.Name) == key {
			return field.Type
		}
	}
	return nil
}
