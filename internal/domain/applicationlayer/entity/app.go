package applicationlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type App struct {
	path         string
	declarations []plugin.Declaration
	files        []plugin.File
	dtos         []DTO
	mappings     []Mapping
}

func NewApp(path string, declarations []plugin.Declaration, files []plugin.File, dtos []DTO, mappings []Mapping) App {
	return App{path: path, declarations: declarations, files: files, dtos: dtos, mappings: mappings}
}
func (e App) Path() string                       { return e.path }
func (e App) Declarations() []plugin.Declaration { return e.declarations }
func (e App) Files() []plugin.File               { return e.files }
func (e App) DTOs() []DTO                        { return e.dtos }
func (e App) Mappings() []Mapping                { return e.mappings }
