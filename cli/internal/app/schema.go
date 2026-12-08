package app

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/bishoku/vmcp-tools/internal/contract"
	"golang.org/x/tools/go/packages"
)

type schema map[string]any

func object(props schema, required []string) schema {
	return schema{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}
func publicSchema(t types.Type, module string, depth int) (schema, error) {
	if depth > 32 {
		return nil, fmt.Errorf("recursive or deeply nested type")
	}
	t = types.Unalias(t)
	if n, ok := t.(*types.Named); ok {
		if pkg := n.Obj().Pkg(); pkg != nil && !strings.HasPrefix(pkg.Path(), module+"/") {
			return nil, fmt.Errorf("unsupported external type %s", t)
		}
	}
	switch v := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case v.Info()&types.IsString != 0:
			return schema{"type": "string"}, nil
		case v.Info()&types.IsBoolean != 0:
			return schema{"type": "boolean"}, nil
		case v.Info()&types.IsInteger != 0:
			return schema{"type": "integer"}, nil
		case v.Info()&types.IsFloat != 0:
			return schema{"type": "number"}, nil
		}
	case *types.Pointer:
		return publicSchema(v.Elem(), module, depth+1)
	case *types.Slice:
		if types.Identical(v.Elem(), types.Typ[types.Uint8]) {
			return schema{"type": "string"}, nil
		}
		return arraySchema(v.Elem(), module, depth)
	case *types.Array:
		return arraySchema(v.Elem(), module, depth)
	case *types.Struct:
		props := schema{}
		required := []string{}
		for i := 0; i < v.NumFields(); i++ {
			field := v.Field(i)
			tag := reflect.StructTag(v.Tag(i))
			parts := strings.Split(tag.Get("json"), ",")
			if parts[0] == "-" {
				continue
			}
			if field.Embedded() {
				return nil, fmt.Errorf("embedded field %s unsupported", field.Name())
			}
			if !field.Exported() {
				continue
			}
			name := parts[0]
			if name == "" {
				name = field.Name()
			}
			if _, ok := props[name]; ok {
				return nil, fmt.Errorf("duplicate JSON field %s", name)
			}
			for _, opt := range parts[1:] {
				if opt != "omitempty" && opt != "omitzero" {
					return nil, fmt.Errorf("%s: unsupported json option %q", name, opt)
				}
			}
			if len(parts) == 1 {
				required = append(required, name)
			}
			child, err := publicSchema(field.Type(), module, depth+1)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if desc := tag.Get("description"); desc != "" {
				child["description"] = desc
			}
			props[name] = child
		}
		return object(props, required), nil
	}
	return nil, fmt.Errorf("unsupported public type %s", t)
}
func arraySchema(elem types.Type, module string, depth int) (schema, error) {
	item, err := publicSchema(elem, module, depth+1)
	if err != nil {
		return nil, err
	}
	return schema{"type": "array", "items": item}, nil
}

// Overlay pending clients so add and sync can validate before committing files.
// Handler bodies may still need edits after a contract change. Build checks those.
func analyze(p project, module string, names []string, overlay map[string][]byte, strict bool) ([]contract.Tool, error) {
	tools := []contract.Tool{}
	if len(names) == 0 {
		return tools, nil
	}
	var patterns []string
	for _, n := range names {
		patterns = append(patterns, "./"+p.dir(n))
	}
	cfg := packages.Config{Mode: packages.LoadSyntax, Overlay: overlay, Env: append(pluginEnvironment(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")}
	loaded, err := packages.Load(&cfg, patterns...)
	if err != nil {
		return nil, err
	}
	byPath := map[string]*packages.Package{}
	for _, pkg := range loaded {
		byPath[pkg.PkgPath] = pkg
	}
	for _, n := range names {
		pkg := byPath[module+"/"+p.dir(n)]
		if pkg == nil {
			return nil, fmt.Errorf("%s: package missing", p.dir(n))
		}
		for _, problem := range pkg.Errors {
			if strict || problem.Kind != packages.TypeError {
				return nil, fmt.Errorf("%s", problem)
			}
		}
		if pkg.Types == nil {
			return nil, fmt.Errorf("%s: unavailable type information", n)
		}
		if pkg.Name != p.pkg(n) {
			return nil, fmt.Errorf("%s: expected package %s", n, p.pkg(n))
		}
		fn, ok := pkg.Types.Scope().Lookup("Handle").(*types.Func)
		if !ok {
			return nil, fmt.Errorf("%s: missing Handle", p.dir(n))
		}
		sig := fn.Type().(*types.Signature)
		if sig.Params().Len() != 2 || sig.Results().Len() != 2 || types.TypeString(sig.Params().At(0).Type(), nil) != "github.com/bishoku/vmcp-tools/sdk.Context" || !types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type()) {
			return nil, fmt.Errorf("%s: expected Handle(sdk.Context, Input) (Output, error)", pkg.Fset.Position(fn.Pos()))
		}
		in, err := publicSchema(sig.Params().At(1).Type(), module, 0)
		if err != nil {
			return nil, fmt.Errorf("%s input: %w", pkg.Fset.Position(fn.Pos()), err)
		}
		out, err := publicSchema(sig.Results().At(0).Type(), module, 0)
		if err != nil {
			return nil, fmt.Errorf("%s output: %w", pkg.Fset.Position(fn.Pos()), err)
		}
		spec := p.Tools[n]
		if err = declared(pkg, module, p, spec); err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		tools = append(tools, contract.Tool{Name: n, Description: spec.Description, Dependencies: spec.Dependencies, InputSchema: pretty(in), OutputSchema: pretty(object(schema{"result": out}, []string{"result"}))})
	}
	return tools, nil
}
func declared(pkg *packages.Package, module string, p project, t toolSpec) error {
	for path := range pkg.Imports {
		if !strings.HasPrefix(path, module+"/"+genDir+"/") {
			continue
		}
		found := false
		for _, d := range t.Dependencies {
			if _, ok := p.Bindings[d]; ok && path == module+"/"+genDir+"/"+packageName(d) {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("undeclared generated dependency %s", path)
		}
	}
	var err error
	for _, f := range pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			if err != nil {
				return false
			}
			var expr ast.Expr
			switch x := n.(type) {
			case *ast.CallExpr:
				sel, ok := x.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Call" || len(x.Args) == 0 {
					return true
				}
				method := pkg.TypesInfo.Selections[sel]
				if method == nil || method.Obj().Pkg() == nil || method.Obj().Pkg().Path() != "github.com/bishoku/vmcp-tools/sdk" {
					return true
				}
				expr = x.Args[0]
			case *ast.CompositeLit:
				typ := pkg.TypesInfo.TypeOf(x)
				if typ == nil || typ.String() != "github.com/bishoku/vmcp-tools/sdk.Request" {
					return true
				}
				for _, e := range x.Elts {
					if kv, ok := e.(*ast.KeyValueExpr); ok {
						if k, ok := kv.Key.(*ast.Ident); ok && k.Name == "Name" {
							expr = kv.Value
						}
					}
				}
			}
			if lit, ok := expr.(*ast.BasicLit); ok {
				alias, _ := strconv.Unquote(lit.Value)
				if !slices.Contains(t.Dependencies, alias) {
					err = fmt.Errorf("%s: declare dependency %q in vmcp.yaml", pkg.Fset.Position(lit.Pos()), alias)
				}
			}
			return true
		})
	}
	return err
}
