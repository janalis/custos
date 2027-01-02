package project

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/janalis/custos/internal/platform/safeio"
)

// The cache directory holds, for each project and its settings, one file of
// declarations, one flow order and one of known formatted files, and a few
// slots of flow steps and of findings: one per list of analyzed files (and
// rules, for findings), so that a run over one file does not replace what a
// run over the whole project kept.
//
// A file read has its modification time set to now, which makes it the time
// of its last use: a write deletes the files unused for cacheExpiry and the
// slots beyond maxCacheSlots.

const (
	// cacheExpiry is how long a cache file is kept without being used.
	cacheExpiry = 7 * 24 * time.Hour
	// maxCacheSlots is how many flow step files, and how many findings
	// files, a project keeps besides the one of its last large run (see
	// largeSlot), the longest to make again.
	maxCacheSlots = 4
)

// cacheFileRE matches the names of the files the cache writes, and of those
// it wrote before they had slots: the project, the kind and the suffix of a
// file being written. The directory may hold files of others.
var cacheFileRE = regexp.MustCompile(`^((?:symbols|format)-[0-9a-f]{16})(?:-[0-9a-f]{16})?(-flow|-findings|-order)?\.(?:gob|bin)(\.[0-9]+)?$`)

// slotPath names the cache file of kind for the run parts tell apart.
func (c *SymbolCache) slotPath(kind string, parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		fmt.Fprintf(h, "%d\x00%s", len(part), part)
	}
	return strings.TrimSuffix(c.path, ".gob") + "-" + hex.EncodeToString(h.Sum(nil)[:8]) + kind + ".bin"
}

// readCacheFile reads a cache file of at most limit bytes and marks it used.
func readCacheFile(path string, limit int64) ([]byte, error) {
	b, err := safeio.ReadFile(path, limit)
	if err == nil {
		// A cache that cannot be marked is still read.
		now := time.Now()
		_ = os.Chtimes(path, now, now)
	}
	return b, err
}

// writeCacheBytes writes b to path, creating its directory, and tidies the
// directory.
func writeCacheBytes(path string, b []byte) error {
	dir, name := filepath.Split(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Write aside and rename, so a concurrent run reads a whole file.
	tmp, err := os.CreateTemp(dir, name+".*")
	if err != nil {
		return err
	}
	_ = tmp.Close()
	if err = os.WriteFile(tmp.Name(), b, 0o600); err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	entries, _ := os.ReadDir(dir)
	tidyCache(dir, name, entries)
	return nil
}

// tidyCache deletes from dir the cache files among entries unused for
// cacheExpiry and the slots in excess of the project written belongs to,
// never written itself. The files of that project that are not slots of the
// kind written stay, whatever their age: the run that wrote this one may be
// about to read them. Another run may have deleted some entries since.
func tidyCache(dir, written string, entries []os.DirEntry) {
	own := cacheFileRE.FindStringSubmatch(written)
	if own == nil {
		return
	}
	var slots []os.FileInfo
	for _, entry := range entries {
		m := cacheFileRE.FindStringSubmatch(entry.Name())
		if m == nil || !entry.Type().IsRegular() || entry.Name() == written {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue // deleted meanwhile
		}
		project, kind, partial := m[1], m[2], m[3] != ""
		mine := !partial && project == own[1]
		slot := mine && kind == own[2] && (kind == "-flow" || kind == "-findings")
		switch expired := time.Since(info.ModTime()) > cacheExpiry; {
		case expired && (slot || !mine):
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		case slot:
			slots = append(slots, info)
		}
	}
	slices.SortFunc(slots, func(a, b os.FileInfo) int { return b.ModTime().Compare(a.ModTime()) })
	if i := largeSlot(slots); i >= 0 {
		slots = slices.Delete(slots, i, i+1)
	}
	// The file written and the large one stand beside these.
	for _, f := range slots[min(len(slots), maxCacheSlots-1):] {
		_ = os.Remove(filepath.Join(dir, f.Name()))
	}
}

// largeSlot returns the index in slots, last used first, of the one of the
// last large run: the first at least half the size of the largest. The
// largest itself may be of a list of files the project no longer has, which
// no run reads again.
func largeSlot(slots []os.FileInfo) int {
	largest := int64(0)
	for _, f := range slots {
		largest = max(largest, f.Size())
	}
	return slices.IndexFunc(slots, func(f os.FileInfo) bool { return f.Size() >= largest-largest/2 })
}
