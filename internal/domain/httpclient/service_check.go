package httpclient

import (
	httpcliententity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/entity"
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Check applies the rules to recognized clients.
func (Service) Check(layer httpcliententity.HTTPClientLayer) []plugin.Finding {
	var findings []plugin.Finding
	shape := slicetreeentity.NewSliceRule(slicetreevalue.Shape{Prefix: "http-client", Type: "Client"})
	wiring := slicetreeentity.NewWiringRule("http-client", "NewClient")
	for _, client := range layer.Clients() {
		findings = append(findings, shape.Check(client)...)
		findings = append(findings, wiring.Check(client)...)
		findings = append(findings, httpcliententity.RequestRule{}.Check(client)...)
		for _, role := range client.Roles() {
			findings = append(findings, slicetreeentity.NewDataRule("http-client").Check(role)...)
		}
	}
	return findings
}
