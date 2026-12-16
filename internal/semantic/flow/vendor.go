package flow

import (
	"maps"
	"strconv"
	"strings"
	"sync"

	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/readmap"
)

// MaxVendorBytes bounds the dependency files summarized on demand: larger ones
// are generated code or data, and keep their calls unresolved.
const MaxVendorBytes = 512 << 10

// Vendor summarizes dependency files on demand. A contract that no file of
// the snapshot declares is answered from the single dependency file declaring
// the callable. Each such file is summarized once per state of the index
// (see Drop), alone: without a snapshot and without further dependency
// lookups, so its summaries depend on nothing but the file and the index,
// whichever lookup asks first.
type Vendor struct {
	index *index.Index
	// records is set when each answer and each file's summaries record what
	// they asked the index: they hold while it answers that alike (see Drop).
	records bool
	php     phpversion.Version
	parse   syntax.Options
	assert  bool
	// within tells a dependency file; read loads one.
	within func(path string) bool
	read   func(path string) ([]byte, error)

	mu    sync.Mutex
	files map[string]*vendorFile
	// drops counts the Drops: an answer computed across one, maybe from
	// what it dropped, is computed again. pending holds the keys Drop
	// forgot that no build has settled yet (see Settle), with the Drop that
	// last forgot each: the summaries that consulted them may rest on what
	// was forgotten.
	drops   uint64
	pending map[string]uint64
	// answers memoizes lookups by key: flow asks the same contracts and class
	// metadata for every call.
	answers readmap.Map[string, *vendorAnswer]
}

type vendorAnswer struct {
	summary Summary
	ok      bool
	// reads is what finding the file declaring the key asked the index,
	// and file the file it found, nil for none (when recording).
	reads *index.Reads
	file  *vendorFile
}

type vendorFile struct {
	once      sync.Once
	summaries map[string]Summary
	// reads is what summarizing the file asked the index (when recording).
	reads *index.Reads
}

// NewVendor returns a provider for the dependency files that within accepts,
// read with read and summarized against ix.
func NewVendor(ix *index.Index, parse syntax.Options, assertions bool, within func(string) bool, read func(string) ([]byte, error)) *Vendor {
	return &Vendor{index: ix, php: parse.Version, parse: parse, assert: assertions, within: within, read: read, files: map[string]*vendorFile{}}
}

// Recording returns a provider answering as v, from no answer yet, whose
// answers record what they ask the index (see Drop).
func (v *Vendor) Recording() *Vendor {
	return &Vendor{index: v.index, records: true, php: v.php, parse: v.parse, assert: v.assert, within: v.within, read: v.read, files: map[string]*vendorFile{}}
}

// Records reports whether the answers record what they ask the index.
func (v *Vendor) Records() bool { return v.records }

// Drop forgets, after a declaration change of the index (the caller makes
// it for every change it makes while the provider is in use, or starts a
// new provider), the answers that asked the index a question change
// reaches, and the files whose summaries did: they are answered again from
// the index as it is, and pending until a build settles them (see
// Pending). A provider that does not record forgets every answer.
func (v *Vendor) Drop(change *index.Change) {
	v.mu.Lock()
	defer v.mu.Unlock()
	stale := map[*vendorFile]bool{}
	for path, f := range v.files {
		if !v.records || f.reads.Meets(change) {
			stale[f] = true
			delete(v.files, path)
		}
	}
	keys := v.answers.DeleteFunc(func(_ string, a *vendorAnswer) bool {
		return !v.records || stale[a.file] || a.reads.Meets(change)
	})
	// A lookup in progress, whose reads are not known yet, may rest on what
	// changed: it is computed again.
	v.drops++
	if !v.records {
		return // its builds summarize every file again: none settles them
	}
	for _, key := range keys {
		if v.pending == nil {
			v.pending = map[string]uint64{}
		}
		v.pending[key] = v.drops
	}
}

// Pending returns the keys of the answers Drop forgot that no build settled
// yet, with the Drop that last forgot each: a build sharing the provider may
// hold summaries resting on what they answered before.
func (v *Vendor) Pending() map[string]uint64 {
	if v == nil {
		return nil
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return maps.Clone(v.pending)
}

// Settle records that a build summarized again every file that consulted
// the answers forgotten as pending (from Pending) tells: they are no longer
// pending, but for those a later Drop forgot again.
func (v *Vendor) Settle(pending map[string]uint64) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for key, drop := range pending {
		if v.pending[key] == drop {
			delete(v.pending, key)
		}
	}
}

