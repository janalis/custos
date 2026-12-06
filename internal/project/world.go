package project

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/stubs"
)

// ComposerWorld derives what the index knows of the project's world (see
// index.World) from Composer's metadata under root. scope lists the project
// directories whose PHP files are indexed, indexed the files of the index
// and skipped what the walks and the indexing left out (paths absolute or
// relative to the working directory).
func ComposerWorld(root string, scope, indexed []string, skipped Skipped, ix *index.Index) index.World {
	// Abs fails only when the working directory is gone; Rel then fails
	// for every path and the world stays incomplete.
	absRoot, _ := filepath.Abs(root)
	rel := func(paths []string) []string {
		out := make([]string, 0, len(paths))
		for _, p := range paths {
			abs, _ := filepath.Abs(p)
			if r, err := filepath.Rel(absRoot, abs); err == nil {
				out = append(out, filepath.ToSlash(r))
			}
		}
		return out
	}
	read := func(name string) ([]byte, error) {
		return safeio.ReadFile(filepath.Join(absRoot, filepath.FromSlash(name)), 4*config.MaxFileSize)
	}
	// The world names files relative to root; the index keys them as
	// indexed.
	relIndexed := make([]string, 0, len(indexed))
	keys := make(map[string]string, len(indexed))
	for _, p := range indexed {
		abs, _ := filepath.Abs(p)
		if r, err := filepath.Rel(absRoot, abs); err == nil {
			r = filepath.ToSlash(r)
			relIndexed = append(relIndexed, r)
			keys[r] = p
		}
	}
	symbols := func(name string) *index.FileSymbols { return ix.Symbols(keys[name]) }
	w := composerWorld(read, symbols, ix.LoaderFacts, rel(scope), relIndexed, Skipped{Dirs: rel(skipped.Dirs), Files: rel(skipped.Files)})
	// Absolute like the other fields' base: index paths may be written
	// either way (see index.World.Dependency).
	w.Vendor = filepath.Join(absRoot, vendorDir(root))
	// Relative index paths are resolved once against it, not with a
	// getwd per question.
	w.WorkDir, _ = os.Getwd()
	return w
}

// WorldInputs returns the files ComposerWorld reads under root:
// composer.json, and the installed.json of the vendor directory it
// configures.
func WorldInputs(root string) (composer, installed string) {
	return filepath.Join(root, "composer.json"), filepath.Join(root, vendorDir(root), "composer", "installed.json")
}

// composerWorldKeys are the composer.json keys ComposerWorld reads.
var composerWorldKeys = []string{"autoload", "autoload-dev", "require", "require-dev", "suggest"}

// ComposerWorldKey summarizes the part of root's composer.json that
// ComposerWorld reads (autoload, requirements, suggestions, vendor
// directory): two files with the same key give the same world. An
// unreadable file gives "", one that is not JSON its whole text.
func ComposerWorldKey(root string) string {
	b, err := safeio.ReadFile(filepath.Join(root, "composer.json"), 4*config.MaxFileSize)
	if err != nil {
		return ""
	}
	var all map[string]any
	if json.Unmarshal(b, &all) != nil {
		return "invalid:" + string(b)
	}
	picked := map[string]any{"vendor-dir": vendorDirBytes(b)}
	for _, k := range composerWorldKeys {
		picked[k] = all[k]
	}
	// Maps marshal with sorted keys: the key ignores formatting and order.
	out, _ := json.Marshal(picked)
	return string(out)
}

