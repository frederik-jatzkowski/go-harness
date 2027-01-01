package domainlayerentity

import (
	"go/ast"
	"go/types"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// DomainLayer owns the recognized domain concepts in one Go module.
//
//goharness:domain:rootentity
type DomainLayer struct {
	module, root string
	packages     []Package
	slices       []DomainSlice
	unchecked    []plugin.Package
	entities     map[string]Entity
}

// NewDomainLayer indexes the original entity types of the given slices.
func NewDomainLayer(module, root string, packages []Package, slices []DomainSlice, unchecked []plugin.Package) DomainLayer {
	layer := DomainLayer{module: module, root: root, packages: packages, slices: slices, unchecked: unchecked, entities: map[string]Entity{}}
	for _, entity := range layer.Entities() {
		declaration := entity.Declaration()
		if spec, ok := declaration.Node.(*ast.TypeSpec); ok && !spec.Assign.IsValid() {
			layer.entities[declaration.ImportPath+"."+declaration.Name] = entity
		}
	}
	return layer
}
func (e DomainLayer) Module() string              { return e.module }
func (e DomainLayer) Root() string                { return e.root }
func (e DomainLayer) Packages() []Package         { return e.packages }
func (e DomainLayer) Slices() []DomainSlice       { return e.slices }
func (e DomainLayer) Unchecked() []plugin.Package { return e.unchecked }

// IsDomainValue reports whether a type is declared in a value package.
func (e DomainLayer) IsDomainValue(typ types.Type) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	for _, pkg := range e.packages {
		if pkg.Role() == "value" && pkg.ImportPath() == named.Obj().Pkg().Path() {
			return true
		}
	}
	return false
}

// Entity returns the entity declared by a type name.
func (e DomainLayer) Entity(name *types.TypeName) (Entity, bool) {
	if name.Pkg() == nil {
		return Entity{}, false
	}
	entity, ok := e.entities[name.Pkg().Path()+"."+name.Name()]
	return entity, ok
}
