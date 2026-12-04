package modelentity

import "github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

type Repository struct{ declaration modelvalue.Declaration }

func NewRepository(declaration modelvalue.Declaration) Repository {
	return Repository{declaration: declaration}
}
func (e Repository) Declaration() modelvalue.Declaration { return e.declaration }
