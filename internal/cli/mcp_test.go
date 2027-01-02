package cli

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/janalis/custos/internal/editor/mcp"
	"github.com/janalis/custos/internal/project"
)

func TestMCPCommand(t *testing.T) {
	root := t.TempDir()
	storage := filepath.Join(t.TempDir(), "private")
	t.Setenv("CUSTOS_COMPOSER_ROOT", root)
	for _, args := range [][]string{{"--stdio", "--http", "127.0.0.1:8765"}, {"--bad"}, {"file.php"}, {"--workspaces", filepath.Join(root, "missing")}, {"--http", "invalid"}, {"--http", "0.0.0.0:8765"}, {"--root", filepath.Join(root, "missing")}} {
		if err := cmdMCP("test", args, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
			t.Fatal(args)
		}
	}
	if code := Run("test", []string{"mcp", "--root", root, "--storage", storage}, strings.NewReader(""), io.Discard, io.Discard); code != 0 {
		t.Fatal(code)
	}
	if err := cmdMCP("test", []string{"--stdio", "--storage", storage}, strings.NewReader(""), io.Discard, io.Discard, nil); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CUSTOS_COMPOSER_ROOT", "")
	t.Chdir(root)
	if err := cmdMCP("test", []string{"--storage", storage}, strings.NewReader(""), io.Discard, io.Discard, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "custos.json"), []byte("bad json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := cmdMCP("test", []string{"--storage", storage}, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
		t.Fatal("bad discovered config")
	}
	if err := os.Remove(filepath.Join(root, "custos.json")); err != nil {
		t.Fatal(err)
	}
	options := mcp.Options{Storage: storage, Default: "app", Workspaces: []mcp.Workspace{{ID: "app", Root: root, Readers: []string{"local"}}}}
	configPath := filepath.Join(t.TempDir(), "workspaces.json")
	write := func(value any) {
		b, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(configPath, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(options)
	if err := cmdMCP("test", []string{"--workspaces", configPath, "--root", root}, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
		t.Fatal("conflicting root")
	}
	if err := cmdMCP("test", []string{"--workspaces", configPath}, strings.NewReader(""), io.Discard, io.Discard, nil); err != nil {
		t.Fatal(err)
	}
	if err := cmdMCP("test", []string{"--workspaces", configPath, "--http", "127.0.0.1:8765"}, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
		t.Fatal("anonymous HTTP")
	}
	write(map[string]any{"unknown": true})
	if err := cmdMCP("test", []string{"--workspaces", configPath}, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
		t.Fatal("unknown setting")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	options.Credentials = []mcp.Credential{{SHA256: project.Fingerprint([]byte("token")), Identity: "local", Expires: time.Now().Add(time.Hour), Scopes: []string{"custos:read"}}}
	write(options)
	if err := cmdMCP("test", []string{"--workspaces", configPath, "--http", listener.Addr().String()}, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
		t.Fatal("occupied listen unexpectedly succeeded")
	}
	options.Credentials[0].Expires = time.Now().Add(-time.Hour)
	write(options)
	var warned strings.Builder
	_ = cmdMCP("test", []string{"--workspaces", configPath, "--http", listener.Addr().String()}, strings.NewReader(""), io.Discard, &warned, nil)
	if !strings.Contains(warned.String(), "credential of local expired on ") {
		t.Errorf("expired credential: %q", warned.String())
	}
	if err := cmdMCP("test", []string{"--workspaces", configPath, "--http", listener.Addr().String(), "--tls-cert", "missing", "--tls-key", "missing"}, strings.NewReader(""), io.Discard, io.Discard, nil); err == nil {
		t.Fatal("invalid TLS unexpectedly succeeded")
	}
}

func TestMCPHTTPShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := serveMCPHTTP(ctx, &http.Server{Addr: "127.0.0.1:0", Handler: http.NotFoundHandler()}, "", "")
	if err != nil {
		t.Fatal(err)
	}
}

// serveSlow serves a handler that blocks until release, requests it once,
// and stops the server while the request runs; it returns the response code,
// 0 when the connection was cut, and the order in which the two ended.
func serveSlow(t *testing.T, release chan struct{}, whileStopping func()) (code int, serverFirst bool) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	listener.Close()
	entered := make(chan struct{})
	var handled atomic.Bool
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		select {
		case <-release:
		case <-r.Context().Done():
		}
		handled.Store(true)
		w.WriteHeader(http.StatusAccepted)
	})
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- serveMCPHTTP(ctx, &http.Server{Addr: addr, Handler: handler}, "", "") }()
	answer := make(chan int, 1)
	go func() {
		for {
			res, err := http.Get("http://" + addr)
			if err == nil {
				res.Body.Close()
				answer <- res.StatusCode
				return
			}
			select {
			case <-entered:
				answer <- 0
				return
			case <-time.After(5 * time.Millisecond): // not listening yet
			}
		}
	}()
	<-entered
	cancel()
	whileStopping()
	if err := <-served; err != nil {
		t.Fatal(err)
	}
	return <-answer, !handled.Load()
}

// TestMCPHTTPFinishesRunningCalls: the server returns after the call in
// progress, whose answer is sent.
func TestMCPHTTPFinishesRunningCalls(t *testing.T) {
	release := make(chan struct{})
	code, early := serveSlow(t, release, func() {
		time.Sleep(20 * time.Millisecond) // the server must not return in this window
		close(release)
	})
	if code != http.StatusAccepted || early {
		t.Errorf("answer %d, server returned first: %v", code, early)
	}
}

// TestMCPHTTPCutsLongCalls: a call outlasting the grace is cut.
func TestMCPHTTPCutsLongCalls(t *testing.T) {
	old := shutdownGrace
	shutdownGrace = time.Millisecond
	defer func() { shutdownGrace = old }()
	if code, _ := serveSlow(t, make(chan struct{}), func() {}); code != 0 {
		t.Errorf("answer %d", code)
	}
}
