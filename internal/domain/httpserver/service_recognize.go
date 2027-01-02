package httpserver

import (
	httpserverentity "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/entity"
	httpservervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/httpserver/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Recognize finds the handler packages.
func (Service) Recognize(pass *plugin.Pass, options httpservervalue.Options) (httpserverentity.HTTPServer, []plugin.Finding) {
	handlers, findings := slicetree.NewService().Recognize(pass, slicetreevalue.Layout{
		Root: options.Path, Rule: "http-server-layout", DepthOption: "max_route_depth", MaxDepth: options.MaxRouteDepth,
		Roles: []string{"dto", "middleware"},
	})
	return httpserverentity.NewHTTPServer(options.Path, options.BasePath, handlers, pass.UncheckedPackages()), findings
}
