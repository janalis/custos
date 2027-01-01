package project

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project/config"
)

// Discovery of a captured root's inputs, confined to the root.

// listing is one deterministic walk of the project and vendor inputs.
type listing struct {
	own, selected, php, vendor []string
	stats                      map[string]FileStat
	skipped                    []string
	skippedCount               int
	// links counts the skipped symlinks that hide no more than unseen
	// holds: those outside the vendor directory, but for one to a PHP file
	// that is not listed.
	links int
	// unseen is what the walks left out below the paths they scanned (see
	// Skipped), for the index world.
	unseen Skipped
}

// found is what scanning one directory produced, in listing order.
type found struct {
	names  []string
	infos  []fs.FileInfo
	dirs   []string
	links  []string
	pruned []string
	err    error
}

// splitLevels is the depth at which a walk stops listing single directories
// and descends into whole subtrees.
const splitLevels = 2

func (l *listing) skip(name, reason string) {
	l.skippedCount++
	if len(l.skipped) < maxSkipped {
		l.skipped = append(l.skipped, name+" ("+reason+")")
	}
}

// discover lists inputs without reading them. Symlinks are never followed:
// one that is itself to be analyzed is an error; any other that may hold
// declarations is skipped, which the listing records.
func discover(ctx context.Context, root *os.Root, cfg *config.Config, patterns []string, vendor string, paths []string) (*listing, error) {
	if len(paths) == 0 {
		paths = cfg.Paths
	}
	l := &listing{stats: map[string]FileStat{}}
	packageToSkip := path.Join(vendor, "janalis/custos")
	own, selected, php := map[string]bool{}, map[string]bool{}, map[string]bool{}
	links := map[string]bool{} // skipped ones of the project, which walks may share
	var targets []string       // of the links to a PHP file
	vendorBytes := int64(0)
	walk := func(base string, symbolsOnly bool) error {
		base = path.Clean(filepath.ToSlash(base))
		if base != "." && !fs.ValidPath(base) {
			return fmt.Errorf("invalid relative path")
		}
		inVendor := symbolsOnly && base == vendor
		scanned := base
		file := func(name string, info fs.FileInfo) {
			// A file named itself is PHP whatever its name (bin/console), as
			// on the command line.
			isPHP := strings.HasSuffix(name, ".php") || name == scanned && !inVendor && phpSource(name, patterns)
			match := isPHP
			if !symbolsOnly {
				match = match || matchesAny(path.Base(name), patterns)
			}
			if !match {
				if loadable(name) {
					l.unseen.Files = append(l.unseen.Files, name)
				}
				return
			}
			if inVendor {
				if info.Size() > syntax.MaxFileSize {
					l.skip(name, "too large")
					return
				}
				vendorBytes += info.Size()
				l.vendor = append(l.vendor, name)
			} else {
				own[name] = true
				if isPHP {
					php[name] = true
				}
				// Declaration files below a scanned path are indexed, not
				// analyzed (see declarationOnly).
				if !symbolsOnly && (name == scanned || !declarationOnly(path.Base(name))) {
					selected[name] = true
				}
			}
			l.stats[name] = FileStat{Size: info.Size(), ModTime: info.ModTime().UnixNano()}
		}
		// Each directory is opened once and its entries are reached by a
		// single path component, which keeps confined traversal cheap.
		scan := func(base string, recurse bool) *found {
			f := &found{}
			var visit func(parent *os.Root, entry, name string) error
			visit = func(parent *os.Root, entry, name string) error {
				dir, err := parent.OpenRoot(entry)
				if err != nil {
					return err
				}
				defer dir.Close()
				entries, err := fs.ReadDir(dir.FS(), ".")
				for _, d := range entries {
					child := path.Join(name, d.Name())
					if child == packageToSkip && d.IsDir() {
						f.pruned = append(f.pruned, child)
					}
					if child == packageToSkip || child == vendor {
						continue
					}
					if d.Type()&os.ModeSymlink != 0 {
						target, err := root.Stat(child) // fails for one leading out of the root
						isFile := err == nil && !target.IsDir()
						switch {
						case inVendor:
							f.links = append(f.links, child)
						case !symbolsOnly && (strings.HasSuffix(child, ".php") || matchesAny(d.Name(), patterns)):
							return fmt.Errorf("symlink input is not supported: %s", child)
						case isFile && !loadable(child): // declares nothing
						case !isFile && (excluded(cfg.Exclude, strings.TrimPrefix(child, scanned+"/")) || hidden(d.Name())):
							f.pruned = append(f.pruned, child)
						default:
							f.links = append(f.links, child)
						}
						continue
					}
					if !d.IsDir() {
						// A file removed since the listing is simply not an input.
						if info, err := d.Info(); err == nil {
							f.names, f.infos = append(f.names, child), append(f.infos, info)
						}
						continue
					}
					if inVendor && (d.Name() == "tests" || d.Name() == "Tests" || d.Name() == "test") || excluded(cfg.Exclude, strings.TrimPrefix(child, scanned+"/")) || hidden(d.Name()) {
						f.pruned = append(f.pruned, child)
						continue
					}
					if !recurse {
						f.dirs = append(f.dirs, child)
						continue
					}
					if err := visit(dir, d.Name(), child); err != nil {
						return err
					}
				}
				return err
			}
			f.err = visit(root, base, base)
			return f
		}
		// The top levels are listed one directory at a time so that the
		// subtrees below them can be walked in parallel; results are merged
		// in listing order.
		tree := func() error {
			dirs := []string{base}
			for level := 0; len(dirs) > 0; level++ {
				out := make([]*found, len(dirs))
				if err := Each(ctx, len(dirs), func(i int) { out[i] = scan(dirs[i], level == splitLevels) }); err != nil {
					return err
				}
				dirs = nil
				for _, f := range out {
					if f.err != nil {
						return f.err
					}
					for i, name := range f.names {
						file(name, f.infos[i])
					}
					l.unseen.Dirs = append(l.unseen.Dirs, f.pruned...)
					for _, name := range f.links {
						if links[name] {
							continue
						}
						links[name] = true
						l.skip(name, "symlink")
						// A walk of a requested path may lie below vendor too.
						if strings.HasPrefix(name, vendor+"/") {
							continue
						}
						if strings.HasSuffix(name, ".php") {
							if to, ok := linkedFile(root, name); ok {
								targets = append(targets, to)
							}
						}
						// What it leads to may be a directory or, by its name, a
						// file Composer loads.
						l.links++
						l.unseen.Dirs = append(l.unseen.Dirs, name)
						if loadable(name) {
							l.unseen.Files = append(l.unseen.Files, name)
						}
					}
					dirs = append(dirs, f.dirs...)
				}
			}
			return nil
		}
		info, err := root.Lstat(base)
		switch {
		case os.IsNotExist(err):
			return fmt.Errorf("path not found: %s", base)
		case err != nil:
			return err
		case info.Mode()&os.ModeSymlink != 0:
			return fmt.Errorf("symlink input is not supported: %s", base)
		case !info.IsDir():
			file(base, info)
			return nil
		}
		return tree()
	}
	for _, p := range paths {
		if err := walk(p, false); err != nil {
			return nil, err
		}
	}
	for _, p := range cfg.Paths {
		if err := walk(p, true); err != nil {
			return nil, err
		}
	}
	if _, err := root.Stat(vendor); err == nil {
		if err := walk(vendor, true); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if len(l.vendor) > maxVendorFiles || vendorBytes > maxVendorBytes {
		return nil, fmt.Errorf("vendor input budget exceeded: %d files, %d MiB (limits %d files, %d MiB)", len(l.vendor), vendorBytes>>20, maxVendorFiles, maxVendorBytes>>20)
	}
	l.own, l.selected, l.php = sorted(own), sorted(selected), sorted(php)
	sort.Strings(l.vendor)
	// Any code may require a link to a PHP file: a target left out may
	// declare any name.
	for _, to := range targets {
		if _, listed := slices.BinarySearch(l.vendor, to); !own[to] && !listed {
			l.links--
		}
	}
	return l, nil
}

// maxLinks bounds the symlinks followed from one name, as systems do.
const maxLinks = 40

// linkedFile returns the file the symlink name leads to, relative to root,
// and false when it leads to none. The file is "" when it lies, or may lie,
// outside root: such a target is never looked at, as a path outside may be
// on a file system that does not answer.
func linkedFile(root *os.Root, name string) (string, bool) {
	at, left := "", strings.Split(name, "/")
	for links := 0; len(left) > 0; {
		part := left[0]
		left = left[1:]
		switch part {
		case "", ".":
			continue
		case "..":
			if at == "" {
				return "", true
			}
			if at = path.Dir(at); at == "." {
				at = ""
			}
			continue
		}
		next := path.Join(at, part)
		info, err := root.Lstat(next)
		if err != nil {
			return "", false
		}
		if info.Mode()&os.ModeSymlink == 0 {
			at = next
			continue
		}
		to, err := root.Readlink(next)
		if links++; err != nil || links > maxLinks {
			return "", false
		}
		// Windows also has targets relative to a drive: `\dir`, `C:dir`.
		if filepath.IsAbs(to) || filepath.VolumeName(to) != "" || strings.HasPrefix(filepath.ToSlash(to), "/") {
			// Rel drops a `..` that may follow a link, and fails between two
			// Windows drives.
			rel, err := filepath.Rel(root.Name(), to)
			if err != nil || !filepath.IsLocal(rel) || slices.Contains(strings.Split(filepath.ToSlash(to), "/"), "..") {
				return "", true
			}
			to = rel
			at = ""
		}
		left = append(strings.Split(filepath.ToSlash(to), "/"), left...)
	}
	info, err := root.Lstat(cmp.Or(at, "."))
	return at, err == nil && info.Mode().IsRegular()
}

// excluded reports whether rel, a slash-separated directory path below a
// scanned path, ends in one of the exclude entries: a directory name or a
// path of several names, both matched at any depth (a nested application's
// var/cache too). An entry may be spelled `./name` or `name/`.
func excluded(patterns []string, rel string) bool {
	for _, ex := range patterns {
		ex = path.Clean(filepath.ToSlash(ex))
		if rel == ex || strings.HasSuffix(rel, "/"+ex) {
			return true
		}
	}
	return false
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
