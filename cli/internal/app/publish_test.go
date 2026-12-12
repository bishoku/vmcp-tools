package app

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
)

func TestPublishPrompts(t *testing.T) {
	ui := prompts{bufio.NewScanner(strings.NewReader("https://example.org/repo\nteam\ncrm\n")), io.Discard}
	m, err := uploadMetadata(ui, management.Upload{}, false)
	if err != nil || m.Team != "crm" || m.Scope != "team" {
		t.Fatal(m, err)
	}
	m.Scope = "tenant"
	if _, err = uploadMetadata(ui, m, true); err == nil {
		t.Fatal("tenant accepted a team")
	}
	m.Team = ""
	m.Repository = "https://secret@example.org/repo"
	if m.Validate() == nil {
		t.Fatal("credentials accepted")
	}
}

func verifyPublish(t *testing.T) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "POST" || r.URL.Path != "/api/v1/plugins" || r.Header.Get("Authorization") != "Bearer test-secret" {
			http.Error(w, "bad request", 400)
			return
		}
		var meta management.Upload
		if json.Unmarshal([]byte(r.FormValue("metadata")), &meta) != nil || meta.Team != "support" || meta.Scope != "team" || meta.Repository != "https://example.org/repo" {
			http.Error(w, "metadata", 400)
			return
		}
		f, _, err := r.FormFile("package")
		if err != nil {
			t.Error(err)
			return
		}
		defer f.Close()
		raw, err := io.ReadAll(f)
		if err != nil {
			t.Error(err)
			return
		}
		local, err := os.ReadFile("dist/plugin.vmcp")
		if err != nil || !bytes.Equal(raw, local) || !bytes.Contains(raw, []byte("overview")) {
			t.Error("unexpected uploaded bytes")
			return
		}
		w.WriteHeader(201)
		fmt.Fprintf(w, `{"id":"id","name":"sample","version":"0.1.0","sha256":"%x"}`, sha256.Sum256(raw))
	}))
	defer server.Close()
	if err := Run([]string{"config", "set-context", "publish", "--server", server.URL}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("dist/plugin.vmcp", []byte("stale"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"composite-rest", "publish", "--context", "publish", "--repository", "https://example.org/repo", "--team", "support", "--yes"}
	if err := Run(append(args, "--expect-sha256", strings.Repeat("0", 64))); err == nil || !strings.Contains(err.Error(), "mismatch") {
		t.Fatal(err)
	}
	if data, e := os.ReadFile("dist/plugin.vmcp"); e != nil || string(data) != "stale" || calls.Load() != 0 {
		t.Fatal("digest mismatch changed published state", e)
	}
	if err := Run(args); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"composite-rest", "mock", "--package", "dist/plugin.vmcp"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("internal/tools/overview/broken.go", []byte("bad source"), 0600); err != nil {
		t.Fatal(err)
	}
	if Run(args) == nil || calls.Load() != 1 {
		t.Fatal("failed build uploaded a package")
	}
	if _, err := os.Stat("dist/plugin.vmcp"); !os.IsNotExist(err) {
		t.Fatal("stale package survived failed build")
	}
	if err := os.Remove("internal/tools/overview/broken.go"); err != nil {
		t.Fatal(err)
	}
}
