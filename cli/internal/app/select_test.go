package app

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/spf13/cobra"
)

func TestBatchSelection(t *testing.T) {
	if !slices.Equal(selection("2, 1-3", 4), []int{0, 1, 2}) || selection("1,9", 4) != nil {
		t.Fatal("invalid range handling")
	}
	t.Chdir(t.TempDir())
	if err := initialize([]string{"example.org/demo"}); err != nil {
		t.Fatal(err)
	}
	t.Chdir("demo")
	for _, name := range []string{"overview", "summary"} {
		if err := addTool(name); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/composite-options":
			fmt.Fprint(w, `{"targets":[{"upstream":"a","operations":["get","list"]},{"upstream":"b","operations":["get"]}]}`)
		case "/api/v1/upstreams/a/tools", "/api/v1/upstreams/b/tools":
			fmt.Fprint(w, `{"items":[{"name":"get","inputSchema":{},"outputSchema":{"properties":{"result":{}}}},{"name":"list","inputSchema":{},"outputSchema":{"properties":{"result":{}}}}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := management.New(management.Endpoint{Server: server.URL}, "token")
	if err != nil {
		t.Fatal(err)
	}
	d := catalog{client: client, scope: scope{tenant: true}}
	p, err := loadProject()
	if err != nil {
		t.Fatal(err)
	}
	c := &cobra.Command{}
	c.SetContext(context.Background())
	var log bytes.Buffer
	c.SetErr(&log)
	c.SetIn(strings.NewReader("all\n1-2\n\nall\n3\nbilling\ny\n"))
	picks, tools, err := selectDependencies(c, &d, p, nil, "", "")
	if err != nil || len(picks) != 3 || picks[2].name != "billing" || !strings.Contains(log.String(), "b_get") {
		t.Fatal(err, picks, log.String())
	}
	if err = addDependencies(c, &d, p, picks, tools); err != nil {
		t.Fatal(err)
	}
	m, _, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range m.Tools {
		if !slices.Equal(tool.Dependencies, []string{"billing", "get", "list"}) {
			t.Fatal(tool.Dependencies)
		}
	}
	before, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	c.SetIn(strings.NewReader("all\nall\nall\nall\nn\n"))
	if _, _, err = selectDependencies(c, &d, p, nil, "", ""); err == nil {
		t.Fatal("cancel accepted")
	}
	if err = addDependencies(c, &d, p, []pick{{"extra", "a", "get"}, {"bad", "b", "missing"}}, tools); err == nil {
		t.Fatal("missing target accepted")
	}
	after, err := os.ReadFile(config)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("partial write")
	}
}