// InstalledStamp summarizes the vendor directory's installed.json under
// root as ComposerWorld reads it: a hash of its content (a size and a time
// miss a vendor folder swapped with its times kept, or one rewritten in a
// second), read within the same bounds; "" without one, or unreadable (not
// a regular file, too large) as the world takes it.
func InstalledStamp(root string) string {
	_, installed := WorldInputs(root)
	data, err := safeio.ReadFile(installed, 4*config.MaxFileSize)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// composerManifest is the part of composer.json and of an installed
// package's entry the world needs.
type composerManifest struct {
	Name        string            `json:"name"`
	Require     map[string]string `json:"require"`
	RequireDev  map[string]string `json:"require-dev"`
	Replace     map[string]string `json:"replace"`
	Provide     map[string]string `json:"provide"`
	Suggest     map[string]string `json:"suggest"`
	Autoload    composerAutoload  `json:"autoload"`
	AutoloadDev composerAutoload  `json:"autoload-dev"`
	InstallPath string            `json:"install-path"`
}

type composerAutoload struct {
	PSR4     map[string]json.RawMessage `json:"psr-4"`
	PSR0     map[string]json.RawMessage `json:"psr-0"`
	Classmap []string                   `json:"classmap"`
	Files    []string                   `json:"files"`
}

func (a composerAutoload) empty() bool {
	return len(a.PSR4)+len(a.PSR0)+len(a.Classmap)+len(a.Files) == 0
}

// dirs returns the directories (or files) of an autoload mapping value,
// which Composer accepts as one string or a list.
func dirs(raw json.RawMessage) []string {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return []string{one}
	}
	var many []string
	_ = json.Unmarshal(raw, &many)
	return many
}

