package httpcliententity

import (
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// HTTPClientLayer owns the recognized clients of all remote APIs.
//
//goharness:domain:rootentity
type HTTPClientLayer struct {
	root      string
	clients   []slicetreeentity.Slice
	unchecked []plugin.Package
}

func NewHTTPClientLayer(root string, clients []slicetreeentity.Slice, unchecked []plugin.Package) HTTPClientLayer {
	return HTTPClientLayer{root: root, clients: clients, unchecked: unchecked}
}
func (e HTTPClientLayer) Root() string                     { return e.root }
func (e HTTPClientLayer) Clients() []slicetreeentity.Slice { return e.clients }
func (e HTTPClientLayer) Unchecked() []plugin.Package      { return e.unchecked }
