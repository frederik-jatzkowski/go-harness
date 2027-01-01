package domainlayerentity

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type Repository struct{ declaration plugin.Declaration }

func NewRepository(declaration plugin.Declaration) Repository {
	return Repository{declaration: declaration}
}
func (e Repository) Declaration() plugin.Declaration { return e.declaration }
