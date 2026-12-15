package untrustedfilesystempath

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/testing/ruletest"
)

func TestServerGeneratedUploadPath(t *testing.T) {
	e := ruletest.Engine(t, New(), 0)
	f := syntax.Parse("upload.php", []byte("<?php $content=file_get_contents($_FILES['file']['tmp_name']);"), syntax.Options{})
	if got := e.Analyze(f); len(got) != 0 {
		t.Fatalf("server generated upload path must not be tainted: %+v", got)
	}
}
