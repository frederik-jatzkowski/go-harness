package modelentity

import "go/types"

// Architecture owns the recognized concepts in one Go module.
//
//goharness:domain:rootentity
type Architecture struct {
	module      string
	domain      *DomainLayer
	application *ApplicationLayer
	unchecked   []Unchecked
	entities    map[string]Entity
	enums       []Enum
}

func NewArchitecture(module string, domain *DomainLayer, application *ApplicationLayer, unchecked []Unchecked, entities map[string]Entity, enums []Enum) Architecture {
	return Architecture{module: module, domain: domain, application: application, unchecked: unchecked, entities: entities, enums: enums}
}
func (a Architecture) Enums() []Enum                  { return a.enums }
func (a Architecture) Module() string                 { return a.module }
func (a Architecture) Domain() *DomainLayer           { return a.domain }
func (a Architecture) Application() *ApplicationLayer { return a.application }
func (a Architecture) Unchecked() []Unchecked         { return a.unchecked }
func (a Architecture) IsDomainValue(typ types.Type) bool {
	named, ok := types.Unalias(typ).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || a.domain == nil {
		return false
	}
	for _, pkg := range a.domain.Packages() {
		if pkg.Role() == "value" && pkg.ImportPath() == named.Obj().Pkg().Path() {
			return true
		}
	}
	return false
}
func (a Architecture) Entity(name *types.TypeName) (Entity, bool) {
	if name.Pkg() == nil {
		return Entity{}, false
	}
	entity, ok := a.entities[name.Pkg().Path()+"."+name.Name()]
	return entity, ok
}
