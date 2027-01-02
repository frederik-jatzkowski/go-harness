package httpclient

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

func (httpClient) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "client_existence", Label: "HTTP client existence", Action: "introduce or remove HTTP client packages"},
		{Key: "client_definition", Label: "HTTP client definition", Action: "change Client fields, dependencies, or constructors"},
		{Key: "request_existence", Label: "HTTP request existence", Action: "introduce or remove requests to remote APIs"},
		{Key: "request_definition", Label: "HTTP request definition", Action: "change the path, headers, parameters, or error handling of requests"},
		{Key: "dto_existence", Label: "HTTP client DTO existence", Action: "introduce or remove request and response types of remote APIs"},
		{Key: "dto_definition", Label: "HTTP client DTO definition", Action: "change request and response types of remote APIs"},
	}
}