// String keeps option printing (cache keys) independent of the provider.
func (o Options) String() string { return "{" + strconv.FormatBool(o.Assertions) + "}" }

// lookupTries bounds how many times lookup computes an answer while Drops
// keep landing.
const lookupTries = 3

// maxVendorAnswers bounds the memoized answers. Those naming a dependency
// file are bounded by its declarations, but misses are keyed by whatever
// the code calls: a long editor session typing names would keep each one.
// Past the bound the misses are forgotten, and every answer when that frees
// less than half: they are asked again when needed, from the summaries
// each file keeps.
const maxVendorAnswers = 1 << 16

// lookup answers a folded summary key from the dependency file declaring it.
func (v *Vendor) lookup(key string) (Summary, bool) {
	if answer, ok := v.answers.Load(key); ok {
		return answer.summary, answer.ok
	}
	var answer *vendorAnswer
	for range lookupTries {
		v.mu.Lock()
		drops := v.drops
		v.mu.Unlock()
		answer = v.answer(key)
		v.mu.Lock()
		// An answer computed across a Drop may rest on what changed: it is
		// computed again.
		if drops == v.drops {
			if v.answers.Len() >= maxVendorAnswers {
				v.answers.DeleteFunc(func(_ string, a *vendorAnswer) bool { return a.file == nil })
				if v.answers.Len() >= maxVendorAnswers/2 {
					v.answers.DeleteFunc(func(string, *vendorAnswer) bool { return true })
				}
			}
			v.answers.Store(key, answer)
			v.mu.Unlock()
			return answer.summary, answer.ok
		}
		v.mu.Unlock()
	}
	// Still computed across a Drop: answered, not kept. The Drop left the
	// key pending, so the summaries consulting it are made again.
	return answer.summary, answer.ok
}

// view returns the index the questions recorded into reads ask.
func (v *Vendor) view(reads *index.Reads) *index.Index {
	if !v.records {
		return v.index
	}
	return v.index.Recording(reads)
}

func (v *Vendor) answer(key string) *vendorAnswer {
	// An answer's reads are written before it is stored and read after; a
	// file's may be read by a Drop while it is summarized.
	var reads *index.Reads
	if v.records {
		reads = index.NewReads()
	}
	path := v.declaringFile(v.view(reads), key)
	if path == "" {
		return &vendorAnswer{reads: reads}
	}
	v.mu.Lock()
	f := v.files[path]
	if f == nil {
		f = &vendorFile{}
		if v.records {
			f.reads = index.NewSharedReads()
		}
		v.files[path] = f
	}
	v.mu.Unlock()
	f.once.Do(func() { f.summaries = v.summarize(v.view(f.reads), path) })
	summary, ok := f.summaries[key]
	return &vendorAnswer{summary: summary, ok: ok, reads: reads, file: f}
}

// declaringFile is the dependency file declaring the callable, or the class
// whose metadata the key names, exactly once, as ix tells; "" otherwise.
func (v *Vendor) declaringFile(ix *index.Index, key string) string {
	path := ""
	if class, metadata := strings.CutPrefix(key, sinkClassKey("")); metadata {
		path = v.classFile(ix, class)
	} else if class, method, isMethod := strings.Cut(key, "::"); isMethod {
		if method != "" {
			path = v.classFile(ix, class)
		}
	} else if files := ix.FunctionFiles(key, v.php); len(files) == 1 {
		path = files[0]
	}
	if path == "" || !v.within(path) {
		return ""
	}
	return path
}

func (v *Vendor) classFile(ix *index.Index, name string) string {
	if files := ix.ClassFiles(name, v.php); len(files) == 1 {
		return files[0]
	}
	return ""
}

func (v *Vendor) summarize(ix *index.Index, path string) map[string]Summary {
	src, err := v.read(path)
	if err != nil || len(src) > MaxVendorBytes {
		return nil
	}
	parse := v.parse
	parse.CopyText = true
	tree := syntax.ParseBest(path, src, parse)
	return Extract(tree, ix, v.php, nil, Options{Assertions: v.assert}).Summaries
}
