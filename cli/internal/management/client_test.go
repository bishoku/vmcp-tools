package management

import (
	"context"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestTransport(t *testing.T) {
	for _, url := range []string{"http://example.org", "https://user:secret@example.org", "https://example.org/?token=x"} {
		if _, err := New(Endpoint{Server: url}, "x"); err == nil {
			t.Fatal(url)
		}
	}
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("redirect followed") }))
	defer other.Close()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/prefix/api/v1/me" {
			http.Redirect(w, r, other.URL, 302)
			return
		}
		if r.URL.Path != "/prefix/api/v1/upstreams" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Query().Get("cursor") {
		case "":
			fmt.Fprint(w, `{"items":[{"slug":"a"}],"nextCursor":"a+b/="}`)
		case "a+b/=":
			fmt.Fprint(w, `{"items":[{"slug":"b"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	file := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := New(Endpoint{Server: server.URL + "/prefix", CA: file}, "test")
	if err != nil {
		t.Fatal(err)
	}
	list, err := c.List(context.Background())
	if err != nil || len(list) != 2 || list[1].Slug != "b" {
		t.Fatal(list, err)
	}
	if _, err = c.Me(context.Background()); err == nil {
		t.Fatal("redirect accepted")
	}
}
