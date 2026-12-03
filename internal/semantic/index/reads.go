package index

import (
	"strings"
	"sync"
)

// Reads collects what lookups through a recording view (see Recording) asked
// the index about, as keys a declaration change is matched against (see
// Change): the class-likes, functions and constants they named, and the
// questions spanning the index. A class key stands for the class and every
// class-like it inherits from, which lookups read without naming them; the
// change of a class therefore reaches the keys of its descendants too.
type Reads struct {
	// mu guards keys when the reads are shared (see NewSharedReads).
	mu   *sync.Mutex
	keys map[ReadKey]struct{}
	// unknown is set when what was asked is not known: every change meets
	// the reads.
	unknown bool
}

// ReadKey is a read: a kind and a folded name.
type ReadKey struct {
	Kind byte
	Name string
}

// Kinds of read keys.
const (
	readClass    = 'c'
	readFunction = 'f'
	readConstant = 'k'
	// readExtending is a question about the classes extending a class.
	readExtending = 'd'
	// readSelfOut is a question about the classes declaring a method with a
	// documented receiver type after the call.
	readSelfOut = 's'
	// readGlobals is the question about the global variables any file binds.
	readGlobals = 'g'
	// readClassPresence and readFunctionPresence are questions about where
	// a class-like or a function is declared (see ClassFiles).
	readClassPresence    = 'p'
	readFunctionPresence = 'q'
)

// NewReads returns empty reads for one goroutine.
func NewReads() *Reads { return &Reads{keys: map[ReadKey]struct{}{}} }

// NewSharedReads returns empty reads that lookups on several goroutines
// record into.
func NewSharedReads() *Reads { return &Reads{mu: &sync.Mutex{}, keys: map[ReadKey]struct{}{}} }

// UnknownReads returns reads every change meets: what was asked is not
// known. They are shared and never change.
func UnknownReads() *Reads { return unknownReads }

var unknownReads = &Reads{keys: map[ReadKey]struct{}{}, unknown: true}

// Recording returns a handle on ix whose lookups record into r; nil r
// records nothing.
func (ix *Index) Recording(r *Reads) *Index {
	if ix == nil {
		return nil
	}
	return &Index{store: ix.store, rec: r}
}

func (r *Reads) add(kind byte, name string) {
	k := ReadKey{kind, name}
	if r.mu != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
	}
	r.keys[k] = struct{}{}
}

// Keys returns the keys recorded, in no order.
func (r *Reads) Keys() []ReadKey {
	if r.mu != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
	}
	out := make([]ReadKey, 0, len(r.keys))
	for k := range r.keys {
		out = append(out, k)
	}
	return out
}

// Meets reports whether r recorded a key c holds.
func (r *Reads) Meets(c *Change) bool {
	if r == nil {
		return false
	}
	if r.unknown {
		return true
	}
	if r.mu != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
	}
	if c.all {
		return len(r.keys) > 0
	}
	// A change holds a few keys, reads many: the smaller side is walked.
	if len(c.keys) < len(r.keys) {
		for k := range c.keys {
			if _, ok := r.keys[k]; ok {
				return true
			}
		}
		return false
	}
	for k := range r.keys {
		if c.Holds(k) {
			return true
		}
	}
	return false
}

// Union returns reads holding the keys of a and b (either nil), a new one
// when both hold keys: neither changes.
func Union(a, b *Reads) *Reads {
	switch {
	case a == nil || a.Len() == 0 && !a.unknown:
		return b
	case b == nil || b.Len() == 0 && !b.unknown:
		return a
	}
	out := NewReads()
	out.unknown = a.unknown || b.unknown
	for _, r := range []*Reads{a, b} {
		for _, k := range r.Keys() {
			out.keys[k] = struct{}{}
		}
	}
	return out
}

// Len returns the number of keys recorded.
func (r *Reads) Len() int {
	if r.mu != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
	}
	return len(r.keys)
}

// readClass records the class-like fqn names.
func (ix *Index) readClass(fqn string) {
	if ix.rec != nil {
		ix.rec.add(readClass, key(fqn))
	}
}

func (ix *Index) readFunction(fqn string) {
	if ix.rec != nil {
		ix.rec.add(readFunction, key(fqn))
	}
}

func (ix *Index) readConstant(fqn string) {
	if ix.rec != nil {
		ix.rec.add(readConstant, constantKey(fqn))
	}
}

// constantKey folds a constant FQN as reads and changes compare it: case
// apart, which only makes more of them match.
func constantKey(fqn string) string { return strings.ToLower(strings.TrimPrefix(fqn, `\`)) }

func (ix *Index) readOther(kind byte, name string) {
	if ix.rec != nil {
		ix.rec.add(kind, name)
	}
}
