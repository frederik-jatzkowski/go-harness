package httpclient

import (
	httpcliententity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/entity"
	httpclientvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/httpclient/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize finds the client packages.
func (Service) Recognize(pass *plugin.Pass, options httpclientvalue.Options) (httpcliententity.HTTPClientLayer, []plugin.Finding) {
	clients, findings := slicetree.NewService().Recognize(pass, slicetreevalue.Layout{
		Root: options.Path, Rule: "http-client-layout", DepthOption: "max_resource_depth", MaxDepth: options.MaxResourceDepth,
		Container: true, Roles: []string{"dto"},
	})
	return httpcliententity.NewHTTPClientLayer(options.Path, clients, pass.UncheckedPackages()), findings
}
