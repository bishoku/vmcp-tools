package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

const defaultSDK = "v1.0.0"

var valid = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

func ask(label string) (string, error) {
	fmt.Print(label + " > ")
	var s string
	_, err := fmt.Scanln(&s)
	return s, err
}

func pretty(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

const projectGuide = `Edit vmcp.yaml and internal/tools. Put shared domain packages under internal.
Commit contracts and generated Go alongside your code. Build outputs go to dist/.
See AGENT.md for the project skills.

1. Run vmcp-tools composite-rest tool add NAME.
2. Bind REST operations with vmcp-tools composite-rest dependency add.
3. Implement Handle, add native tests and replace the starter testdata fixture.
4. Run the following commands at the project root.

    vmcp-tools composite-rest generate
    vmcp-tools composite-rest status
    vmcp-tools composite-rest mock --lint
    vmcp-tools composite-rest verify --require-tests

Verify uses a temporary package. Run vmcp-tools composite-rest build to keep it.
Pass --compiler go to verify and build when using standard Go.
`

func initialize(a []string) error { return initializeExample(a, "") }
func initializeExample(a []string, example string) error {
	if example != "" && example != "lookup" {
		return errors.New("--example must be lookup")
	}

	if len(a) == 0 {
		s, e := ask("Go module path")
		if e != nil {
			return e
		}
		a = []string{s}
	}
	name := filepath.Base(a[0])
	dir := name
	if len(a) == 2 {
		dir = a[1]
	}
	if !valid.MatchString(name) {
		return errors.New("invalid plugin name")
	}
	target := filepath.Clean(dir)
	if _, err := os.Lstat(target); err == nil {
		return fmt.Errorf("%s already exists", target)
	} else if !os.IsNotExist(err) {
		return err
	}
	dir, err := os.MkdirTemp(filepath.Dir(target), ".vmcp-init-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	version := defaultSDK
	for _, args := range [][]string{{"mod", "init", a[0]}, {"mod", "edit", "-go=1.27.4", "-require=github.com/bishoku/vmcp-tools@" + version}} {
		c := exec.Command("go", args...)
		c.Dir = dir
		if e := command(c); e != nil {
			return e
		}
	}
	initial := project{SchemaVersion: 2, Name: name, Version: "0.1.0", Tools: map[string]toolSpec{}, Bindings: map[string]binding{}}
	data, err := initial.encode()
	if err != nil {
		return err
	}
	files := map[string][]byte{
		config:               data,
		"cmd/plugin/main.go": []byte("package main\n\n//go:generate vmcp-tools composite-rest generate\nfunc main() {}\n"),
		entry:                []byte(emptyEntry),
		".gitignore":         []byte("/dist/\n"),
		"README.md":          []byte("# " + name + "\n\n" + projectGuide),
	}
	for file, b := range files {
		path := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, b, 0644); err != nil {
			return err
		}
	}
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if err := command(tidy); err != nil {
		return err
	}
	if err := installGuides(dir, false, io.Discard); err != nil {
		return fmt.Errorf("install agent guides: %w", err)
	}
	if example != "" {
		if err := installLookup(dir); err != nil {
			return err
		}
	}
	if err := os.Rename(dir, target); err != nil {
		return err
	}
	dir = target
	if example != "" {
		fmt.Printf("Created %s. Inside the project run vmcp-tools composite-rest verify --compiler go --require-tests.\n", dir)
		return nil
	}
	fmt.Printf("Created %s. Open AGENT.md for coding agent guidance. Inside the project run vmcp-tools composite-rest tool add.\n", dir)
	return nil
}

func syncManaged() error {
	_, _, e := generate()
	return e
}

const toolStub = `package %[1]s
import ("errors";"github.com/bishoku/vmcp-tools/sdk")

type Input struct {
    // ID string ` + "`" + `json:"id" description:"Unique customer identifier"` + "`" + `
}

type Output struct {
    // Name string ` + "`" + `json:"name" description:"Customer display name"` + "`" + `
}

// Handle implements the tool declared in vmcp.yaml.
func Handle(c sdk.Context,in Input)(Output,error){
 return Output{},errors.New("tool not implemented")
}
`

func addTool(n string) error {
	p, err := loadProject()
	if err != nil {
		return err
	}
	if _, ok := p.Tools[n]; ok {
		return errors.New("tool already exists")
	}
	p.Tools[n] = toolSpec{}
	if err = p.validateNames(); err != nil {
		return err
	}
	dir := p.dir(n)
	if err = localDestination(dir); err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}
	dirTmp, err := os.MkdirTemp(filepath.Dir(dir), ".draft-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dirTmp)
	if err = os.Mkdir(filepath.Join(dirTmp, "testdata"), 0755); err != nil {
		return err
	}
	for file, src := range map[string]string{"handler.go": fmt.Sprintf(toolStub, p.pkg(n)), "handler_test.go": fmt.Sprintf("package %s\n\n// Add native tests using sdk.Context.Batch. See the vmcp-sdk guide.\n", p.pkg(n))} {
		data, e := format.Source([]byte(src))
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(dirTmp, file), data, 0644); e != nil {
			return e
		}
	}
	fixture := pretty(map[string]any{"name": "success", "input": map[string]any{}, "batches": []any{}, "want": map[string]any{}})
	if err = os.WriteFile(filepath.Join(dirTmp, "testdata", "success.json"), fixture, 0644); err != nil {
		return err
	}
	if _, e := os.Lstat(dir); !os.IsNotExist(e) {
		return fmt.Errorf("tool directory already exists: %s", dir)
	}
	if err = os.Rename(dirTmp, dir); err != nil {
		return err
	}
	if err = saveProject(p); err != nil {
		return errors.Join(err, os.Rename(dir, dirTmp))
	}
	fmt.Printf("Edit %s, add native tests and replace testdata/success.json.\nSet tools.%s.description and dependencies in vmcp.yaml (for example, dependencies: [customer]).\nFor a catalog operation run vmcp-tools composite-rest dependency add --tool %s.\n", toolFile(n), n, n)
	return nil
}
func removeTool(n string) error { return archiveTool(n, nil) }
func archiveTool(n string, preview func(string, string, project) error) error {
	p, err := loadProject()
	if err != nil {
		return err
	}
	if _, ok := p.Tools[n]; !ok {
		return errors.New("unknown tool")
	}
	dir := p.dir(n)
	if err = localDestination(dir); err != nil {
		return err
	}
	archive := filepath.Join(filepath.Dir(dir), "_removed_"+p.pkg(n))
	if _, err = os.Lstat(archive); !os.IsNotExist(err) {
		return fmt.Errorf("move existing archive %s first", archive)
	}
	if preview != nil {
		if _, err = os.Stat(dir); err != nil {
			return err
		}
		delete(p.Tools, n)
		return preview(dir, archive, p)
	}
	if err = os.Rename(dir, archive); err != nil {
		return err
	}
	delete(p.Tools, n)
	if err = saveProject(p); err != nil {
		return errors.Join(err, os.Rename(archive, dir))
	}
	fmt.Println("Archived", archive)
	return nil
}
