package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/janalis/custos/internal/inspection/analysis"

	"github.com/janalis/custos/internal/editor/mcp"
	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/project/config"
)

func cmdMCP(version string, args []string, stdin io.Reader, stdout, stderr io.Writer, extra []analysis.Rule) error {
	fs := newFlagSet("mcp", stdout, stderr)
	stdio := fs.Bool("stdio", false, "communicate over stdin/stdout (the default)")
	root := fs.String("root", "", "default workspace root")
	settings := fs.String("workspaces", "", "private JSON workspace, identity and transport configuration")
	storage := fs.String("storage", "", "private checkpoint directory outside workspaces")
	listen := fs.String("http", "", "serve Streamable HTTP at this address (default transport: stdio)")
	cert := fs.String("tls-cert", "", "HTTPS certificate for HTTP transport")
	key := fs.String("tls-key", "", "HTTPS private key for HTTP transport")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *stdio && *listen != "" {
		return errors.New("--stdio and --http are mutually exclusive")
	}
	if len(fs.Args()) > 0 {
		return errors.New("mcp accepts flags only")
	}
	var options mcp.Options
	if *settings != "" {
		data, err := safeio.ReadFile(*settings, config.MaxFileSize)
		if err != nil {
			return err
		}
		options, err = mcp.ParseOptions(data)
		if err != nil {
			return err
		}
		if *root != "" {
			return errors.New("--root cannot be combined with explicit workspaces")
		}
	} else {
		chosen := *root
		provenance := "flag"
		if chosen == "" {
			chosen = os.Getenv("CUSTOS_COMPOSER_ROOT")
			provenance = "composer launcher"
		}
		if chosen == "" {
			cfg, err := config.Load(".", extra...)
			if err != nil {
				return err
			}
			chosen = cfg.Root
			provenance = "working directory discovery"
		}
		options.Workspaces = []mcp.Workspace{{ID: "default", Root: chosen, Readers: []string{"local"}, Writers: []string{"local"}, Provenance: provenance}}
		options.Default = "default"
	}
	if *storage != "" {
		options.Storage = *storage
	}
	if *listen != "" {
		host, _, err := net.SplitHostPort(*listen)
		if err != nil {
			return err
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			if *cert == "" || *key == "" || !strings.HasPrefix(options.PublicURL, "https://") || len(options.Hosts) == 0 || len(options.Origins) == 0 {
				return errors.New("public HTTP requires TLS, HTTPS publicUrl and explicit hosts/origins")
			}
		}
		if len(options.Hosts) == 0 {
			options.Hosts = []string{*listen}
		}
	}
	server, err := mcp.New(options, rulesWithExtra(extra))
	if err != nil {
		return err
	}
	defer server.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// A second signal ends the process without waiting for running calls.
	defer context.AfterFunc(ctx, stop)()
	if *listen == "" {
		return server.ServeStdio(ctx, version, stdin, stdout)
	}
	handler, err := server.HTTPHandler(version)
	if err != nil {
		return err
	}
	for _, warning := range server.ExpiredCredentials(time.Now()) {
		fmt.Fprintln(stderr, "custos:", warning)
	}
	// Writing the answer has its time after the longest call.
	httpServer := &http.Server{Addr: *listen, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: mcp.CallTimeout + 30*time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	return serveMCPHTTP(ctx, httpServer, *cert, *key)
}

// shutdownGrace is how long running calls may go on once asked to stop.
var shutdownGrace = 10 * time.Second

// serveMCPHTTP serves until ctx is done, then lets running calls finish
// within shutdownGrace; it returns once they have ended or were cut.
func serveMCPHTTP(ctx context.Context, httpServer *http.Server, cert, key string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		grace, cancel := context.WithTimeout(context.Background(), shutdownGrace)
		defer cancel()
		if httpServer.Shutdown(grace) != nil {
			_ = httpServer.Close()
		}
	}()
	var err error
	if cert != "" || key != "" {
		err = httpServer.ListenAndServeTLS(cert, key)
	} else {
		err = httpServer.ListenAndServe()
	}
	cancel()
	<-stopped
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
