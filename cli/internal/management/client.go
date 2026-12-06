package management

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type Endpoint struct {
	Server string `json:"server"`
	CA     string `json:"caFile,omitempty"`
}

func (e Endpoint) Validate() error {
	u, err := url.Parse(e.Server)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.ContainsAny(e.Server, "?#") || u.Scheme != "https" && (u.Scheme != "http" || !(u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())) {
		return errors.New("use an HTTPS server URL without credentials, query or fragment (HTTP allowed on loopback)")
	}
	return nil
}

type Client struct {
	base, token string
	http        *http.Client
}

func New(e Endpoint, token string) (*Client, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if token == "" {
		return nil, errors.New("missing management token")
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if e.CA != "" {
		pem, err := os.ReadFile(e.CA)
		if err != nil {
			return nil, err
		}
		roots, err := x509.SystemCertPool()
		if err != nil {
			return nil, err
		}
		if !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("invalid CA file")
		}
		tr.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	}
	return &Client{strings.TrimRight(e.Server, "/") + "/api/v1", token, &http.Client{Transport: tr, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+path, nil)
	if err != nil {
		return err
	}
	return c.send(req, http.StatusOK, out)
}

func (c *Client) send(req *http.Request, status int, out any) error {
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		var p struct{ Code string }
		json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&p)
		if p.Code == "plugin_version_exists" {
			return errors.New("plugin version already exists (HTTP 409), increment the project version before publishing a new revision")
		}
		if req.Method == http.MethodPost && res.StatusCode == http.StatusForbidden {
			return errors.New("plugin upload denied (HTTP 403), use a platform administrator credential")
		}
		return fmt.Errorf("management API HTTP %d (%q)", res.StatusCode, p.Code)
	}
	dec := json.NewDecoder(res.Body)
	dec.UseNumber()
	return dec.Decode(out)
}

func (c *Client) Me(ctx context.Context) (map[string]any, error) {
	var m map[string]any
	err := c.get(ctx, "/me", &m)
	return m, err
}

type Upstream struct {
	Transport   string          `json:"transport,omitempty"`
	Health      json.RawMessage `json:"health,omitempty"`
	Version     int64           `json:"version,omitempty"`
	Slug        string          `json:"slug"`
	Name        string          `json:"name"`
	Kind        string          `json:"kind"`
	Team        string          `json:"ownerTeam"`
	Enabled     bool            `json:"enabled"`
	Count       int             `json:"toolCount"`
	Description string          `json:"description,omitempty"`
	Rest        *REST           `json:"rest,omitempty"`
}
type REST struct {
	Operations []Operation `json:"operations"`
}
type Operation struct {
	Name           string          `json:"name"`
	Description    string          `json:"description,omitempty"`
	Method         string          `json:"method"`
	Path           string          `json:"path"`
	Enabled        bool            `json:"enabled"`
	ReadOnly       bool            `json:"readOnly"`
	ResponseFormat string          `json:"responseFormat,omitempty"`
	ResponseFields []string        `json:"responseFields,omitempty"`
	ResponsePaths  [][]string      `json:"responseFieldPaths,omitempty"`
	BodyArgument   string          `json:"bodyArgumentName,omitempty"`
	Statuses       []int           `json:"successStatuses,omitempty"`
	Parameters     json.RawMessage `json:"parameters,omitempty"`
	Body           json.RawMessage `json:"bodySchema,omitempty"`
	Response       json.RawMessage `json:"responseSchema,omitempty"`
}
type Tool struct {
	Name   string          `json:"name"`
	Input  json.RawMessage `json:"inputSchema"`
	Output json.RawMessage `json:"outputSchema"`
}
type Target struct {
	Upstream   string   `json:"upstream"`
	Operations []string `json:"operations"`
}

func (c *Client) Targets(ctx context.Context, team string) ([]Target, error) {
	var r struct{ Targets []Target }
	err := c.get(ctx, "/composite-options?targets=true&ownerTeam="+url.QueryEscape(team), &r)
	return r.Targets, err
}

func (c *Client) List(ctx context.Context) ([]Upstream, error) {
	all := []Upstream{}
	seen := map[string]bool{}
	cursor := ""
	for {
		var p struct {
			Items      []Upstream
			NextCursor string
		}
		path := "/upstreams"
		if cursor != "" {
			path += "?cursor=" + url.QueryEscape(cursor)
		}
		if err := c.get(ctx, path, &p); err != nil {
			return nil, err
		}
		all = append(all, p.Items...)
		cursor = p.NextCursor
		if cursor == "" {
			return all, nil
		}
		if seen[cursor] {
			return nil, errors.New("repeated API cursor")
		}
		seen[cursor] = true
	}
}

var slugPattern = regexp.MustCompile(`^[a-zA-Z0-9_-][a-zA-Z0-9_.-]*$`)

func (c *Client) Upstream(ctx context.Context, slug string) (Upstream, error) {
	var u Upstream
	if !slugPattern.MatchString(slug) {
		return u, errors.New("invalid upstream slug")
	}
	err := c.get(ctx, "/upstreams/"+slug, &u)
	return u, err
}

func (c *Client) Tools(ctx context.Context, slug string) ([]Tool, error) {
	if !slugPattern.MatchString(slug) {
		return nil, errors.New("invalid upstream slug")
	}
	var p struct{ Items []Tool }
	err := c.get(ctx, "/upstreams/"+slug+"/tools", &p)
	return p.Items, err
}

func (c *Client) Tool(ctx context.Context, slug, name string) (Tool, error) {
	ts, err := c.Tools(ctx, slug)
	if err != nil {
		return Tool{}, err
	}
	for _, t := range ts {
		if t.Name == name {
			return t, nil
		}
	}
	return Tool{}, fmt.Errorf("operation %q missing from %s catalog", name, slug)
}
