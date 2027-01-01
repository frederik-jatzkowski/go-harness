package application

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

func (application) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "app_existence", Label: "App existence", Action: "introduce or remove Apps"},
		{Key: "app_definition", Label: "App definition", Action: "change App type declarations, fields, dependencies, or use-case ownership"},
		{Key: "app_public_api", Label: "App public API", Action: "add, change, or remove exported App constructors or methods"},
		{Key: "app_private_api", Label: "App private API", Action: "add, change, or remove unexported App methods or helpers"},
		{Key: "use_case_existence", Label: "Use case existence", Action: "introduce or remove application use cases"},
		{Key: "use_case_definition", Label: "Use case definition", Action: "change use-case names, responsibilities, business inputs, or outcomes"},
		{Key: "dto_existence", Label: "DTO existence", Action: "introduce or remove DTO types"},
		{Key: "dto_definition", Label: "DTO definition", Action: "change DTO names, fields, tags, or request and response shapes"},
		{Key: "dto_error_sentinel_existence", Label: "DTO error sentinel existence", Action: "introduce or remove DTO error sentinels"},
		{Key: "dto_error_sentinel_definition", Label: "DTO error sentinel definition", Action: "change DTO error sentinel names, messages, or meanings"},
		{Key: "mapping_existence", Label: "Mapping existence", Action: "introduce or remove mapping functions"},
		{Key: "mapping_definition", Label: "Mapping definition", Action: "change mapping names, signatures, or conversions"},
	}
}
