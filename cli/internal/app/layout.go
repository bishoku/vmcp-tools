package app

import (
	"bytes"

	"errors"
	"fmt"
	"go/token"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/dependency"
	"github.com/bishoku/vmcp-tools/internal/contract"
	"go.yaml.in/yaml/v3"
)

const config = "vmcp.yaml"
const entry = "cmd/plugin/zz_generated_wasip1.go"
const genDir = "internal/gen/dependencies"

type toolSpec struct {
	Package      string   `yaml:"package,omitempty"`
	Description  string   `yaml:"description,omitempty"`
	Dependencies []string `yaml:"dependencies"`
}
type binding struct {
	Tools     []string             `yaml:"-" json:"tools,omitempty"`
	Contract  *dependency.Contract `yaml:"-" json:"contract,omitempty"`
	Upstream  string               `json:"upstream"`
	Operation string               `json:"operation"`
}
type project struct {
	SchemaVersion int `yaml:"schemaVersion"`
	Name          string
	Version       string
	Tools         map[string]toolSpec
	Bindings      map[string]binding `yaml:"dependencies"`
	document      *yaml.Node
}
type snapshot struct {
	Upstream  string `json:"upstream"`
	Operation string `json:"operation"`
	dependency.Contract
}

func packageName(name string) string {
	id := strings.ToLower(strings.NewReplacer("-", "_", ".", "_").Replace(name))
	if !token.IsIdentifier(id) || id == "main" || id == "init" || id == "internal" || id == "vendor" || id == "testdata" || strings.HasPrefix(id, "_") {
		id = "p" + id
	}
	return id
}
func (p project) pkg(n string) string {
	if s := p.Tools[n].Package; s != "" {
		return s
	}
	return packageName(n)
}
func (p project) dir(n string) string { return filepath.Join("internal/tools", p.pkg(n)) }
func toolFile(n string) string        { return filepath.Join("internal/tools", packageName(n), "handler.go") }
func helper(n string) string          { return filepath.Join(genDir, packageName(n), "zz_generated.go") }
func pinPath(n string) string         { return filepath.Join("contracts", n+".json") }
func managed() bool                   { _, err := os.Stat(config); return err == nil }
func artifact(file string) string {
	if managed() {
		return filepath.Join("dist", file)
	}
	return file
}
func target() string {
	if managed() {
		return "./cmd/plugin"
	}
	return "."
}
func loadProject() (project, error) {
	var p project
	raw, err := os.ReadFile(config)
	if err != nil {
		if _, legacy := os.Stat("vmcp.json"); legacy == nil {
			return p, errors.New("CLI v1 project detected. Follow cli/MIGRATION.md to create a vmcp.yaml project")
		}
		return p, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err = dec.Decode(&p); err != nil {
		return p, err
	}
	if dec.Decode(new(yaml.Node)) != io.EOF {
		return p, errors.New("expected one YAML document")
	}
	p.document = new(yaml.Node)
	if err = yaml.Unmarshal(raw, p.document); err != nil {
		return p, err
	}
	if p.SchemaVersion != 2 || !valid.MatchString(p.Name) || !valid.MatchString(p.Version) || p.Tools == nil || p.Bindings == nil {
		return p, errors.New("expected schemaVersion 2, name, version, tools and dependencies in vmcp.yaml")
	}
	if err = p.validateNames(); err != nil {
		return p, err
	}
	for n, b := range p.Bindings {
		raw, err := os.ReadFile(pinPath(n))
		if err != nil {
			return p, err
		}
		var snap snapshot
		if err = contract.Decode(raw, &snap); err != nil {
			return p, fmt.Errorf("%s: %w", pinPath(n), err)
		}
		if snap.Upstream != b.Upstream || snap.Operation != b.Operation {
			return p, fmt.Errorf("%s target differs from vmcp.yaml, restore the mapping or remove and add the dependency", n)
		}
		pin, e := dependency.Pin(snap.Input, snap.Output)
		if e != nil || pin.Hash != snap.Hash {
			return p, fmt.Errorf("%s checksum mismatch, restore the contract", pinPath(n))
		}
		b.Contract = &snap.Contract
		for _, name := range slices.Sorted(maps.Keys(p.Tools)) {
			if slices.Contains(p.Tools[name].Dependencies, n) {
				b.Tools = append(b.Tools, name)
			}
		}
		p.Bindings[n] = b
	}
	return p, nil
}
func (p project) validateNames() error {
	seen := map[string]bool{}
	for n, t := range p.Tools {
		pkg := p.pkg(n)
		if !valid.MatchString(n) || !valid.MatchString(pkg) || pkg != packageName(pkg) || seen[pkg] {
			return fmt.Errorf("invalid or duplicate tool package %q for %q", pkg, n)
		}
		seen[pkg] = true
		deps := map[string]bool{}
		for _, d := range t.Dependencies {
			if !valid.MatchString(d) || deps[d] {
				return fmt.Errorf("%s: invalid or duplicate dependency %q", n, d)
			}
			deps[d] = true
		}
	}
	seen = map[string]bool{}
	for n, b := range p.Bindings {
		pkg := packageName(n)
		if !valid.MatchString(n) || seen[pkg] || b.Upstream == "" || b.Operation == "" {
			return fmt.Errorf("invalid or conflicting dependency %q", n)
		}
		seen[pkg] = true
	}
	return nil
}

// Preserve comments and ordering on unchanged YAML keys when CLI commands edit mappings.
func mergeYAML(old, next *yaml.Node) {
	next.HeadComment = old.HeadComment
	next.LineComment = old.LineComment
	next.FootComment = old.FootComment
	if old.Kind != next.Kind {
		return
	}
	if old.Kind == yaml.ScalarNode && old.Value == next.Value {
		next.Style = old.Style
	}
	if old.Kind == yaml.SequenceNode {
		for i, v := range next.Content {
			if i < len(old.Content) {
				mergeYAML(old.Content[i], v)
			}
		}
	}
	if old.Kind != yaml.MappingNode {
		return
	}
	remaining := next.Content
	next.Content = nil
	for i := 0; i < len(old.Content); i += 2 {
		for j := 0; j < len(remaining); j += 2 {
			if old.Content[i].Value == remaining[j].Value {
				mergeYAML(old.Content[i+1], remaining[j+1])
				next.Content = append(next.Content, old.Content[i], remaining[j+1])
				remaining = slices.Delete(remaining, j, j+2)
				break
			}
		}
	}
	next.Content = append(next.Content, remaining...)
}
func (p project) encode() ([]byte, error) {
	var node yaml.Node
	if err := node.Encode(p); err != nil {
		return nil, err
	}
	if p.document != nil {
		mergeYAML(p.document.Content[0], &node)
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&node); err != nil {
		return nil, err
	}
	return buf.Bytes(), enc.Close()
}
func snapshotBytes(b binding) []byte {
	return pretty(snapshot{b.Upstream, b.Operation, *b.Contract})
}
