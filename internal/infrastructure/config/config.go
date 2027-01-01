// Package config loads the configuration file and creates the enabled plugins.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/internal/application/harness/dto"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"go.yaml.in/yaml/v3"
)

const migrationGuide = "https://github.com/frederik-jatzkowski/go-harness/blob/main/docs/migration.md"

// DefaultCommand runs go-harness as a tool of the checked module.
const DefaultCommand = "go tool go-harness"

var validName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// Config is the effective configuration of one run.
type Config struct {
	Plugins   []dto.Plugin
	Unchecked []string
	// Permissions lists the configured permissions in skill order.
	Permissions []Policy
	// Command runs go-harness. Generated skills refer to it.
	Command string
}

// Policy is the configured value of a permission.
type Policy struct {
	plugin.Permission
	Value string
}

type fileOptions struct {
	Unchecked   []string
	Permissions map[string]string
	Skill       struct{ Command string }
	Plugins     map[string]any
}

func corePermissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "unchecked_package_existence", Label: "Unchecked package existence", Action: "exempt packages from architecture rules or remove exemptions"},
		{Key: "unchecked_package_definition", Label: "Unchecked package definition", Action: "change the scope or placement of an unchecked package exemption"},
	}
}

// Load reads filename and creates its plugins in the order of available.
func Load(root, filename string, available []plugin.Plugin) (Config, error) {
	names := map[string]bool{}
	for _, item := range available {
		name := item.Name()
		if !validName.MatchString(name) {
			return Config{}, fmt.Errorf("invalid plugin name %q", name)
		}
		if names[name] {
			return Config{}, fmt.Errorf("plugin %q is registered twice", name)
		}
		names[name] = true
	}
	document, err := read(filename)
	if err != nil {
		return Config{}, err
	}
	if get(document, "architecture") != nil {
		return Config{}, fmt.Errorf("the architecture key was replaced by plugins; see %s", migrationGuide)
	}
	options := fileOptions{Skill: struct{ Command string }{DefaultCommand}}
	if err := decode(document, "", &options); err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(options.Skill.Command) == "" || strings.ContainsAny(options.Skill.Command, "`\r\n") {
		return Config{}, errors.New("skill.command must be a nonempty single line without backticks")
	}
	known := strings.Join(slices.Sorted(maps.Keys(names)), ", ")
	if len(options.Plugins) == 0 {
		return Config{}, fmt.Errorf("enable at least one plugin under plugins; available: %s", known)
	}
	for _, name := range slices.Sorted(maps.Keys(options.Plugins)) {
		if !names[name] {
			return Config{}, fmt.Errorf("unknown plugin %q; available: %s", name, known)
		}
	}
	result := Config{Unchecked: options.Unchecked, Command: options.Skill.Command}
	claims := map[string][]plugin.Claim{}
	blocks := get(document, "plugins")
	for _, item := range available {
		name := item.Name()
		block := get(blocks, name)
		if block == nil {
			continue
		}
		enabled, policies, err := create(item, block)
		if err != nil {
			return Config{}, err
		}
		for _, claim := range enabled.Claims {
			claims[name] = append(claims[name], claim)
		}
		result.Plugins = append(result.Plugins, enabled)
		result.Permissions = append(result.Permissions, policies...)
	}
	policies, err := permissions("permissions", corePermissions(), options.Permissions)
	if err != nil {
		return Config{}, err
	}
	result.Permissions = append(result.Permissions, policies...)
	if err := program.NewService().ValidateOwnership(claims, options.Unchecked); err != nil {
		return Config{}, err
	}
	for _, item := range result.Plugins {
		for _, claim := range item.Claims {
			if info, err := os.Stat(filepath.Join(root, claim.Path)); err != nil || !info.IsDir() {
				return Config{}, fmt.Errorf("layer directory %q is missing or inaccessible", claim.Path)
			}
		}
	}
	return result, nil
}

func create(item plugin.Plugin, block *yaml.Node) (dto.Plugin, []Policy, error) {
	prefix := "plugins." + item.Name()
	if block.Tag != "!!null" && block.Kind != yaml.MappingNode {
		return dto.Plugin{}, nil, fmt.Errorf("line %d: %s must be a mapping", block.Line, prefix)
	}
	options := *block
	options.Content = nil
	var values map[string]string
	for i := 0; i+1 < len(block.Content); i += 2 {
		if block.Content[i].Value != "permissions" {
			options.Content = append(options.Content, block.Content[i], block.Content[i+1])
			continue
		}
		if err := decode(resolve(block.Content[i+1]), prefix+".permissions", &values); err != nil {
			return dto.Plugin{}, nil, err
		}
	}
	var known []plugin.Permission
	if permissioner, ok := item.(plugin.Permissioner); ok {
		known = permissioner.Permissions()
	}
	policies, err := permissions(prefix+".permissions", known, values)
	if err != nil {
		return dto.Plugin{}, nil, err
	}
	decoded := false
	instance, err := item.New(plugin.NewConfig(func(target any) error {
		decoded = true
		return decode(&options, prefix, target)
	}))
	if err != nil {
		if strings.Contains(err.Error(), prefix) {
			return dto.Plugin{}, nil, err
		}
		return dto.Plugin{}, nil, fmt.Errorf("%s: %w", prefix, err)
	}
	if !decoded && len(options.Content) > 0 {
		return dto.Plugin{}, nil, fmt.Errorf("line %d: unknown option %s.%s", options.Content[0].Line, prefix, options.Content[0].Value)
	}
	result := dto.Plugin{Name: item.Name(), Instance: instance}
	if claimer, ok := instance.(plugin.Claimer); ok {
		result.Claims = claimer.Claims()
	}
	return result, policies, nil
}

func permissions(prefix string, known []plugin.Permission, values map[string]string) ([]Policy, error) {
	var result []Policy
	keys := map[string]bool{}
	for _, permission := range known {
		keys[permission.Key] = true
		value, configured := values[permission.Key]
		if !configured {
			value = permission.Default
		}
		switch value {
		case "":
		case "free", "confirm", "avoid":
			result = append(result, Policy{permission, value})
		default:
			return nil, fmt.Errorf("%s.%s must be free, confirm, or avoid, got %q", prefix, permission.Key, value)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if !keys[key] {
			return nil, fmt.Errorf("unknown %s.%s", prefix, key)
		}
	}
	return result, nil
}

func read(filename string) (*yaml.Node, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var document yaml.Node
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&document); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(document.Content) == 0 {
		return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}, nil
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return nil, cmp.Or(err, errors.New("the configuration file must contain a single YAML document"))
	}
	if err := checkDepth(document.Content[0], 0); err != nil {
		return nil, err
	}
	return resolve(document.Content[0]), nil
}

func resolve(node *yaml.Node) *yaml.Node {
	for node != nil && node.Kind == yaml.AliasNode {
		node = node.Alias
	}
	return node
}

func get(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return resolve(mapping.Content[i+1])
		}
	}
	return nil
}
