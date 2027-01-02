package cli

import (
	"context"
	"errors"
	"io"

	"github.com/janalis/custos/internal/inspection/analysis"

	"github.com/janalis/custos/internal/editor/lsp"
)

func cmdLSP(version string, args []string, stdin io.Reader, stdout, stderr io.Writer, extra []analysis.Rule) (int, error) {
	fs := newFlagSet("lsp", stdout, stderr)
	_ = fs.Bool("stdio", true, "communicate over stdin/stdout (the only transport)")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	if err := noArgs("lsp", fs.Args()); err != nil {
		return 0, err
	}
	err := lsp.ServeWith(context.Background(), stdin, stdout, version, rulesWithExtra(extra))
	if errors.Is(err, lsp.ErrNoShutdown) {
		return 1, nil // as the protocol asks; the client knows why
	}
	return 0, err
}