// composerWorld is ComposerWorld on paths relative to the project root
// (slash-separated); read reads a file by such a path.
//
// The world is complete when composer.json and the installed.json Composer
// writes into the vendor directory exist, every package the project
// requires, development ones included, is installed (or replaced or
// provided by an installed one), every installed package that autoloads
// code has indexed files, every package the project suggests is
// installed, every classmap entry of the project and of the packages was
// walked whole and every files entry was indexed. Without the development
// packages, production code may still name them (tool extensions, optional
// integrations), so the world is not complete. PSR-4 and PSR-0 prefixes
// whose directories are out of scope, or lie in a directory the walks
// skipped, are blind; below a PSR-4 directory, so are the namespaces a
// skipped directory maps, sub-namespaces included, and, exactly, those of
// the directories holding files the walks or the indexing left out.
func composerWorld(read func(string) ([]byte, error), symbols func(string) *index.FileSymbols, loader func(string) *index.Loader, scope, indexed []string, skipped Skipped) index.World {
	b, err := read("composer.json")
	if err != nil {
		return index.World{}
	}
	var root composerManifest
	if json.Unmarshal(b, &root) != nil {
		return index.World{}
	}
	vendor := vendorDirBytes(b)
	b, err = read(path.Join(vendor, "composer", "installed.json"))
	if err != nil {
		return index.World{}
	}
	packages, ok := installedPackages(b)
	if !ok {
		return index.World{}
	}
	installed := map[string]bool{}
	for _, p := range packages {
		installed[strings.ToLower(p.Name)] = true
		for name := range p.Replace {
			installed[strings.ToLower(name)] = true
		}
		for name := range p.Provide {
			installed[strings.ToLower(name)] = true
		}
	}
	// Code may name a package the project only suggests.
	for _, require := range []map[string]string{root.Require, root.RequireDev, root.Suggest} {
		for name := range require {
			// Platform requirements (php, ext-*, lib-*, composer-*) have no
			// vendor name.
			if strings.Contains(name, "/") && !installed[strings.ToLower(name)] {
				return index.World{}
			}
		}
	}
	// An extension the stubs lack may declare any name.
	platform := []map[string]string{root.Require, root.RequireDev, root.Suggest}
	for _, p := range packages {
		platform = append(platform, p.Require)
	}
	required := map[string]bool{}
	for _, require := range platform {
		for name := range require {
			ext, ok := strings.CutPrefix(strings.ToLower(name), "ext-")
			if !ok {
				continue
			}
			ext = stubExtension(ext)
			if ext != "mysqlnd" && !stubs.Extensions()[ext] {
				return index.World{}
			}
			required[ext] = true
		}
	}
	files := map[string]bool{}
	for _, f := range indexed {
		for d := path.Dir(f); d != "." && d != "/" && !files[d]; d = path.Dir(d) {
			files[d] = true
		}
	}
	g := newGaps(indexed, skipped, vendor)
	w := index.World{Complete: true, Extensions: required}
	inScope := func(p string) bool {
		for _, s := range scope {
			s = path.Clean(s)
			if s == "." || p == s || strings.HasPrefix(p, s+"/") {
				return true
			}
		}
		return false
	}
	// autoload adds the blind prefixes of a, whose paths are relative to
	// dir, and reports whether the world stays complete. For the project's
	// own configuration (own), out of scope counts as skipped.
	autoload := func(a composerAutoload, dir string, own bool) bool {
		for _, psr4 := range []bool{true, false} {
			mapping := a.PSR4
			if !psr4 {
				mapping = a.PSR0
			}
			for prefix, raw := range mapping {
				for _, d := range dirs(raw) {
					d = path.Join(dir, d)
					var blind, exact []string
					if own && !inScope(d) || g.within(d) {
						blind = []string{""}
					} else {
						blind, exact = g.psr(d)
					}
					if len(blind)+len(exact) == 0 {
						continue
					}
					// A fallback directory or a PSR-0 prefix of class names
					// may hold any name.
					if prefix == "" || !strings.HasSuffix(prefix, `\`) {
						return false
					}
					if !psr4 {
						// PSR-0 maps underscores to directories too.
						blind, exact = []string{""}, nil
					}
					for _, sub := range blind {
						w.Blind = append(w.Blind, strings.ToLower(prefix+sub))
					}
					for _, sub := range exact {
						w.BlindExact = append(w.BlindExact, strings.ToLower(prefix+sub))
					}
				}
			}
		}
		for _, p := range a.Classmap {
			p = path.Join(dir, p)
			if own && !inScope(p) || g.within(p) || g.holds(p) {
				return false
			}
		}
		for _, p := range a.Files {
			// Only what was indexed (and read) can be seen.
			if p = path.Join(dir, p); !g.indexed[p] || g.file[p] {
				return false
			}
			// A package's file registering an autoloader loads classes from
			// where the index does not look (PHPStan's from its phar,
			// Rector's from its own vendor directory): the class name
			// prefixes its callbacks test, wherever they are declared, and
			// the namespace it registers in are unseen, and when a callback
			// names a phar, it hosts the code written for it. A global
			// autoloader hides no other name: it would hide every one.
			if own {
				continue
			}
			fs := symbols(p)
			if fs == nil {
				continue
			}
			w.AutoloadedClasses = append(w.AutoloadedClasses, fs.AutoloadPrefixes...)
			phar := fs.Phar
			for _, k := range fs.AutoloadCallbacks {
				if l := loader(k); l != nil {
					w.AutoloadedClasses = append(w.AutoloadedClasses, l.Prefixes...)
					phar = phar || l.Phar
				}
			}
			for _, ns := range fs.Autoloaders {
				if ns == "" {
					continue
				}
				w.AutoloadedClasses = append(w.AutoloadedClasses, ns)
				if phar {
					w.Hosts = append(w.Hosts, ns)
				}
			}
		}
		return true
	}
	// The project's own autoload configuration.
	for _, a := range []composerAutoload{root.Autoload, root.AutoloadDev} {
		if !autoload(a, ".", true) {
			return index.World{}
		}
	}
	// Installed packages: each that autoloads code must have been indexed.
	for _, p := range packages {
		if p.Autoload.empty() {
			continue
		}
		dir := p.dir(vendor)
		if !files[dir] || !autoload(p.Autoload, dir, false) {
			return index.World{}
		}
	}
	return w
}

// installedPackages decodes Composer's installed.json: the packages list
// of Composer 2, or the bare list of Composer 1.
func installedPackages(b []byte) ([]composerManifest, bool) {
	var v2 struct {
		Packages []composerManifest `json:"packages"`
	}
	if json.Unmarshal(b, &v2) == nil && v2.Packages != nil {
		return v2.Packages, true
	}
	var packages []composerManifest
	return packages, json.Unmarshal(b, &packages) == nil
}

// dir is where a package is installed, relative to the project root.
func (p composerManifest) dir(vendor string) string {
	if p.InstallPath != "" {
		return path.Join(vendor, "composer", p.InstallPath)
	}
	return path.Join(vendor, p.Name)
}

// stubExtension names the extension a Composer platform requirement names
// (lower case, after `ext-`) as the stubs do: PDO drivers belong to PDO.
// mysqlnd, which declares nothing of its own, keeps its name.
func stubExtension(name string) string {
	switch {
	case strings.HasPrefix(name, "pdo_"):
		return "pdo"
	case name == "opcache":
		return "zend-opcache"
	}
	return strings.ReplaceAll(name, " ", "-")
}

// gaps answers where the walks for the index left something out (paths
// relative to the project root, slash-separated and clean).
type gaps struct {
	indexed, dir, file map[string]bool
	// dirs and files list the skipped directories and files, sorted.
	dirs, files []string
	// vendor is the vendor directory, which its own walk reads.
	vendor string
}

func newGaps(indexed []string, skipped Skipped, vendor string) *gaps {
	g := &gaps{indexed: map[string]bool{}, dir: map[string]bool{}, file: map[string]bool{}, vendor: path.Clean(filepath.ToSlash(vendor))}
	for _, f := range indexed {
		g.indexed[path.Clean(f)] = true
	}
	for _, d := range skipped.Dirs {
		d = path.Clean(d)
		g.dir[d] = true
		g.dirs = append(g.dirs, d)
	}
	for _, f := range skipped.Files {
		f = path.Clean(f)
		g.file[f] = true
		g.files = append(g.files, f)
	}
	sort.Strings(g.dirs)
	sort.Strings(g.files)
	return g
}

// within reports whether p (clean) is, or lies in, a skipped directory. A
// directory skipped by the project walk that holds the vendor directory
// (vendor-dir lib/vendor, lib excluded) does not count for vendor paths:
// the vendor walk reads them.
func (g *gaps) within(p string) bool {
	inVendor := p == g.vendor || strings.HasPrefix(p, g.vendor+"/")
	for {
		if g.dir[p] && !(inVendor && strings.HasPrefix(g.vendor, p+"/")) {
			return true
		}
		parent := path.Dir(p)
		if parent == p || p == "." {
			return false
		}
		p = parent
	}
}

// under returns the skipped directories and files strictly below p
// (clean), and the prefix their paths share.
func (g *gaps) under(p string) (dirs, files []string, prefix string) {
	prefix = p + "/"
	if p == "." {
		prefix = ""
	}
	span := func(list []string) []string {
		i := sort.SearchStrings(list, prefix)
		j := i
		for j < len(list) && strings.HasPrefix(list[j], prefix) {
			j++
		}
		return list[i:j]
	}
	return span(g.dirs), span(g.files), prefix
}

// holds reports whether the classmap entry p (clean) is, or holds, a
// skipped file or directory.
func (g *gaps) holds(p string) bool {
	dirs, files, _ := g.under(p)
	return g.file[p] || len(dirs)+len(files) > 0
}

// psr returns, relative to the namespace a PSR directory p (clean) maps,
// the namespaces (backslash-separated, ending in one, empty for that
// namespace itself) of what the walks left out below it: as prefixes,
// those of skipped directories, sub-namespaces included; as exact
// namespaces, those of the directories of skipped files a PSR autoloader
// can load (*.php or *.hh named after a class), which may declare more
// than that class in their namespace.
func (g *gaps) psr(p string) (prefixes, exact []string) {
	dirs, files, prefix := g.under(p)
	seen := map[string]bool{}
	add := func(list []string, rel string, kind string) []string {
		ns := ""
		if rel != "." {
			ns = strings.ReplaceAll(rel, "/", `\`) + `\`
		}
		if !seen[kind+ns] {
			seen[kind+ns] = true
			list = append(list, ns)
		}
		return list
	}
	for _, d := range dirs {
		prefixes = add(prefixes, strings.TrimPrefix(d, prefix), "d")
	}
	for _, f := range files {
		ext := path.Ext(f)
		name := strings.TrimSuffix(f, ext)
		if (ext == ".php" || ext == ".hh") && !strings.Contains(path.Base(name), ".") {
			exact = add(exact, path.Dir(strings.TrimPrefix(f, prefix)), "f")
		}
	}
	return prefixes, exact
}
