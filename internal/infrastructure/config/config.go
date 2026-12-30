package config

import (
	"fmt"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/enums/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/app/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/dto/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/mapping/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/entityrule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/repositoryrule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/service/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/valuerule/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	skillvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/skill/value"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type fileConfig struct {
	Architecture architectureConfig
	Skill        struct {
		Permissions map[string]string
	}
}
type architectureConfig struct {
	Layers    layersConfig
	Unchecked []string
	Enums     enumsvalue.Config
}
type layersConfig struct {
	Domain      *domainConfig
	Application *applicationConfig
}
type domainConfig struct {
	Path                    string
	MaxDomainDepth          int  `mapstructure:"max_domain_depth"`
	DomainPrefixedPackages  bool `mapstructure:"domain_prefixed_packages"`
	AllowAnonymousStructs   bool `mapstructure:"allow_anonymous_structs"`
	AllowUnnamedInterfaces  bool `mapstructure:"allow_unnamed_interfaces"`
	AllowUnnamedConstraints bool `mapstructure:"allow_unnamed_constraints"`
	Unchecked               []string
	Rules                   struct {
		MaxTypesPerFile    int  `mapstructure:"max_types_per_file"`
		RequireSliceReadme bool `mapstructure:"require_slice_readme"`
		Service            servicevalue.Config
		Entity             entityrulevalue.Config
		Value              valuerulevalue.Config
		Repository         repositoryrulevalue.Config
	}
}
type applicationConfig struct {
	Path      string
	Unchecked []string
	Rules     struct {
		App     appvalue.Config
		DTO     dtovalue.Config
		Mapping mappingvalue.Config
	}
}

