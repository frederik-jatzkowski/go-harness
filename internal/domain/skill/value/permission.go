package skillvalue

import (
	"fmt"
	"maps"
	"slices"
)

type Permission struct {
	Key, Label, Action string
}

// Permissions returns the canonical keys in generated skill order.
func Permissions() []Permission {
	return []Permission{
		{"domain_slice_existence", "Domain slice existence", "introduce or remove domain slices"},
		{"domain_slice_definition", "Domain slice definition", "rename or move domain slices, or change their scope, nesting, or ownership"},
		{"service_existence", "Service existence", "introduce or remove Services"},
		{"service_definition", "Service definition", "change Service type declarations, fields, or dependencies"},
		{"service_public_api", "Service public API", "add, change, or remove exported Service constructors or methods"},
		{"service_private_api", "Service private API", "add, change, or remove unexported Service methods or helpers"},
		{"repository_existence", "Repository existence", "introduce or remove repository contracts"},
		{"repository_definition", "Repository definition", "rename repository interfaces or change their responsibility"},
		{"repository_public_api", "Repository public API", "add, change, or remove repository operations, including operations inherited through embedding"},
		{"aggregate_root_existence", "Aggregate root existence", "designate an entity as an aggregate root or remove that designation"},
		{"aggregate_root_definition", "Aggregate root definition", "change which entities an aggregate root owns or which invariants it protects"},
		{"entity_existence", "Entity existence", "introduce or remove entity types"},
		{"entity_definition", "Entity definition", "change entity names, identities, fields, relationships, or invariants"},
		{"entity_public_api", "Entity public API", "add, change, or remove exported entity operations"},
		{"entity_private_api", "Entity private API", "add, change, or remove unexported entity operations or helpers"},
		{"value_object_existence", "Value object existence", "introduce or remove value types"},
		{"value_object_definition", "Value object definition", "change value type names, representations, fields, or invariants"},
		{"value_object_public_api", "Value object public API", "add, change, or remove exported value operations"},
		{"value_object_private_api", "Value object private API", "add, change, or remove unexported value operations or helpers"},
		{"config_existence", "Config existence", "introduce or remove domain config structs"},
		{"config_definition", "Config definition", "change domain config struct names, placement, fields, field types, or tags"},
		{"app_existence", "App existence", "introduce or remove Apps"},
		{"app_definition", "App definition", "change App type declarations, fields, dependencies, or use-case ownership"},
		{"app_public_api", "App public API", "add, change, or remove exported App constructors or methods"},
		{"app_private_api", "App private API", "add, change, or remove unexported App methods or helpers"},
		{"use_case_existence", "Use case existence", "introduce or remove application use cases"},
		{"use_case_definition", "Use case definition", "change use-case names, responsibilities, business inputs, or outcomes"},
		{"dto_existence", "DTO existence", "introduce or remove DTO types"},
		{"dto_definition", "DTO definition", "change DTO names, fields, tags, or request and response shapes"},
		{"dto_error_sentinel_existence", "DTO error sentinel existence", "introduce or remove DTO error sentinels"},
		{"dto_error_sentinel_definition", "DTO error sentinel definition", "change DTO error sentinel names, messages, or meanings"},
		{"mapping_existence", "Mapping existence", "introduce or remove mapping functions"},
		{"mapping_definition", "Mapping definition", "change mapping names, signatures, or conversions"},
		{"enum_existence", "Enum existence", "introduce or remove enum types"},
		{"enum_definition", "Enum definition", "change enum type names, membership, member names, or underlying values"},
		{"unchecked_package_existence", "Unchecked package existence", "exempt packages from architecture rules or remove exemptions"},
		{"unchecked_package_definition", "Unchecked package definition", "change the scope or placement of an unchecked package exemption"},
	}
}

func ValidatePermissions(values map[string]string) error {
	known := map[string]bool{}
	for _, permission := range Permissions() {
		key := permission.Key
		known[key] = true
		value := values[key]
		switch value {
		case "", "free", "confirm", "avoid":
		default:
			return fmt.Errorf("skill.permissions.%s must be free, confirm, or avoid, got %q", key, value)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		if !known[key] {
			return fmt.Errorf("unknown skill.permissions.%s", key)
		}
	}
	return nil
}
