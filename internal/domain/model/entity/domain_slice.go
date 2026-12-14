package modelentity

import modelvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type DomainSlice struct {
	path         string
	service      *Service
	entities     []Entity
	values       []Value
	configs      []modelvalue.Declaration
	repositories []Repository
	children     []DomainSlice
	hasReadme    bool
}

func NewDomainSlice(path string, service *Service, entities []Entity, values []Value, configs []modelvalue.Declaration, repositories []Repository, children []DomainSlice, hasReadme bool) DomainSlice {
	return DomainSlice{path: path, service: service, entities: entities, values: values, configs: configs, repositories: repositories, children: children, hasReadme: hasReadme}
}
func (e DomainSlice) HasReadme() bool            { return e.hasReadme }
func (e DomainSlice) Path() string               { return e.path }
func (e DomainSlice) Service() *Service          { return e.service }
func (e DomainSlice) Entities() []Entity         { return e.entities }
func (e DomainSlice) Values() []Value            { return e.values }
func (e DomainSlice) Repositories() []Repository { return e.repositories }
func (e DomainSlice) Children() []DomainSlice    { return e.children }

func (e DomainSlice) Configs() []modelvalue.Declaration { return e.configs }
