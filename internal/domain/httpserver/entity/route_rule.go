package httpserverentity

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"

	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// RouteRule checks that the registered routes match the directories and files.
type RouteRule struct{ basePath string }

func NewRouteRule(basePath string) RouteRule { return RouteRule{basePath: basePath} }

func (r RouteRule) Check(handler slicetreeentity.Slice) []plugin.Finding {
	findings := r.signatures(handler)
	registered := map[string]int{}
	for _, registration := range r.Registrations(handler) {
		registered[registration.Operation()]++
		if message := r.mismatch(handler, registration); message != "" {
			findings = append(findings, handler.Finding(registration.Call(), "http-server-route", message))
		}
	}
	for _, operation := range handler.Operations("handler") {
		if method, ok := operation.Method("Handler"); ok && httpMethod(operation.Name()) && registered[method.Name] != 1 {
			findings = append(findings, method.Finding("http-server-route", fmt.Sprintf("register %s exactly once in Register", method.Name)))
		}
	}
	handler.Inspect(func(d plugin.Declaration, info *types.Info, node ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return
		}
		switch name := slicetreeentity.Callee(info, call); {
		case name == "net/http.Handle" || name == "net/http.HandleFunc":
			findings = append(findings, handler.Finding(call, "http-server-route", "register the route on the mux passed to Register"))
		case registers(name) && !(d.Receiver == "Handler" && d.Name == "Register"):
			findings = append(findings, handler.Finding(call, "http-server-route", "move the route to Register"))
		}
	})
	return findings
}

// Registrations returns the routes that Register adds.
func (r RouteRule) Registrations(handler slicetreeentity.Slice) []Registration {
	var registrations []Registration
	handler.Inspect(func(d plugin.Declaration, info *types.Info, node ast.Node) {
		call, ok := node.(*ast.CallExpr)
		if !ok || d.Receiver != "Handler" || d.Name != "Register" || len(call.Args) != 2 || !registers(slicetreeentity.Callee(info, call)) {
			return
		}
		pattern := ""
		if value := info.Types[call.Args[0]].Value; value != nil && value.Kind() == constant.String {
			pattern = constant.StringVal(value)
		}
		operations := map[string]bool{}
		for node := range ast.Preorder(call.Args[1]) {
			if id, ok := node.(*ast.Ident); ok && id.IsExported() {
				if method, ok := info.Uses[id].(*types.Func); ok && method.Pkg() != nil && method.Pkg().Path() == handler.Package().ImportPath && receiver(method) == "Handler" {
					operations[id.Name] = true
				}
			}
		}
		operation := ""
		if len(operations) == 1 {
			for name := range operations {
				operation = name
			}
		}
		registrations = append(registrations, NewRegistration(call, pattern, operation))
	})
	return registrations
}

// Expected returns the path that the handler's directory stands for.
func (r RouteRule) Expected(handler slicetreeentity.Slice) string {
	route := r.basePath
	for _, segment := range handler.Segments() {
		segment = strings.Trim(segment, "_")
		if name, ok := strings.CutPrefix(segment, "by"); ok && name != "" {
			segment = "{" + strings.Trim(name, "_") + "}"
		}
		route = path.Join(route, segment)
	}
	if route == "/" {
		return "/{$}"
	}
	return route
}

func (r RouteRule) signatures(handler slicetreeentity.Slice) []plugin.Finding {
	var findings []plugin.Finding
	for _, operation := range handler.Operations("handler") {
		if !httpMethod(operation.Name()) {
			findings = append(findings, plugin.Finding{Position: token.Position{Filename: operation.File().Path}, Rule: "http-server-filename", Message: "name the file after an HTTP method, such as handler_get.go"})
			continue
		}
		if method, ok := operation.Method("Handler"); ok && !hasSignature(method.Type, "net/http.ResponseWriter", "*net/http.Request") {
			findings = append(findings, method.Finding("http-server-operation", "use the signature "+method.Name+"(http.ResponseWriter, *http.Request)"))
		}
	}
	found := false
	for _, d := range handler.Declarations() {
		if d.Receiver != "Handler" || d.Name != "Register" {
			continue
		}
		found = true
		if !hasSignature(d.Type, "*net/http.ServeMux") {
			findings = append(findings, d.Finding("http-server-route", "use the signature Register(*http.ServeMux)"))
		}
	}
	if !found {
		findings = append(findings, plugin.Finding{Position: token.Position{Filename: handler.Package().Dir}, Rule: "http-server-route", Message: "add a Register(*http.ServeMux) method to Handler"})
	}
	return findings
}

func (r RouteRule) mismatch(handler slicetreeentity.Slice, registration Registration) string {
	expected := r.Expected(handler)
	method, route, ok := strings.Cut(registration.Pattern(), " ")
	route = strings.TrimLeft(route, " \t")
	switch {
	case registration.Pattern() == "":
		return "use a constant pattern"
	case registration.Operation() == "":
		return "register exactly one Handler method with the pattern"
	case !ok || !strings.EqualFold(method, registration.Operation()) || method != strings.ToUpper(method):
		return fmt.Sprintf("start the pattern with %q, the method that %s handles", strings.ToUpper(registration.Operation())+" ", registration.Operation())
	case !r.matches(handler.Segments(), route):
		return fmt.Sprintf("use the path %s, which matches the directory, or move the handler", expected)
	}
	return ""
}

func (r RouteRule) matches(segments []string, route string) bool {
	local, ok := strings.CutPrefix(route, strings.TrimSuffix(r.basePath, "/")+"/")
	if route == r.basePath && route != "/" {
		return len(segments) == 0
	}
	if !ok {
		return false
	}
	parts := strings.Split(local, "/")
	if parts[len(parts)-1] == "{$}" {
		parts = parts[:len(parts)-1]
	}
	return slices.EqualFunc(parts, segments, func(part, segment string) bool {
		if name, ok := strings.CutPrefix(part, "{"); ok {
			part = "by" + strings.TrimSuffix(strings.TrimSuffix(name, "}"), "...")
		}
		return part != "" && slicetreevalue.Name(part).Matches(slicetreevalue.Name(segment))
	})
}

func httpMethod(name string) bool {
	return slices.Contains([]string{"get", "head", "post", "put", "patch", "delete", "connect", "options", "trace"}, name)
}

func registers(name string) bool {
	return name == "(*net/http.ServeMux).Handle" || name == "(*net/http.ServeMux).HandleFunc"
}

func receiver(method *types.Func) string {
	variable := method.Signature().Recv()
	if variable == nil {
		return ""
	}
	typ := variable.Type()
	if pointer, ok := typ.(*types.Pointer); ok {
		typ = pointer.Elem()
	}
	if named, ok := typ.(*types.Named); ok {
		return named.Obj().Name()
	}
	return ""
}

func hasSignature(typ types.Type, parameters ...string) bool {
	signature, ok := typ.(*types.Signature)
	if !ok || signature.Results().Len() != 0 || signature.Params().Len() != len(parameters) || signature.Variadic() {
		return false
	}
	for i, parameter := range parameters {
		if types.Unalias(signature.Params().At(i).Type()).String() != parameter {
			return false
		}
	}
	return true
}
