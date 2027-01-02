package cobralayerentity

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	slicetreeentity "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/entity"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// CommandRule checks how a package defines and runs its command.
type CommandRule struct{}

func (r CommandRule) Check(command slicetreeentity.Slice) []plugin.Finding {
	findings := r.definition(command)
	callbacks := []string{"PersistentPreRun", "PreRun", "Run", "PostRun", "PersistentPostRun"}
	command.Inspect(func(_ plugin.Declaration, info *types.Info, node ast.Node) {
		switch node := node.(type) {
		case *ast.Ident:
			field, ok := info.Uses[node].(*types.Var)
			if ok && field.IsField() && field.Pkg() != nil && field.Pkg().Path() == "github.com/spf13/cobra" && slices.Contains(callbacks, node.Name) {
				findings = append(findings, command.Finding(node, "cobra-run", "use "+node.Name+"E and return the error"))
			}
		case *ast.CallExpr:
			if name := slicetreeentity.Callee(info, node); exits(name) {
				findings = append(findings, command.Finding(node, "cobra-run", "return an error instead of calling "+name))
			}
		}
	})
	return findings
}

// Use returns the usage line of the command that the constructor creates.
func (r CommandRule) Use(command slicetreeentity.Slice) string {
	use := ""
	for _, literal := range r.literals(command) {
		use = literal.use
	}
	return use
}

func (r CommandRule) definition(command slicetreeentity.Slice) []plugin.Finding {
	literals := r.literals(command)
	if len(literals) != 1 {
		return []plugin.Finding{{Position: token.Position{Filename: command.Package().Dir}, Rule: "cobra-use", Message: "create exactly one cobra.Command, in NewCommand"}}
	}
	var findings []plugin.Finding
	literal := literals[0]
	if !literal.constructor {
		findings = append(findings, command.Finding(literal.node, "cobra-use", "create the cobra.Command in NewCommand"))
	}
	name, _, _ := strings.Cut(strings.TrimSpace(literal.use), " ")
	segments := command.Segments()
	switch {
	case name == "":
		findings = append(findings, command.Finding(literal.node, "cobra-use", "set Use to a constant that starts with the command name"))
	case len(segments) > 0 && !slicetreevalue.Name(name).Matches(slicetreevalue.Name(segments[len(segments)-1])):
		findings = append(findings, command.Finding(literal.node, "cobra-use", fmt.Sprintf("name the command %s after its directory, or move %s", strings.Trim(segments[len(segments)-1], "_"), name)))
	}
	return findings
}

func (CommandRule) literals(command slicetreeentity.Slice) []commandLiteral {
	var literals []commandLiteral
	command.Inspect(func(d plugin.Declaration, info *types.Info, node ast.Node) {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return
		}
		typ := types.Unalias(info.TypeOf(literal))
		if pointer, ok := typ.(*types.Pointer); ok {
			typ = types.Unalias(pointer.Elem())
		}
		if typ.String() != "github.com/spf13/cobra.Command" {
			return
		}
		found := commandLiteral{node: literal, constructor: d.Receiver == "" && d.Name == "NewCommand"}
		for _, element := range literal.Elts {
			field, ok := element.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if key, ok := field.Key.(*ast.Ident); ok && key.Name == "Use" {
				if value := info.Types[field.Value].Value; value != nil && value.Kind() == constant.String {
					found.use = constant.StringVal(value)
				}
			}
		}
		literals = append(literals, found)
	})
	return literals
}

func exits(name string) bool {
	switch name {
	case "os.Exit", "github.com/spf13/cobra.CheckErr":
		return true
	}
	return strings.HasPrefix(name, "log.Fatal") || strings.HasPrefix(name, "(*log.Logger).Fatal")
}
