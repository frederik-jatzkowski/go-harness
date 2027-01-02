package httpserverentity

import (
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// HTTPServer owns the recognized handlers of one server.
//
//goharness:domain:rootentity
type HTTPServer struct {
	root, basePath string
	handlers       []slicetreeentity.Slice
	unchecked      []plugin.Package
}

func NewHTTPServer(root, basePath string, handlers []slicetreeentity.Slice, unchecked []plugin.Package) HTTPServer {
	return HTTPServer{root: root, basePath: basePath, handlers: handlers, unchecked: unchecked}
}
func (e HTTPServer) Root() string                      { return e.root }
func (e HTTPServer) BasePath() string                  { return e.basePath }
func (e HTTPServer) Handlers() []slicetreeentity.Slice { return e.handlers }
func (e HTTPServer) Unchecked() []plugin.Package       { return e.unchecked }
