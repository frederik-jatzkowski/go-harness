package domain

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

func (domain) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "domain_slice_existence", Label: "Domain slice existence", Action: "introduce or remove domain slices"},
		{Key: "domain_slice_definition", Label: "Domain slice definition", Action: "rename or move domain slices, or change their scope, nesting, or ownership"},
		{Key: "service_existence", Label: "Service existence", Action: "introduce or remove Services"},
		{Key: "service_definition", Label: "Service definition", Action: "change Service type declarations, fields, or dependencies"},
		{Key: "service_public_api", Label: "Service public API", Action: "add, change, or remove exported Service constructors or methods"},
		{Key: "service_private_api", Label: "Service private API", Action: "add, change, or remove unexported Service methods or helpers"},
		{Key: "repository_existence", Label: "Repository existence", Action: "introduce or remove repository contracts"},
		{Key: "repository_definition", Label: "Repository definition", Action: "rename repository interfaces or change their responsibility"},
		{Key: "repository_public_api", Label: "Repository public API", Action: "add, change, or remove repository operations, including operations inherited through embedding"},
		{Key: "aggregate_root_existence", Label: "Aggregate root existence", Action: "designate an entity as an aggregate root or remove that designation"},
		{Key: "aggregate_root_definition", Label: "Aggregate root definition", Action: "change which entities an aggregate root owns or which invariants it protects"},
		{Key: "entity_existence", Label: "Entity existence", Action: "introduce or remove entity types"},
		{Key: "entity_definition", Label: "Entity definition", Action: "change entity names, identities, fields, relationships, or invariants"},
		{Key: "entity_public_api", Label: "Entity public API", Action: "add, change, or remove exported entity operations"},
		{Key: "entity_private_api", Label: "Entity private API", Action: "add, change, or remove unexported entity operations or helpers"},
		{Key: "value_object_existence", Label: "Value object existence", Action: "introduce or remove value types"},
		{Key: "value_object_definition", Label: "Value object definition", Action: "change value type names, representations, fields, or invariants"},
		{Key: "value_object_public_api", Label: "Value object public API", Action: "add, change, or remove exported value operations"},
		{Key: "value_object_private_api", Label: "Value object private API", Action: "add, change, or remove unexported value operations or helpers"},
		{Key: "config_existence", Label: "Config existence", Action: "introduce or remove domain config structs", Default: "confirm"},
		{Key: "config_definition", Label: "Config definition", Action: "change domain config struct names, placement, fields, field types, or tags", Default: "confirm"},
	}
}
