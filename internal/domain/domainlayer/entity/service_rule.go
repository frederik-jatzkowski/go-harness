package domainlayerentity

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"strings"

	domainlayervalue "github.com/frederik-jatzkowski/go-harness/internal/domain/domainlayer/value"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

type ServiceRule struct {
	config domainlayervalue.ServiceOptions
}

func NewServiceRule(config domainlayervalue.ServiceOptions) ServiceRule {
	return ServiceRule{config: config}
}
func (r ServiceRule) Check(service Service, layer DomainLayer) []plugin.Finding {
	var diagnostics []plugin.Finding
	filename := regexp.MustCompile("^service(_[a-z]*)*\\.go$")
	for _, file := range service.Files() {
		if !filename.MatchString(path.Base(file.Path)) {
			diagnostics = append(diagnostics, plugin.Finding{Position: token.Position{Filename: file.Path}, Rule: "service-filename", Message: "use service.go or service_<operation>.go"})
		}
	}
	typesFound, constructors := 0, 0
	for _, d := range service.Declarations() {
		valid := false
		switch node := d.Node.(type) {
		case *ast.TypeSpec:
			valid = program.NewService().NamedStruct(node, "Service")
			if valid {
				typesFound++
			}
		case *ast.FuncDecl:
			switch {
			case node.Recv != nil:
				valid = d.Receiver == "Service"
			case d.Name == "NewService":
				valid = program.NewService().Constructor(node, "Service", r.config.AllowConstructorError)
				if valid {
					constructors++
				}
			default:
				valid = r.config.AllowPrivateHelpers && !node.Name.IsExported()
			}
			if valid && !r.config.AllowNonRootEntityArgs && node.Name.IsExported() {
				diagnostics = append(diagnostics, checkParameters(d, layer)...)
			}
		}
		if !valid {
			diagnostics = append(diagnostics, d.Finding("service", "declaration is outside the configured Service allowlist"))
		}
	}
	if typesFound > 1 || constructors > 1 || typesFound == 0 && constructors > 0 {
		diagnostics = append(diagnostics, plugin.Finding{Position: token.Position{Filename: service.Path()}, Rule: "service", Message: "use a single Service type and at most one NewService constructor"})
	}
	return diagnostics
}
func checkParameters(d plugin.Declaration, layer DomainLayer) []plugin.Finding {
	sig, ok := d.Type.(*types.Signature)
	if !ok {
		return nil
	}
	var diagnostics []plugin.Finding
	for i := range sig.Params().Len() {
		param := sig.Params().At(i)
		named := findNonRoots(param.Type(), layer, map[types.Type]bool{})
		if len(named) > 0 {
			diagnostics = append(diagnostics, d.Finding("service-aggregate-root", fmt.Sprintf("%s parameter %d uses %s; pass an aggregate root, an ID, or a domain value", d.Name, i+1, strings.Join(named, ", "))))
		}
	}
	return diagnostics
}
func findNonRoots(typ types.Type, layer DomainLayer, visited map[types.Type]bool) []string {
	typ = types.Unalias(typ)
	if visited[typ] {
		return nil
	}
	visited[typ] = true
	var children []types.Type
	switch current := typ.(type) {
	case *types.Named:
		if types.IsInterface(current) {
			return nil
		}
		if entity, ok := layer.Entity(current.Obj()); ok {
			if entity.Root() {
				return nil
			}
			return []string{types.TypeString(current, (*types.Package).Name)}
		}
		children = append(children, current.Underlying())
		for argument := range current.TypeArgs().Types() {
			children = append(children, argument)
		}
	case *types.Pointer:
		children = append(children, current.Elem())
	case *types.Array:
		children = append(children, current.Elem())
	case *types.Slice:
		children = append(children, current.Elem())
	case *types.Map:
		children = append(children, current.Key(), current.Elem())
	case *types.Chan:
		children = append(children, current.Elem())
	case *types.Signature:
		for parameter := range current.Params().Variables() {
			children = append(children, parameter.Type())
		}
		for result := range current.Results().Variables() {
			children = append(children, result.Type())
		}
	}
	var found []string
	for _, child := range children {
		found = append(found, findNonRoots(child, layer, visited)...)
	}
	return found
}
