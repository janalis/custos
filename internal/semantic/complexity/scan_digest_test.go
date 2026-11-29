package complexity

import (
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
)

func TestScanDigestRevisionAndOrder(t *testing.T) {
	var absent *ScanSnapshot
	if absent.Digest() != "" {
		t.Fatal("nil digest")
	}
	a := syntax.ParseBest("a.php", []byte("<?php function a(){}"), syntax.Options{})
	b := syntax.ParseBest("b.php", []byte("<?php function b(){}"), syntax.Options{})
	first := BuildScanSnapshot([]*syntax.File{a, b}, nil, phpversion.PHP84)
	second := BuildScanSnapshot([]*syntax.File{b, a}, nil, phpversion.PHP84)
	if first.Digest() == "" || first.Digest() != second.Digest() {
		t.Fatal("unstable discovery order")
	}
	changed := syntax.ParseBest("a.php", []byte("<?php function a(){return 1;}"), syntax.Options{})
	if first.Digest() == BuildScanSnapshot([]*syntax.File{changed, b}, nil, phpversion.PHP84).Digest() {
		t.Fatal("source revision retained digest")
	}
}
