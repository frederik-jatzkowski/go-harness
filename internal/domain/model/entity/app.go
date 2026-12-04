package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type App struct {
	path         string
	declarations []modelvalue.Declaration
	files        []modelvalue.File
	dtos         []DTO
	mappings     []Mapping
}

func NewApp(path string, declarations []modelvalue.Declaration, files []modelvalue.File, dtos []DTO, mappings []Mapping) App {
	return App{path: path, declarations: declarations, files: files, dtos: dtos, mappings: mappings}
}
func (e App) Path() string                           { return e.path }
func (e App) Declarations() []modelvalue.Declaration { return e.declarations }
func (e App) Files() []modelvalue.File               { return e.files }
func (e App) DTOs() []DTO                            { return e.dtos }
func (e App) Mappings() []Mapping                    { return e.mappings }
