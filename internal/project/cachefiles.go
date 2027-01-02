package project

import (
	"cmp"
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
	// files, a project keeps besides its largest: that one is the run over
	// most files, the longest to make again.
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
	tidyCache(dir, name)
	return nil
}

// tidyCache deletes from dir the cache files unused for cacheExpiry and the
// slots in excess of the project written belongs to, never written itself.
// The other files of that project stay, whatever their age: the run that
// wrote this one may be about to read them.
func tidyCache(dir, written string) {
	own := cacheFileRE.FindStringSubmatch(written)
	if own == nil {
		return
	}
	entries, _ := os.ReadDir(dir)
	slots := map[string][]os.FileInfo{}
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
		switch {
		case partial || project != own[1]:
			if time.Since(info.ModTime()) > cacheExpiry {
				_ = os.Remove(filepath.Join(dir, entry.Name()))
			}
		case kind == own[2] && (kind == "-flow" || kind == "-findings"):
			slots[kind] = append(slots[kind], info)
		}
	}
	for _, files := range slots {
		largest := slices.MaxFunc(files, func(a, b os.FileInfo) int { return cmp.Compare(a.Size(), b.Size()) })
		slices.SortFunc(files, func(a, b os.FileInfo) int { return b.ModTime().Compare(a.ModTime()) })
		files = slices.DeleteFunc(files, func(f os.FileInfo) bool { return f == largest })
		// The file written and the largest stand beside these.
		for _, f := range files[min(len(files), maxCacheSlots-1):] {
			_ = os.Remove(filepath.Join(dir, f.Name()))
		}
	}
}
