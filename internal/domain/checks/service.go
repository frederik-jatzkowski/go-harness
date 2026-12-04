package checks

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/any/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/enums/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/app/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/dto/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/application/mapping/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/entityrule/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/repositoryrule/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/service/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/signature/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/slicereadme/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/typecount/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/layers/domain/valuerule/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
)

type Service struct{ rules checksvalue.Rules }

func NewService(rules checksvalue.Rules) Service { return Service{rules: rules} }
func (s Service) Check(architecture modelentity.Architecture) []modelvalue.Diagnostic {
	var diagnostics []modelvalue.Diagnostic
	enumRule := enumsentity.NewRule(s.rules.Enums)
	for _, enum := range architecture.Enums() {
		diagnostics = append(diagnostics, enumRule.Check(enum)...)
	}
	unchecked := architecture.Unchecked()
	if domain := architecture.Domain(); domain != nil {
		unchecked = append(unchecked, domain.Unchecked()...)
		diagnostics = append(diagnostics, slicereadmeentity.NewRule(s.rules.SliceReadme).Check(*domain)...)
		rule := signatureentity.NewRule(s.rules.Signature)
		typeCount := typecountentity.NewRule(s.rules.TypeCount)
		valueRule := valueruleentity.NewRule(s.rules.Value)
		for _, pkg := range domain.Packages() {
			diagnostics = append(diagnostics, rule.Check(pkg)...)
			diagnostics = append(diagnostics, typeCount.Check(pkg)...)
			if pkg.Role() == "value" {
				for _, declaration := range pkg.Declarations() {
					diagnostics = append(diagnostics, valueRule.CheckValidation(declaration, architecture)...)
				}
			}
		}
		for _, item := range domain.Services() {
			diagnostics = append(diagnostics, serviceentity.NewRule(s.rules.Service).Check(item, architecture)...)
		}
		for _, item := range domain.Entities() {
			diagnostics = append(diagnostics, entityruleentity.NewRule(s.rules.Entity).Check(item, architecture.Module())...)
		}
		for _, item := range domain.Values() {
			diagnostics = append(diagnostics, valueRule.Check(item, architecture.Module())...)
		}
		for _, item := range domain.Repositories() {
			diagnostics = append(diagnostics, repositoryruleentity.Rule{}.Check(item)...)
		}
	}
	if application := architecture.Application(); application != nil {
		unchecked = append(unchecked, application.Unchecked()...)
		for _, item := range application.Apps() {
			diagnostics = append(diagnostics, appentity.NewRule(s.rules.App).Check(item, architecture)...)
			for _, dto := range item.DTOs() {
				diagnostics = append(diagnostics, dtoentity.NewRule(s.rules.DTO).Check(dto)...)
			}
			for _, mapping := range item.Mappings() {
				diagnostics = append(diagnostics, mappingentity.Rule{}.Check(mapping)...)
			}
		}
	}
	for _, area := range unchecked {
		diagnostics = append(diagnostics, anyentity.Rule{}.Check(area)...)
	}
	return diagnostics
}
