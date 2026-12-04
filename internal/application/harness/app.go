package harness

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model"
)

type App struct {
	model  model.Service
	checks checks.Service
}

func NewApp(rules checksvalue.Rules) App { return App{model.NewService(), checks.NewService(rules)} }
