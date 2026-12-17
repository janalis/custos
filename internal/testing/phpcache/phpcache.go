// Package phpcache keeps, between test runs, the results of running a PHP
// binary on test inputs. Tests that check the lexer, the parser or a rule
// against real PHP start one process per case (about 0.1 s each); the
// answer depends only on the exact PHP build and the input, so a rerun
// reads it from the module's ignored .cache directory instead.
package phpcache

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
)

// Version is the full version of the PHP binary at bin (PHP_VERSION plus
// its thread safety and debug build flags), "" when it does not run.
func Version(bin string) string {
	if v, ok := versions.Load(bin); ok {
		return v.(string)
	}
	out, err := exec.Command(bin, "-n", "-r", `echo PHP_VERSION, PHP_ZTS ? "-zts" : "", PHP_DEBUG ? "-debug" : "";`).Output()
	if err != nil {
		out = nil
	}
	versions.Store(bin, string(out))
	return string(out)
}

var versions sync.Map // binary path -> Version

// dir is where results are kept: .cache/php-results under the module
// root, "" outside a module (nothing is then kept).
var dir = func() string {
	wd, _ := os.Getwd()
	return cacheIn(wd)
}()

// cacheIn is the results directory of the module holding start, "" when
// no directory above it holds a go.mod.
func cacheIn(start string) string {
	for d := start; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return filepath.Join(d, ".cache", "php-results")
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// Do returns the result compute gives for the PHP binary at bin on the
// given parts of the input, read from the cache when a run already
// computed it; compute must depend on nothing else. Nothing is kept when
// the binary does not run or the cache cannot be written.
func Do(bin string, parts []string, compute func() []byte) []byte {
	path := entry(Version(bin), parts)
	if out, err := os.ReadFile(path); path != "" && err == nil {
		return out
	}
	out := compute()
	store(path, out)
	return out
}

// Run is exec.Command(bin, args...).CombinedOutput() for a PHP script
// whose output depends only on the binary, its configuration and args (a
// seeded mt_rand is fine; time and unseeded randomness are not). A run
// that succeeds is kept; one that fails runs again next time.
func Run(bin string, args ...string) ([]byte, error) {
	setup := Version(bin)
	if setup != "" && !slices.Contains(args, "-n") {
		// Without -n, php.ini and the extensions it loads decide too.
		setup += "\x00" + config(bin)
	}
	path := entry(setup, args)
	if out, err := os.ReadFile(path); path != "" && err == nil {
		return out, nil
	}
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err == nil {
		store(path, out)
	}
	return out, err
}

// config names the configuration files PHP reads at bin and the
// extensions they load.
func config(bin string) string {
	if v, ok := configs.Load(bin); ok {
		return v.(string)
	}
	out, _ := exec.Command(bin, "-r", `echo php_ini_loaded_file(), "|", php_ini_scanned_files(), "|", implode(",", get_loaded_extensions());`).Output()
	configs.Store(bin, string(out))
	return string(out)
}

var configs sync.Map // binary path -> config

// entry is the cache file of parts under setup, "" when nothing is kept:
// the binary does not run or there is no cache directory.
func entry(setup string, parts []string) string {
	if setup == "" || dir == "" {
		return ""
	}
	h := sha256.New()
	for _, p := range append([]string{setup}, parts...) {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return filepath.Join(dir, hex.EncodeToString(h.Sum(nil)))
}

// store keeps out at path, written whole then renamed so that a parallel
// reader never sees a part.
func store(path string, out []byte) {
	if path == "" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	tmp := path + ".tmp-" + rand.Text()
	if os.WriteFile(tmp, out, 0o644) == nil {
		_ = os.Rename(tmp, path)
	}
}
