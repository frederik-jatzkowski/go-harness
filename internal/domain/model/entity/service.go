package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type Service struct {
	path         string
	declarations []modelvalue.Declaration
	files        []modelvalue.File
}

func NewService(path string, declarations []modelvalue.Declaration, files []modelvalue.File) Service {
	return Service{path: path, declarations: declarations, files: files}
}
func (e Service) Path() string                           { return e.path }
func (e Service) Declarations() []modelvalue.Declaration { return e.declarations }
func (e Service) Files() []modelvalue.File               { return e.files }
