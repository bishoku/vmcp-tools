package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Select the same target and build mode for dependency discovery and linking.
func guestCommand(compiler, action string, args ...string) *exec.Cmd {
	opts := []string{action, "-buildmode=c-shared"}
	if compiler == "tinygo" {
		opts = append(opts, "-target=wasip1")
	}
	cmd := exec.Command(compiler, append(opts, args...)...)
	cmd.Env = pluginEnvironment()
	if compiler == "go" {
		cmd.Env = append(cmd.Env, "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	}
	return cmd
}

// Inspect the actual target dependency graph, including local replacements.
// This is a source convention for reviewed plugins. It cannot attest a binary.
func checkSource(compiler string) error {
	cmd := guestCommand(compiler, "list", "-deps", "-json", target())
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(out))
	checked := 0
	for {
		var p struct {
			Dir, ImportPath                                        string
			Standard                                               bool
			GoFiles, SFiles, SysoFiles, CgoFiles, CFiles, CXXFiles []string
		}
		err = d.Decode(&p)
		if err == io.EOF {
			if checked == 0 {
				return errors.New("no plugin source files found")
			}
			return nil
		}
		if err != nil {
			return err
		}
		if p.Standard || p.ImportPath == "github.com/bishoku/vmcp-tools/sdk" {
			continue
		}
		if len(p.SFiles)+len(p.SysoFiles)+len(p.CgoFiles)+len(p.CFiles)+len(p.CXXFiles) > 0 {
			return fmt.Errorf("%s: native sources and binary objects are unsupported for plugin builds", p.ImportPath)
		}
		for _, file := range p.GoFiles {
			checked++
			if err = checkFile(filepath.Join(p.Dir, file), nil); err != nil {
				return err
			}
		}
	}
}

func checkFile(path string, src any) error {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, path, src, parser.ParseComments)
	if err != nil {
		return err
	}
	var issues []error
	reject := func(n ast.Node, reason string) {
		issues = append(issues, fmt.Errorf("%s: plugin build rejects %s", fs.Position(n.Pos()), reason))
	}
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if path == "unsafe" {
			reject(imp, "unsafe")
		}
	}
	for _, decl := range f.Decls {
		switch v := decl.(type) {
		case *ast.GenDecl:
			if v.Tok == token.VAR {
				reject(v, "package variables")
			}
		case *ast.FuncDecl:
			if v.Recv == nil && v.Name.Name == "init" {
				reject(v, "init functions")
			}
		}
	}
	for _, group := range f.Comments {
		for _, c := range group.List {
			if strings.HasPrefix(c.Text, "//go:wasmimport") || strings.HasPrefix(c.Text, "//go:linkname") {
				reject(c, "direct host imports and linkname")
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if _, ok := n.(*ast.GoStmt); ok {
			reject(n, "goroutines, use Context.Parallel")
		}
		return true
	})
	return errors.Join(issues...)
}
