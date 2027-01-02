package httpserver

import "github.com/frederik-jatzkowski/go-harness/pkg/plugin"

func (httpServer) Permissions() []plugin.Permission {
	return []plugin.Permission{
		{Key: "handler_existence", Label: "Handler existence", Action: "introduce or remove HTTP handler packages"},
		{Key: "handler_definition", Label: "Handler definition", Action: "change Handler fields, dependencies, or constructors"},
		{Key: "route_existence", Label: "Route existence", Action: "introduce or remove routes"},
		{Key: "route_definition", Label: "Route definition", Action: "change route paths, HTTP methods, status codes, or behavior"},
		{Key: "dto_existence", Label: "HTTP server DTO existence", Action: "introduce or remove request and response types of the HTTP server"},
		{Key: "dto_definition", Label: "HTTP server DTO definition", Action: "change request and response types of the HTTP server"},
		{Key: "middleware_existence", Label: "Middleware existence", Action: "introduce or remove HTTP middleware"},
		{Key: "middleware_definition", Label: "Middleware definition", Action: "change middleware behavior or the routes it applies to"},
	}
}
