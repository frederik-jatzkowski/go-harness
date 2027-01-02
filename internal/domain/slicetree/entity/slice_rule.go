package slicetreeentity

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-harness/internal/domain/program"
	slicetreevalue "github.com/frederik-jatzkowski/go-harness/internal/domain/slicetree/value"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
)

// SliceRule checks the files and declarations of a slice package.
type SliceRule struct {
	shape slicetreevalue.Shape
	main  string
}

func NewSliceRule(shape slicetreevalue.Shape) SliceRule {
	return SliceRule{shape: shape, main: strings.ToLower(shape.Type)}
}

func (r SliceRule) Check(slice Slice) []plugin.Finding {
	findings := r.filenames(slice)
	typesFound, constructors := 0, 0
	for _, d := range slice.Declarations() {
		inMain := path.Base(d.File) == r.main+".go"
		message := ""
		switch node := d.Node.(type) {
		case *ast.TypeSpec:
			_, contract := node.Type.(*ast.InterfaceType)
			switch {
			case program.NewService().NamedStruct(node, r.shape.Type):
				typesFound++
			case !contract || node.Assign.IsValid():
				message = fmt.Sprintf("declare only the %s struct and interfaces for its dependencies", r.shape.Type)
			}
			if message == "" && !inMain {
				message = "move the type to " + r.main + ".go"
			}
		case *ast.FuncDecl:
			switch {
			case d.Receiver == r.shape.Type:
				if inMain && node.Name.IsExported() && !r.shape.AnyMainMethod && !slices.Contains(r.shape.MainMethods, d.Name) {
					message = fmt.Sprintf("move the exported method to %s_<operation>.go", r.main)
				}
			case node.Recv == nil && d.Name == "New"+r.shape.Type:
				constructors++
				if !r.constructor(d, node) {
					message = "return " + r.result() + " from the constructor"
				} else if !inMain {
					message = "move the constructor to " + r.main + ".go"
				}
			default:
				message = fmt.Sprintf("make the function a method of %s", r.shape.Type)
			}
		case *ast.ValueSpec:
			if !r.shape.Embeds || !embedded(d) {
				message = "move the declaration into a function or a supporting package"
			}
		}
		if message != "" {
			findings = append(findings, d.Finding(r.shape.Prefix+"-declaration", message))
		}
	}
	if typesFound != 1 && !(r.shape.OptionalType && typesFound == 0) || constructors != 1 {
		message := fmt.Sprintf("define one %s struct and one New%s constructor", r.shape.Type, r.shape.Type)
		if r.shape.OptionalType {
			message = fmt.Sprintf("define one New%s constructor", r.shape.Type)
		}
		findings = append(findings, plugin.Finding{Position: token.Position{Filename: slice.Package().Dir}, Rule: r.shape.Prefix + "-declaration", Message: message})
	}
	return append(findings, r.operations(slice)...)
}

func (r SliceRule) filenames(slice Slice) []plugin.Finding {
	var findings []plugin.Finding
	filename := regexp.MustCompile("^" + r.main + "(_[a-z0-9]+)*\\.go$")
	for _, file := range slice.Package().Files {
		if (file.Production() || file.Test()) && !filename.MatchString(path.Base(file.Path)) {
			placeholder := "operation"
			if r.shape.Steps {
				placeholder = "step"
			}
			findings = append(findings, plugin.Finding{Position: token.Position{Filename: file.Path}, Rule: r.shape.Prefix + "-filename", Message: fmt.Sprintf("use %s.go or %s_<%s>.go", r.main, r.main, placeholder)})
		}
	}
	return findings
}

func (r SliceRule) operations(slice Slice) []plugin.Finding {
	var findings []plugin.Finding
	rule := r.shape.Prefix + "-operation"
	for _, operation := range slice.Operations(r.main) {
		_, named := operation.Method(r.shape.Type)
		exported := 0
		for _, d := range operation.Declarations() {
			if d.Receiver != r.shape.Type || !ast.IsExported(d.Name) {
				continue
			}
			exported++
			switch {
			case r.shape.Steps:
				findings = append(findings, d.Finding(rule, "make the method unexported"))
			case !slicetreevalue.Name(d.Name).Matches(slicetreevalue.Name(operation.Name())):
				findings = append(findings, d.Finding(rule, "give the method its own file, or name it after "+path.Base(operation.File().Path)))
			}
		}
		if r.shape.Steps && !named || !r.shape.Steps && exported == 0 {
			kind := "exported"
			if r.shape.Steps {
				kind = "unexported"
			}
			findings = append(findings, plugin.Finding{Position: token.Position{Filename: operation.File().Path}, Rule: rule, Message: fmt.Sprintf("declare an %s %s method named after the file", kind, r.shape.Type)})
		}
	}
	return findings
}

func (r SliceRule) constructor(d plugin.Declaration, node *ast.FuncDecl) bool {
	if r.shape.Result == "" {
		return program.NewService().Constructor(node, r.shape.Type, true)
	}
	signature, ok := d.Type.(*types.Signature)
	return ok && signature.TypeParams() == nil && signature.Results().Len() == 1 && types.Unalias(signature.Results().At(0).Type()).String() == r.shape.Result
}

func (r SliceRule) result() string {
	if r.shape.Result == "" {
		return fmt.Sprintf("%s or (%s, error)", r.shape.Type, r.shape.Type)
	}
	return "only *" + path.Base(r.shape.Result)
}

func embedded(d plugin.Declaration) bool {
	doc := d.Doc()
	return d.Group.Tok == token.VAR && doc != nil && slices.ContainsFunc(doc.List, func(comment *ast.Comment) bool {
		return strings.HasPrefix(comment.Text, "//go:embed ")
	})
}
