// Package stubs embeds the builtin PHP symbol index generated from
// JetBrains phpstorm-stubs (Apache-2.0, see NOTICE) by tools/genstubs.
package stubs

import (
	"bytes"
	_ "embed"
	"encoding/gob"
	"sync"

	"github.com/janalis/custos/internal/semantic/index"
)

// The index is embedded uncompressed: inflating it took a fifth of a
// one-file run, and release archives compress the binary anyway.
//
//go:embed stubs.gob
var data []byte

//go:embed VERSION
var Version string

var (
	once sync.Once
	ix   *index.Index
	// exts holds the extensions the stubs describe (see Extensions).
	exts map[string]bool
)

// Index returns the builtin symbol index (decoded on first use).
func Index() *index.Index {
	load()
	return ix
}

func load() {
	once.Do(func() { ix, exts = must(decode(data)) })
}

// Extensions returns the names of the extensions the stubs describe, as
// Composer spells a platform requirement after `ext-` (lower case, spaces
// as dashes: `zend-opcache`).
func Extensions() map[string]bool {
	load()
	return exts
}

// decode builds an index from gob-encoded FileSymbols.
func decode(b []byte) (*index.Index, map[string]bool, error) {
	var files []*index.FileSymbols
	if err := gob.NewDecoder(bytes.NewReader(b)).Decode(&files); err != nil {
		return nil, nil, err
	}
	addPre80Failures(files)
	addMissingProps(files)
	markBuiltin(files)
	out := index.New(nil)
	extensions := map[string]bool{}
	for _, f := range files {
		out.Add(f)
		if ext := extensionOf(f.Path); ext != "" {
			extensions[ext] = true
		}
	}
	out.Freeze()
	return out, extensions, nil
}

// must panics on a decode error: the embedded data is a build artifact, so a
// failure is a broken build, not a runtime condition.
func must(x *index.Index, exts map[string]bool, err error) (*index.Index, map[string]bool) {
	if err != nil {
		panic("stubs: " + err.Error())
	}
	return x, exts
}
