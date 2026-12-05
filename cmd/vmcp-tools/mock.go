package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"time"

	"github.com/bishoku/vmcp-tools/internal/contract"
	"github.com/bishoku/vmcp-tools/internal/toolschema"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

type stub struct {
	Name  string          `json:"name"`
	Args  json.RawMessage `json:"args"`
	Reply json.RawMessage `json:"reply"`
}
type scenario struct {
	Tool    string          `json:"tool"`
	Name    string          `json:"name"`
	Input   json.RawMessage `json:"input"`
	Batches [][]stub        `json:"batches"`
	Want    json.RawMessage `json:"want"`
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
	if len(s.Batches) == 0 || len(calls) == 0 || len(calls) != len(s.Batches[0]) {
		return nil, errors.New("unexpected batch or call count")
	}
	replies := make([]json.RawMessage, len(calls))
	for i, c := range calls {
		w := s.Batches[0][i]
		if c.Name != w.Name || !sameJSON(c.Args, w.Args) {
			return nil, fmt.Errorf("call %d expected %q %s, got %q %s", i+1, w.Name, w.Args, c.Name, c.Args)
		}
		replies[i] = w.Reply
	}
	s.Batches = s.Batches[1:]
	return replies, nil
}
func mockFile(file, fixture string) error {
	p, err := readArtifact(file)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(fixture)
	if err != nil {
		return err
	}
	var cases []scenario
	if err = contract.Decode(b, &cases); err != nil {
		return err
	}
	if len(cases) == 0 {
		return errors.New("no mock scenarios")
	}
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(1024).WithCloseOnContextDone(true))
	defer r.Close(ctx)
	if _, err = wasi_snapshot_preview1.Instantiate(ctx, r); err != nil {
		return err
	}
	if _, err = r.NewHostModuleBuilder("vmcp_c0").NewFunctionBuilder().WithFunc(contract.Transfer).Export("exchange").Instantiate(ctx); err != nil {
		return err
	}
	code, err := contract.Compile(ctx, r, p)
	if err != nil {
		return err
	}
	// Exercise the same instance across scenarios and tools for reset-capable
	// reactors. Older packages still get a fresh instance per scenario.
	reset := code.ExportedFunctions()["vmcp_reset"]
	if reset != nil && (len(reset.ParamTypes()) != 0 || !bytes.Equal(reset.ResultTypes(), []byte{api.ValueTypeI32})) {
		return errors.New("need vmcp_reset() i32")
	}
	var m api.Module
	for i, s := range cases {
		entry, err := p.Manifest.Select(s.Tool)
		if err != nil {
			return fmt.Errorf("scenario %d: %w", i+1, err)
		}
		if m == nil {
			initCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			m, err = r.InstantiateModule(initCtx, code, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
			cancel()
			if err != nil {
				return err
			}
		}
		if err := s.run(ctx, m, entry); err != nil {
			return fmt.Errorf("scenario %d %q: %w", i+1, s.Name, err)
		}
		if reset == nil {
			if err := m.Close(ctx); err != nil {
				return err
			}
			m = nil
		} else {
			clean, cancel := context.WithTimeout(ctx, time.Second)
			result, err := m.ExportedFunction("vmcp_reset").Call(clean)
			cancel()
			if err != nil {
				return fmt.Errorf("scenario %d reset: %w", i+1, err)
			}
			if result[0] != 0 || m.IsClosed() {
				return fmt.Errorf("scenario %d reset failed", i+1)
			}
		}
		fmt.Println("PASS", s.Tool, s.Name)
	}
	return nil
}
func (s scenario) run(ctx context.Context, m api.Module, entry contract.Tool) error {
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
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	x := contract.Exchange{Input: s.Input, Limit: 16 << 20, Batch: s.batch}
	ctx = x.Bind(ctx)
	got, err := x.Execute(ctx, m.ExportedFunction(entry.Entry()))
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
		return fmt.Errorf("expected %s, got %s", s.Want, got)
	}
	return nil
}
