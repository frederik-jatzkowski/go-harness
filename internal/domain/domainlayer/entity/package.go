package domainlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type Package struct {
	path, importPath, role string
	declarations           []plugin.Declaration
}

func NewPackage(path, importPath, role string, declarations []plugin.Declaration) Package {
	return Package{path, importPath, role, declarations}
}
func (p Package) Path() string                       { return p.path }
func (p Package) ImportPath() string                 { return p.importPath }
func (p Package) Role() string                       { return p.role }
func (p Package) Declarations() []plugin.Declaration { return p.declarations }
