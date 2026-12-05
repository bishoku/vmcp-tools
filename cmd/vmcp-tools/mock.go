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
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

type stub struct {
	Name  string          `json:"name"`
	Args  json.RawMessage `json:"args"`
	Reply json.RawMessage `json:"reply"`
}
type scenario struct {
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
	p, err := contract.Read(file)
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
	for i, s := range cases {
		if err := s.run(ctx, r, code, p.Manifest.Dependencies); err != nil {
			return fmt.Errorf("scenario %d %q: %w", i+1, s.Name, err)
		}
		fmt.Println("PASS", s.Name)
	}
	return nil
}
func (s scenario) run(ctx context.Context, r wazero.Runtime, code wazero.CompiledModule, deps []string) error {
	if s.Name == "" || len(s.Input) == 0 || len(s.Want) == 0 {
		return errors.New("name, input and want required")
	}
	count := 0
	for _, batch := range s.Batches {
		for _, c := range batch {
			count++
			if count > 64 || !slices.Contains(deps, c.Name) || len(c.Args) == 0 || len(c.Reply) == 0 {
				return fmt.Errorf("invalid or undeclared mock call %d %q", count, c.Name)
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	x := contract.Exchange{Input: s.Input, Limit: 16 << 20, Batch: s.batch}
	ctx = x.Bind(ctx)
	m, err := r.InstantiateModule(ctx, code, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
	if err != nil {
		return err
	}
	defer m.Close(context.Background())
	got, err := x.Execute(ctx, m.ExportedFunction("run"))
	if err != nil {
		return err
	}
	if len(s.Batches) != 0 {
		return fmt.Errorf("%d unused batches", len(s.Batches))
	}
	if !sameJSON(got, s.Want) {
		return fmt.Errorf("expected %s, got %s", s.Want, got)
	}
	return nil
}
