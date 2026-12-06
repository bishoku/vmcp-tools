package console

import (
	"bytes"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCredentialIsolation(t *testing.T) {
	keyring.MockInit()
	t.Setenv("VMCP_MANAGEMENT_TOKEN", "")
	os.Unsetenv("VMCP_MANAGEMENT_TOKEN")
	file := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("VMCP_CONFIG", file)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/me" || r.Header.Get("Authorization") != "Bearer secret-value" {
			http.Error(w, "denied", 401)
			return
		}
		fmt.Fprint(w, `{"name":"reader"}`)
	}))
	defer srv.Close()
	run := func(ok bool, args ...string) {
		t.Helper()
		root := &cobra.Command{Use: "test", SilenceUsage: true, SilenceErrors: true}
		(&Options{}).Install(root)
		root.SetArgs(args)
		root.SetIn(strings.NewReader("secret-value\n"))
		var out bytes.Buffer
		root.SetOut(&out)
		err := root.Execute()
		if (err == nil) != ok || strings.Contains(out.String(), "secret-value") {
			t.Fatalf("%v: %v", args, err)
		}
	}
	run(true, "config", "set-context", "dev", "--server", srv.URL)
	run(true, "auth", "login", "--token-stdin")
	run(true, "auth", "status")
	run(true, "config", "set-context", "other", "--server", srv.URL)
	run(false, "auth", "status", "--context", "other")
	run(true, "auth", "logout")
	run(false, "auth", "status")
	data, err := os.ReadFile(file)
	if err != nil || bytes.Contains(data, []byte("secret-value")) {
		t.Fatal("unsafe config")
	}
}
