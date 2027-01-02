package httpserver

import (
	httpserverentity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/entity"
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Check applies the rules to recognized handlers.
func (Service) Check(server httpserverentity.HTTPServer) []plugin.Finding {
	var findings []plugin.Finding
	shape := slicetreeentity.NewSliceRule(slicetreevalue.Shape{Prefix: "http-server", Type: "Handler", MainMethods: []string{"Register"}})
	wiring := slicetreeentity.NewWiringRule("http-server", "Register")
	routes := httpserverentity.NewRouteRule(server.BasePath())
	for _, handler := range server.Handlers() {
		findings = append(findings, shape.Check(handler)...)
		findings = append(findings, wiring.Check(handler)...)
		findings = append(findings, routes.Check(handler)...)
		for _, role := range handler.Roles() {
			if role.Name() == "middleware" {
				findings = append(findings, httpserverentity.MiddlewareRule{}.Check(role)...)
			} else {
				findings = append(findings, slicetreeentity.NewDataRule("http-server").Check(role)...)
			}
		}
	}
	return findings
}
