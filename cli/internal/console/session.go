package console

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/bishoku/vmcp-tools/cli/v2/internal/management"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

type Options struct{ Context string }
type settings struct {
	original []byte
	Current  string                         `json:"currentContext"`
	Contexts map[string]management.Endpoint `json:"contexts"`
}

func load() (settings, string, error) {
	dir, err := os.UserConfigDir()
	s := settings{Contexts: map[string]management.Endpoint{}}
	if err != nil {
		return s, "", err
	}
	path := filepath.Join(dir, "vmcp-tools", "config.json")
	if custom := os.Getenv("VMCP_CONFIG"); custom != "" {
		path = custom
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, path, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &s)
		s.original = b
	}
	if s.Contexts == nil {
		s.Contexts = map[string]management.Endpoint{}
	}
	return s, path, err
}

func save(s settings, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(lock.Name())
	current, readErr := os.ReadFile(path)
	if (readErr != nil && !os.IsNotExist(readErr)) || string(current) != string(s.original) {
		lock.Close()
		return errors.New("context configuration changed, retry")
	}
	err = json.NewEncoder(lock).Encode(s)
	closeErr := lock.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(lock.Name(), path)
}

func (o *Options) endpoint() (management.Endpoint, string, error) {
	s, _, err := load()
	if err != nil {
		return management.Endpoint{}, "", err
	}
	name := o.Context
	if name == "" {
		name = s.Current
	}
	e, ok := s.Contexts[name]
	if !ok {
		return e, "", errors.New("select a configured context with --context or config use-context")
	}
	return e, fmt.Sprintf("%x", sha256.Sum256([]byte(name+"\x00"+e.Server))), nil
}

const service = "vmcp-tools"

func (o *Options) Client() (*management.Client, error) {
	e, id, err := o.endpoint()
	if err != nil {
		return nil, err
	}
	token, env := os.LookupEnv("VMCP_MANAGEMENT_TOKEN")
	if !env {
		token, err = keyring.Get(service, id)
		if err != nil {
			return nil, errors.New("no accessible credential, run auth login or set VMCP_MANAGEMENT_TOKEN")
		}
	}
	return management.New(e, token)
}

func (o *Options) Install(root *cobra.Command) {
	root.PersistentFlags().StringVar(&o.Context, "context", "", "override active management context")
	cfg := &cobra.Command{Use: "config", Short: "Manage control-plane contexts"}
	set := cmd("set-context NAME", "Register a server (first context becomes active)", 1, func(c *cobra.Command, a []string) error {
		s, path, err := load()
		if err != nil {
			return err
		}
		server, _ := c.Flags().GetString("server")
		ca, _ := c.Flags().GetString("ca-file")
		if ca != "" {
			ca, err = filepath.Abs(ca)
			if err != nil {
				return err
			}
		}
		e := management.Endpoint{Server: strings.TrimRight(server, "/"), CA: ca}
		if err = e.Validate(); err != nil {
			return err
		}
		if strings.TrimSpace(a[0]) == "" {
			return errors.New("empty context name")
		}
		s.Contexts[a[0]] = e
		if s.Current == "" {
			s.Current = a[0]
		}
		return save(s, path)
	})
	set.Flags().String("server", "", "base URL without /api/v1")
	set.Flags().String("ca-file", "", "additional PEM trust roots")
	cfg.AddCommand(set, cmd("use-context NAME", "Select a context", 1, func(c *cobra.Command, a []string) error {
		s, path, err := load()
		if err != nil {
			return err
		}
		if _, ok := s.Contexts[a[0]]; !ok {
			return errors.New("unknown context")
		}
		s.Current = a[0]
		return save(s, path)
	}),
		cmd("current-context", "Print active context", 0, func(c *cobra.Command, _ []string) error {
			s, _, err := load()
			if err == nil {
				fmt.Fprintln(c.OutOrStdout(), s.Current)
			}
			return err
		}),
		cmd("get-contexts", "List configured servers", 0, func(c *cobra.Command, _ []string) error {
			s, _, err := load()
			if err != nil {
				return err
			}
			var names []string
			for n := range s.Contexts {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				mark := " "
				if n == s.Current {
					mark = "*"
				}
				fmt.Fprintf(c.OutOrStdout(), "%s %q %s\n", mark, n, s.Contexts[n].Server)
			}
			return nil
		}))
	auth := &cobra.Command{Use: "auth", Short: "Manage local management credentials"}
	login := cmd("login", "Verify and store a management token in the OS keyring", 0, func(c *cobra.Command, _ []string) error {
		e, id, err := o.endpoint()
		if err != nil {
			return err
		}
		if _, ok := os.LookupEnv("VMCP_MANAGEMENT_TOKEN"); ok {
			return errors.New("unset VMCP_MANAGEMENT_TOKEN before saving a login")
		}
		stdin, _ := c.Flags().GetBool("token-stdin")
		var b []byte
		if stdin {
			b, err = io.ReadAll(io.LimitReader(c.InOrStdin(), 65536))
		} else {
			fmt.Fprint(c.ErrOrStderr(), "Management token > ")
			b, err = term.ReadPassword(syscall.Stdin)
			fmt.Fprintln(c.ErrOrStderr())
		}
		if err != nil {
			return err
		}
		token := strings.TrimSpace(string(b))
		client, err := management.New(e, token)
		if err != nil {
			return err
		}
		if _, err = client.Me(c.Context()); err != nil {
			return err
		}
		return keyring.Set(service, id, token)
	})
	login.Flags().Bool("token-stdin", false, "read token from stdin")
	auth.AddCommand(login, cmd("logout", "Delete local keyring entry", 0, func(c *cobra.Command, _ []string) error {
		_, id, err := o.endpoint()
		if err != nil {
			return err
		}
		if _, ok := os.LookupEnv("VMCP_MANAGEMENT_TOKEN"); ok {
			fmt.Fprintln(c.ErrOrStderr(), "VMCP_MANAGEMENT_TOKEN is still active")
		}
		err = keyring.Delete(service, id)
		if errors.Is(err, keyring.ErrNotFound) {
			return nil
		}
		return err
	}),
		cmd("status", "Show identity returned by the control plane", 0, func(c *cobra.Command, _ []string) error {
			client, err := o.Client()
			if err != nil {
				return err
			}
			me, err := client.Me(c.Context())
			if err != nil {
				return err
			}
			return Print(c, me)
		}))
	Output(auth)
	root.AddCommand(cfg, auth, o.upstreams())
}
