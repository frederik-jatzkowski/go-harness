package enums

import (
	"go/types"

	enumsvalue "github.com/frederik-jatzkowski/go-harness/internal/domain/enums/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// Service checks recognized enums.
type Service struct{}

func NewService() Service { return Service{} }

// Check applies the configured rules to one enum.
func (Service) Check(enum plugin.Enum, options enumsvalue.Options) []plugin.Finding {
	var findings []plugin.Finding
	name := enum.Type.Obj().Name()
	if options.ReserveZeroValue {
		for _, member := range enum.Members {
			if member.Zero && member.Name != "_" {
				findings = append(findings, plugin.Finding{Position: member.Position, Rule: "enum-zero", Message: "reserve the zero value of " + name + " for an unset value"})
			}
		}
	}
	if options.RequireTextMarshaling && !hasTextCodec(enum.Type) {
		findings = append(findings, plugin.Finding{Position: enum.Position, Rule: "enum-marshal", Message: "implement MarshalText() ([]byte, error) and UnmarshalText([]byte) error for " + name})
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
