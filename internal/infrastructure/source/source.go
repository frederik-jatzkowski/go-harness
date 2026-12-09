package source

import (
	"fmt"
	"github.com/frederik-jatzkowski/go-harness/internal/domain/model/value"

	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func Parse(root, tags string, withoutVCS bool) (modelvalue.Source, error) {
	context := build.Default
	context.BuildTags = strings.Fields(strings.ReplaceAll(tags, ",", " "))
	manifest, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return modelvalue.Source{}, err
	}
	module := modfile.ModulePath(manifest)
	if module == "" {
		return modelvalue.Source{}, fmt.Errorf("missing module path in go.mod")
	}
	result := modelvalue.Source{
		Module: module, Positions: token.NewFileSet(), TypePositions: token.NewFileSet(),
		Types: map[string]types.Type{}, Constants: map[string]*types.Const{},
		Readmes: map[string]bool{}, Functions: map[string]modelvalue.TypedFunction{},
	}
	err = fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name == "." {
				return nil
			}
			base := entry.Name()
			if strings.HasPrefix(base, ".") || base == "testdata" || base == "node_modules" || base == "vendor" {
				return fs.SkipDir
			}
			if _, err := os.Stat(filepath.Join(root, name, "go.mod")); err == nil {
				return fs.SkipDir
			} else if !os.IsNotExist(err) {
				return err
			}
			result.Directories = append(result.Directories, name)
			return nil
		}
		result.Paths = append(result.Paths, name)
		if entry.Name() == "README.md" && entry.Type().IsRegular() {
			result.Readmes[path.Dir(name)] = true
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("Go source is not a regular file: %s", name)
		}
		active, err := context.MatchFile(filepath.Join(root, path.Dir(name)), entry.Name())
		if err != nil {
			return err
		}
		if !active {
			return nil
		}
		file, err := parser.ParseFile(result.Positions, filepath.Join(root, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		result.Files = append(result.Files, modelvalue.File{Path: name, AST: file})
		return nil
	})
	if err != nil {
		return modelvalue.Source{}, err
	}
	options := &packages.Config{
		Dir: root, Mode: packages.LoadSyntax | packages.NeedModule, Fset: result.TypePositions,
		BuildFlags: []string{"-tags=" + strings.Join(context.BuildTags, ",")},
	}
	if withoutVCS {
		options.BuildFlags = append(options.BuildFlags, "-buildvcs=false")
		options.Env = append(os.Environ(), "GOVCS=*:off")
	}
	loaded, err := packages.Load(options, "./...")
	if err != nil {
		return modelvalue.Source{}, err
	}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return modelvalue.Source{}, fmt.Errorf("%s", pkg.Errors[0])
		}
		if pkg.Module == nil || pkg.Module.Path != result.Module {
			continue
		}
		for _, file := range pkg.Syntax {
			for _, declaration := range file.Decls {
				if fn, ok := declaration.(*ast.FuncDecl); ok {
					position := result.TypePositions.Position(fn.Name.Pos()).String()
					result.Functions[position] = modelvalue.TypedFunction{Syntax: fn, Info: pkg.TypesInfo}
				}
			}
		}
		for id, object := range pkg.TypesInfo.Defs {
			if object == nil {
				continue
			}
			switch definition := object.(type) {
			case *types.TypeName, *types.Func:
				result.Types[result.TypePositions.Position(id.Pos()).String()] = object.Type()
			case *types.Const:
				result.Constants[result.TypePositions.Position(id.Pos()).String()] = definition
			}
		}

	}
	return result, nil
}
