package domainlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type Service struct {
	path         string
	declarations []plugin.Declaration
	files        []plugin.File
}

func NewService(path string, declarations []plugin.Declaration, files []plugin.File) Service {
	return Service{path: path, declarations: declarations, files: files}
}
func (e Service) Path() string                       { return e.path }
func (e Service) Declarations() []plugin.Declaration { return e.declarations }
func (e Service) Files() []plugin.File               { return e.files }
