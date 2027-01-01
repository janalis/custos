package cli

import (
	"context"
	"io"

	"github.com/janalis/custos/internal/inspection/analysis"

	"github.com/janalis/custos/internal/editor/lsp"
)

func cmdLSP(version string, args []string, stdin io.Reader, stdout, stderr io.Writer, extra []analysis.Rule) error {
	fs := newFlagSet("lsp", stdout, stderr)
	_ = fs.Bool("stdio", true, "communicate over stdin/stdout (the only transport)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := noArgs("lsp", fs.Args()); err != nil {
		return err
	}
	return lsp.ServeWith(context.Background(), stdin, stdout, version, rulesWithExtra(extra))
}