func Load(root, filename string) (modelvalue.Layout, checksvalue.Rules, map[string]string, error) {
	v := viper.New()
	v.SetConfigFile(filename)
	if err := v.ReadInConfig(); err != nil {
		return modelvalue.Layout{}, checksvalue.Rules{}, nil, err
	}
	v.SetDefault("architecture.enums.reserve_zero_value", true)
	v.SetDefault("architecture.enums.require_text_marshaling", true)
	if v.InConfig("architecture.layers.domain") {
		service := servicevalue.DefaultConfig()
		entity := entityrulevalue.DefaultConfig()
		value := valuerulevalue.DefaultConfig()
		v.SetDefault("architecture.layers.domain.max_domain_depth", 1)
		if _, ok := v.Get("architecture.layers.domain.max_domain_depth").(int); !ok {
			return modelvalue.Layout{}, checksvalue.Rules{}, nil, fmt.Errorf("max_domain_depth must be an integer")
		}
		v.SetDefault("architecture.layers.domain.domain_prefixed_packages", true)
		v.SetDefault("architecture.layers.domain.allow_anonymous_structs", false)
		v.SetDefault("architecture.layers.domain.allow_unnamed_interfaces", false)
		v.SetDefault("architecture.layers.domain.allow_unnamed_constraints", true)
		v.SetDefault("architecture.layers.domain.rules.max_types_per_file", 1)
		v.SetDefault("architecture.layers.domain.rules.require_slice_readme", false)
		v.SetDefault("architecture.layers.domain.rules.service.allow_private_helpers", service.AllowPrivateHelpers)
		v.SetDefault("architecture.layers.domain.rules.service.allow_constructor_error", service.AllowConstructorError)
		v.SetDefault("architecture.layers.domain.rules.service.allow_non_root_entity_args", service.AllowNonRootEntityArgs)
		v.SetDefault("architecture.layers.domain.rules.entity.field_visibility", entity.FieldVisibility)
		v.SetDefault("architecture.layers.domain.rules.value.field_visibility", value.FieldVisibility)
		v.SetDefault("architecture.layers.domain.rules.value.require_nested_value_validation", value.RequireNestedValueValidation)
	}
	if v.InConfig("architecture.layers.application") {
		app := appvalue.DefaultConfig()
		dto := dtovalue.DefaultConfig()
		v.SetDefault("architecture.layers.application.rules.app.allow_constructor_error", app.AllowConstructorError)
		v.SetDefault("architecture.layers.application.rules.app.require_use_case_name_in_exported_methods", app.RequireUseCaseNameInExportedMethods)
		v.SetDefault("architecture.layers.application.rules.app.require_domain_input_validation", app.RequireDomainInputValidation)
		v.SetDefault("architecture.layers.application.rules.dto.allow_enum_types", dto.AllowEnumTypes)
		v.SetDefault("architecture.layers.application.rules.dto.allow_error_sentinels", dto.AllowErrorSentinels)
	}
	var raw fileConfig
	if err := v.UnmarshalExact(&raw, func(c *mapstructure.DecoderConfig) { c.WeaklyTypedInput = false; c.DecodeHook = nil }); err != nil {
		return modelvalue.Layout{}, checksvalue.Rules{}, nil, err
	}
	permissions := raw.Skill.Permissions
	if err := skillvalue.ValidatePermissions(permissions); err != nil {
		return modelvalue.Layout{}, checksvalue.Rules{}, nil, err
	}
	layout := modelvalue.Layout{Unchecked: raw.Architecture.Unchecked}
	rules := checksvalue.Rules{Enums: raw.Architecture.Enums}
	if d := raw.Architecture.Layers.Domain; d != nil {
		layout.Domain = &modelvalue.LayerLayout{Path: d.Path, Unchecked: d.Unchecked}
		layout.MaxDomainDepth = d.MaxDomainDepth
		if d.MaxDomainDepth < 0 {
			return layout, rules, nil, fmt.Errorf("max_domain_depth cannot be negative")
		}
		layout.DomainPrefixedPackages = d.DomainPrefixedPackages
		rules.Signature.AllowAnonymousStructs = d.AllowAnonymousStructs
		rules.Signature.AllowUnnamedInterfaces = d.AllowUnnamedInterfaces
		rules.Signature.AllowUnnamedConstraints = d.AllowUnnamedConstraints
		rules.TypeCount.MaxTypesPerFile = d.Rules.MaxTypesPerFile
		rules.SliceReadme.RequireSliceReadme = d.Rules.RequireSliceReadme
		if d.Rules.MaxTypesPerFile < 0 {
			return layout, rules, nil, fmt.Errorf("max_types_per_file cannot be negative")
		}
		rules.Service, rules.Entity, rules.Value, rules.Repository = d.Rules.Service, d.Rules.Entity, d.Rules.Value, d.Rules.Repository
		for _, visibility := range []string{rules.Entity.FieldVisibility, rules.Value.FieldVisibility} {
			if visibility != "exported" && visibility != "unexported" {
				return layout, rules, nil, fmt.Errorf("field_visibility must be exported or unexported")
			}
		}
	}
	if a := raw.Architecture.Layers.Application; a != nil {
		layout.Application = &modelvalue.LayerLayout{Path: a.Path, Unchecked: a.Unchecked}
		rules.App, rules.DTO, rules.Mapping = a.Rules.App, a.Rules.DTO, a.Rules.Mapping
	}
	return layout, rules, permissions, validate(root, layout)
}
func validate(root string, layout modelvalue.Layout) error {
	selectors := append([]string(nil), layout.Unchecked...)
	var roots []string
	for _, layer := range []*modelvalue.LayerLayout{layout.Domain, layout.Application} {
		if layer == nil {
			continue
		}
		if !validPath(layer.Path, false) || layer.Path == "." {
			return fmt.Errorf("invalid layer directory %q", layer.Path)
		}
		info, err := os.Stat(filepath.Join(root, layer.Path))
		if err != nil || !info.IsDir() {
			return fmt.Errorf("layer directory %q is missing or inaccessible", layer.Path)
		}
		roots = append(roots, layer.Path)
		for _, selector := range layer.Unchecked {
			if !validPath(selector, true) {
				return fmt.Errorf("invalid unchecked selector %q", selector)
			}
			selectors = append(selectors, path.Join(layer.Path, selector))
		}
	}
	if len(roots) == 2 && (roots[0] == roots[1] || strings.HasPrefix(roots[0], roots[1]+"/") || strings.HasPrefix(roots[1], roots[0]+"/")) {
		return fmt.Errorf("overlapping layer roots %q and %q", roots[0], roots[1])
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
