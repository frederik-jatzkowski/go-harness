package sqllayerentity

import (
	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// SQLLayer owns the recognized databases and tables of one module.
//
//goharness:domain:rootentity
type SQLLayer struct {
	root      string
	databases []slicetreeentity.Slice
	tables    []slicetreeentity.Slice
	files     []string
	unchecked []plugin.Package
}

// NewSQLLayer separates databases, which have a single path segment, from tables.
// files lists the SQL files in checked directories, relative to the module root.
func NewSQLLayer(root string, slices []slicetreeentity.Slice, files []string, unchecked []plugin.Package) SQLLayer {
	layer := SQLLayer{root: root, files: files, unchecked: unchecked}
	for _, slice := range slices {
		if len(slice.Segments()) == 1 {
			layer.databases = append(layer.databases, slice)
		} else {
			layer.tables = append(layer.tables, slice)
		}
	}
	return layer
}
func (e SQLLayer) Root() string                       { return e.root }
func (e SQLLayer) Databases() []slicetreeentity.Slice { return e.databases }
func (e SQLLayer) Tables() []slicetreeentity.Slice    { return e.tables }
func (e SQLLayer) Files() []string                    { return e.files }
func (e SQLLayer) Unchecked() []plugin.Package        { return e.unchecked }
