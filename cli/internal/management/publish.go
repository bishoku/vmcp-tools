package management

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Upload struct {
	Repository string `json:"repository"`
	Scope      string `json:"scope"`
	Team       string `json:"team,omitempty"`
}

func (u Upload) Validate() error {
	if !(u.Scope == "tenant" && u.Team == "" || u.Scope == "team" && strings.TrimSpace(u.Team) != "") {
		return errors.New("choose tenant scope or team scope with a team slug")
	}
	raw := u.Repository
	repo, err := url.Parse(raw)
	invalid := errors.New("provide an HTTPS repository URL with a path and without credentials, query or fragment")
	if err != nil || len(raw) > 2048 || repo.Scheme != "https" || repo.Hostname() == "" || repo.User != nil || repo.RawPath != "" || strings.ContainsAny(raw, "?#\\ \t\r\n") || strings.HasSuffix(repo.Host, ":") {
		return invalid
	}
	if port := repo.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return invalid
		}
	}
	for _, part := range strings.Split(strings.Trim(repo.Path, "/"), "/") {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, "@:\\?#\x00\r\n\t") {
			return invalid
		}
	}
	return nil
}

type Published struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"sha256"`
}

func (c *Client) Server() string { return strings.TrimSuffix(c.base, "/api/v1") }

func (c *Client) Publish(ctx context.Context, meta Upload, artifact []byte) (Published, error) {
	var result Published
	if err := meta.Validate(); err != nil {
		return result, err
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	data, err := json.Marshal(meta)
	if err != nil {
		return result, err
	}
	if err = form.WriteField("metadata", string(data)); err != nil {
		return result, err
	}
	file, err := form.CreateFormFile("package", "plugin.vmcp")
	if err != nil {
		return result, err
	}
	if _, err = file.Write(artifact); err != nil {
		return result, err
	}
	if err = form.Close(); err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/plugins", &body)
	if err != nil {
		return result, err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	if err = c.send(req, http.StatusCreated, &result); err != nil {
		return result, fmt.Errorf("upload failed or unconfirmed, check the plugin catalog before retrying: %w", err)
	}
	if result.ID == "" {
		return result, errors.New("missing uploaded version ID, check the plugin catalog")
	}
	if result.Digest != fmt.Sprintf("%x", sha256.Sum256(artifact)) {
		return result, errors.New("server returned a different package checksum, inspect the uploaded version")
	}
	return result, nil
}
