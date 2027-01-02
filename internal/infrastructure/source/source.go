// Package source parses and type-checks a module.
package source

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/frederik-jatzkowski/go-harness/pkg/plugin"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
)

// Parse loads the active files of the module at root. withoutVCS keeps the Go
// command from running version control tools.
func Parse(root, tags string, withoutVCS bool) (*plugin.Program, error) {
	context := build.Default
	context.BuildTags = strings.Fields(strings.ReplaceAll(tags, ",", " "))
	manifest, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	parsed, err := modfile.ParseLax("go.mod", manifest, nil)
	if err != nil {
		return nil, err
	}
	if parsed.Module == nil {
		return nil, fmt.Errorf("missing module path in go.mod")
	}
	module := parsed.Module.Mod.Path
	program := &plugin.Program{
		Module: module, Positions: token.NewFileSet(), Readmes: map[string]bool{},
		Definitions: map[*ast.Ident]types.Object{}, Functions: map[*ast.FuncDecl]plugin.Function{},
	}
	files := &fileCache{positions: program.Positions, parsed: map[string]*ast.File{}, parse: parser.ParseFile}
	if err := walk(root, context, parsed.Ignore, program, files); err != nil {
		return nil, err
	}
	options := &packages.Config{
		Dir: root, Mode: packages.LoadSyntax | packages.NeedModule, Fset: program.Positions, ParseFile: files.load,
		BuildFlags: []string{"-tags=" + strings.Join(context.BuildTags, ",")},
	}
	if withoutVCS {
		options.BuildFlags = append(options.BuildFlags, "-buildvcs=false")
		options.Env = append(os.Environ(), "GOVCS=*:off")
	}
	loaded, err := packages.Load(options, "./...")
	if err != nil {
		return nil, err
	}
	// Files that import "C" are type-checked in a translated form. Their
	// declarations map back to the original source by position.
	translated := map[string]types.Object{}
	functions := map[string]plugin.Function{}
	for _, pkg := range loaded {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("%s", pkg.Errors[0])
		}
		if pkg.Module == nil || pkg.Module.Path != module {
			continue
		}
		original := map[*token.File]bool{}
		for _, file := range pkg.Syntax {
			original[program.Positions.File(file.FileStart)] = files.walked[file]
			for _, declaration := range file.Decls {
				if function, ok := declaration.(*ast.FuncDecl); ok {
					typed := plugin.Function{Syntax: function, Info: pkg.TypesInfo}
					if files.walked[file] {
						program.Functions[function] = typed
					} else {
						functions[program.Positions.Position(function.Name.Pos()).String()] = typed
					}
				}
			}
		}
		for id, object := range pkg.TypesInfo.Defs {
			switch {
			case object == nil:
			case original[program.Positions.File(id.Pos())]:
				program.Definitions[id] = object
			default:
				translated[program.Positions.Position(id.Pos()).String()] = object
			}
		}
	}
	if len(translated) > 0 {
		restore(program, translated, functions)
	}
	return program, nil
}

// ignored applies the ignore directives in go.mod like the Go command. A path that
// starts with ./ is relative to the module root. Others match at any depth.
func ignored(dir string, directives []*modfile.Ignore) bool {
	dir = "/" + dir + "/"
	for _, directive := range directives {
		name, rooted := strings.CutPrefix(directive.Path, "./")
		name = "/" + strings.Trim(name, "/") + "/"
		if strings.HasPrefix(dir, name) || !rooted && strings.Contains(dir, name) {
			return true
		}
	}
	return false
}

func walk(root string, context build.Context, ignore []*modfile.Ignore, program *plugin.Program, files *fileCache) error {
	files.walked = map[*ast.File]bool{}
	packageIndex := map[string]int{}
	return fs.WalkDir(os.DirFS(root), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name == "." {
				return nil
			}
			base := entry.Name()
			// The Go command skips these directories, too.
			if strings.HasPrefix(base, ".") || base == "testdata" || base == "vendor" || ignored(name, ignore) {
				return fs.SkipDir
			}
			if _, err := os.Stat(filepath.Join(root, name, "go.mod")); err == nil {
				return fs.SkipDir
			} else if !os.IsNotExist(err) {
				return err
			}
			program.Directories = append(program.Directories, plugin.Directory{Path: name})
			return nil
		}
		program.Paths = append(program.Paths, name)
		dir := path.Dir(name)
		if entry.Name() == "README.md" && entry.Type().IsRegular() {
			program.Readmes[dir] = true
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("Go source is not a regular file: %s", name)
		}
		active, err := context.MatchFile(filepath.Join(root, dir), entry.Name())
		if err != nil || !active {
			return err
		}
		file, err := files.load(program.Positions, filepath.Join(root, name), nil)
		if err != nil {
			return err
		}
		files.walked[file] = true
		index, seen := packageIndex[dir]
		if !seen {
			index = len(program.Packages)
			packageIndex[dir] = index
			program.Packages = append(program.Packages, plugin.Package{Dir: dir, ImportPath: program.ImportPath(dir)})
		}
		program.Packages[index].Files = append(program.Packages[index].Files, plugin.File{Path: name, AST: file})
		return nil
	})
}

func restore(program *plugin.Program, translated map[string]types.Object, functions map[string]plugin.Function) {
	for _, pkg := range program.Packages {
		for _, file := range pkg.Files {
			for node := range ast.Preorder(file.AST) {
				switch node := node.(type) {
				case *ast.Ident:
					if _, known := program.Definitions[node]; known {
						continue
					}
					if object, ok := translated[program.Positions.Position(node.Pos()).String()]; ok {
						program.Definitions[node] = object
					}
				case *ast.FuncDecl:
					if _, known := program.Functions[node]; known {
						continue
					}
					if function, ok := functions[program.Positions.Position(node.Name.Pos()).String()]; ok {
						program.Functions[node] = function
					}
				}
			}
		}
	}
}

// fileCache shares syntax trees between the directory walk and the type checker.
type fileCache struct {
	positions *token.FileSet
	parse     func(*token.FileSet, string, any, parser.Mode) (*ast.File, error)
	mutex     sync.Mutex
	parsed    map[string]*ast.File
	walked    map[*ast.File]bool
}

func (c *fileCache) load(_ *token.FileSet, filename string, source []byte) (*ast.File, error) {
	key := filepath.Clean(filename)
	if runtime.GOOS == "windows" {
		key = strings.ToLower(key)
	}
	c.mutex.Lock()
	file, ok := c.parsed[key]
	c.mutex.Unlock()
	if ok {
		return file, nil
	}
	var content any
	if source != nil {
		content = source
	}
	file, err := c.parse(c.positions, filename, content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return file, err
	}
	c.mutex.Lock()
	c.parsed[key] = file
	c.mutex.Unlock()
	return file, nil
}
