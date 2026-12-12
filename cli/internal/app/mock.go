package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"reflect"
	"slices"
	"time"

	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/bishoku/vmcp-tools/internal/toolschema"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type stub struct {
	Name  string          `json:"name"`
	Args  json.RawMessage `json:"args"`
	Reply json.RawMessage `json:"reply"`
}
type scenario struct {
	source     string
	batchIndex int
	Tool       string          `json:"tool"`
	Name       string          `json:"name"`
	Input      json.RawMessage `json:"input"`
	Batches    [][]stub        `json:"batches"`
	Want       json.RawMessage `json:"want"`
}

// Ignore object ordering but preserve exact numeric tokens, including large IDs.
func sameJSON(a, b json.RawMessage) bool {
	decode := func(raw json.RawMessage) (any, error) {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()
		var v any
		err := d.Decode(&v)
		return v, err
	}
	x, e := decode(a)
	y, f := decode(b)
	return e == nil && f == nil && reflect.DeepEqual(x, y)
}

func (s *scenario) batch(ctx context.Context, calls []contract.Call) ([]json.RawMessage, error) {
	s.batchIndex++
	if len(s.Batches) == 0 || len(calls) == 0 || len(calls) != len(s.Batches[0]) {
		return nil, fmt.Errorf("batch %d: unexpected batch or call count", s.batchIndex)
	}
	replies := make([]json.RawMessage, len(calls))
	for i, c := range calls {
		w := s.Batches[0][i]
		if c.Name != w.Name || !sameJSON(c.Args, w.Args) {
			return nil, fmt.Errorf("batch %d call %d expected %q, got %q: %s", s.batchIndex, i+1, w.Name, c.Name, jsonDifference(w.Args, c.Args))
		}
		replies[i] = w.Reply
	}
	s.Batches = s.Batches[1:]
	return replies, nil
}

func mockFile(file, fixture, tool, filter string) error {
	p, err := readArtifact(file)
	if err != nil {
		return err
	}
	cases, err := scenarios(fixture, tool, filter)
	if err != nil {
		return err
	}
	return runCases(p, cases, func(s scenario) { fmt.Println("PASS", s.Tool, s.Name) })
}
func runCases(p contract.Package, cases []scenario, pass func(scenario)) error {
	if len(cases) == 0 {
		return errors.New("no mock scenarios")
	}
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(1024).WithCloseOnContextDone(true))
	defer r.Close(ctx)
	if _, err := r.NewHostModuleBuilder("vmcp_c0").NewFunctionBuilder().WithFunc(contract.Transfer).Export("exchange").Instantiate(ctx); err != nil {
		return err
	}
	code, err := compileChecked(ctx, r, p)
	if err != nil {
		return err
	}
	// Probe a disposable instance before reusing a separate one across tools.
	newInstance := func() (*contract.Reactor, error) {
		initCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		return contract.Instantiate(initCtx, r, code)
	}
	probe, err := newInstance()
	if err != nil {
		return err
	}
	if err := resetInstance(ctx, probe); err != nil {
		return fmt.Errorf("startup probe: %w", err)
	}
	if err := probe.Close(ctx); err != nil {
		return err
	}
	m, err := newInstance()
	if err != nil {
		return err
	}
	for i, s := range cases {
		entry, err := p.Manifest.Select(s.Tool)
		if err != nil {
			return fmt.Errorf("scenario %d: %w", i+1, err)
		}
		if err := s.run(ctx, m, entry); err != nil {
			return fmt.Errorf("scenario %d %q: %s %s: %w", i+1, s.Name, s.Tool, s.source, err)
		}
		if err := resetInstance(ctx, m); err != nil {
			return fmt.Errorf("scenario %d: %w", i+1, err)
		}
		pass(s)
	}
	return nil
}

func (s scenario) validate(entry contract.Tool) error {
	tool := toolschema.PluginTool(entry)
	if s.Name == "" || len(s.Input) == 0 || len(s.Want) == 0 {
		return errors.New("name, input and want required")
	}
	if tool.Name != "" && toolschema.Compile(tool.InputSchema).Validate(s.Input) != nil {
		return errors.New("scenario input violates tool.inputSchema")
	}
	count := 0
	for _, batch := range s.Batches {
		for _, c := range batch {
			count++
			if count > 64 || !slices.Contains(tool.Dependencies, c.Name) || len(c.Args) == 0 || len(c.Reply) == 0 {
				return fmt.Errorf("invalid or undeclared mock call %d %q", count, c.Name)
			}
		}
	}
	return nil
}
func (s scenario) run(ctx context.Context, m *contract.Reactor, entry contract.Tool) error {
	if err := s.validate(entry); err != nil {
		return err
	}
	tool := toolschema.PluginTool(entry)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	x := contract.Exchange{Input: s.Input, Limit: 16 << 20, Batch: s.batch}
	ctx = x.Bind(ctx)
	var got json.RawMessage
	err := m.Run(ctx, func(ctx context.Context, module api.Module) error {
		var err error
		got, err = x.Execute(ctx, module.ExportedFunction(entry.Entry()))
		return err
	})
	if err != nil {
		return err
	}
	if len(s.Batches) != 0 {
		return fmt.Errorf("%d unused batches", len(s.Batches))
	}
	if tool.Name != "" {
		if err := tool.ValidateOutput(got); err != nil {
			return err
		}
	}
	if !sameJSON(got, s.Want) {
		return errors.New(jsonDifference(s.Want, got))
	}
	return nil
}

// Reset has no request exchange and the same deadline as the gateway.
func resetInstance(ctx context.Context, m *contract.Reactor) error {
	clean, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := m.Reset(clean); err != nil {
		return fmt.Errorf("reset failed: %w", err)
	}
	return nil
}
