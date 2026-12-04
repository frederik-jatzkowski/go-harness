package enumsentity

import (
	"github.com/frederik-jatzkowski/go-harness/internal/domain/checks/enums/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/entity"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"
	"go/types"
)

type Rule struct{ config enumsvalue.Config }

func NewRule(config enumsvalue.Config) Rule { return Rule{config: config} }
func (r Rule) Check(enum modelentity.Enum) []modelvalue.Diagnostic {
	var findings []modelvalue.Diagnostic
	name := enum.Type().Obj().Name()
	if !enum.Placed() {
		findings = append(findings, modelvalue.Diagnostic{Position: enum.Position(), Rule: "enum-location", Message: "declare " + name + " and its members in a " + enum.ExpectedRole() + " package"})
	}
	if r.config.ReserveZeroValue {
		for _, member := range enum.Members() {
			if member.Zero && member.Name != "_" {
				findings = append(findings, modelvalue.Diagnostic{Position: member.Position, Rule: "enum-zero", Message: "reserve the zero value of " + name + " for an unset value"})
			}
		}
	}
	if r.config.RequireTextMarshaling && !hasTextCodec(enum.Type()) {
		findings = append(findings, modelvalue.Diagnostic{Position: enum.Position(), Rule: "enum-marshal", Message: "implement MarshalText() ([]byte, error) and UnmarshalText([]byte) error for " + name})
	}
	return findings
}
func hasTextCodec(typ *types.Named) bool {
	octets := types.NewSlice(types.Typ[types.Byte])
	failure := types.Universe.Lookup("error").Type()
	return matchesMethod(typ, "MarshalText", nil, []types.Type{octets, failure}) &&
		matchesMethod(types.NewPointer(typ), "UnmarshalText", []types.Type{octets}, []types.Type{failure})
}
func matchesMethod(typ types.Type, name string, params, results []types.Type) bool {
	method := types.NewMethodSet(typ).Lookup(nil, name)
	if method == nil {
		return false
	}
	signature := method.Type().(*types.Signature)
	return !signature.Variadic() && matchesTuple(signature.Params(), params) && matchesTuple(signature.Results(), results)
}
func matchesTuple(tuple *types.Tuple, expected []types.Type) bool {
	if tuple.Len() != len(expected) {
		return false
	}
	for i, typ := range expected {
		if !types.Identical(tuple.At(i).Type(), typ) {
			return false
		}
	}
	return true
}
