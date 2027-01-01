package project

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/project/baseline"
	"github.com/janalis/custos/internal/project/config"
	"github.com/janalis/custos/internal/semantic/index"
	"github.com/janalis/custos/internal/semantic/infer"
	"github.com/janalis/custos/internal/semantic/stubs"
)

// Snapshot is immutable after construction. Its input manifest covers every
// configuration and semantic source read. Project inputs are retained in
// Sources; vendor files contribute declarations and a hash only.
type Snapshot struct {
	Engine  *analysis.Engine
	Index   *index.Index
	Sources map[string][]byte
	// Hashes is the manifest of retained inputs plus one VendorDigest entry.
	Hashes map[string]string
	// VendorHashes and Stats describe individual files for change detection.
	VendorHashes map[string]string
	Stats        map[string]FileStat
	Files        []string
	OwnFiles     []string
	// editorConfigs are the .editorconfig names the format settings of
	// Files read for the format rules (see followEditorConfigs), hashed in
	// Hashes.
	editorConfigs []string
	Vendor        []string
	// Skipped lists the first entries left out of semantic indexing
	// (symlinks, oversized or unparsable vendor files); SkippedCount counts
	// them all.
	Skipped      []string
	SkippedCount int
	Symbols      []*index.FileSymbols
	Results      []diagnostic.FileResult
	Config       *config.Config
	// Baseline is the captured baseline's key in Sources, "" without one.
	Baseline string
	// Recorded is that baseline once analyzed (see AnalyzeSnapshot), its
	// entries naming files relative to its directory; nil without one.
	Recorded *baseline.Baseline
	// Paths are the requested inputs; empty selects the configured paths.
	Paths    []string
	Captured time.Time
	// Complexity selects the Complexity rules and callable estimates (see
	// WithComplexity).
	Complexity bool

	// complexityScope is the project view the Complexity rules and
	// Estimates read, nil when neither does.
	complexityScope *ComplexityScope

	root          *os.Root
	cache         *VendorCache
	vendorSymbols map[string]*index.FileSymbols
	// installed is Composer's vendor/composer/installed.json at capture
	// (nil when absent), read for the index world (see composerWorld). It
	// changes only with the installed packages, which VendorDigest covers.
	installed []byte
	// unseen is what the capture walks left out (see Skipped); links counts
	// those of the SkippedCount that hide no more than it holds.
	unseen Skipped
	links  int
}

// FileStat is the cheap identity of an input between two hash checks.
type FileStat struct {
	Size    int64
	ModTime int64
}

// VendorCache carries vendor hashes and declarations between snapshots of one
// root, so an unchanged dependency is neither read nor parsed again. It is not
// safe for concurrent snapshots.
type VendorCache struct {
	parse string
	files map[string]vendorEntry
}

type vendorEntry struct {
	stat    FileStat
	hash    string
	settled bool
	symbols *index.FileSymbols
}

const (
	MaxSnapshotBytes = 64 << 20
	MaxSnapshotFiles = 10000
	// VendorDigest is the Hashes key summarizing every vendor file hash.
	VendorDigest = "@vendor"
	maxSkipped   = 20
	// A file modified this close to its capture may change again without a
	// visible size or timestamp difference, so its stat is never trusted.
	racyWindow = 2 * time.Second
)

// Vendor files are read and hashed but not retained; tests lower the bounds.
var (
	maxVendorFiles       = 100000
	maxVendorBytes int64 = 1 << 30
)

// configInputs are the files the configuration reads (composer.json among
// them), and composer.lock.
var configInputs = slices.Concat([]string{config.FileName, "composer.lock"}, config.VersionFiles, config.ToolFiles)

// followEditorConfigs records the .editorconfig names above files not
// recorded yet (see editorConfigs) with their hashes, when the format rules
// read them: the analysis reads them again. One unreadable (too large)
// leaves the files below unformatted; recorded as such, its fix makes the
// snapshot stale. A file with root = true stops EditorConfig's search: those
// above it, recorded all the same, make it stale for nothing.
func (s *Snapshot) followEditorConfigs(ctx context.Context, files []string) error {
	if !s.Engine.NeedsFormat() || !s.Config.ReadsEditorConfig() {
		return nil
	}
	for _, name := range editorConfigsAbove(files) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, ok := s.Hashes[name]; ok {
			continue
		}
		b, err := ReadConfined(s.root, name, config.MaxFileSize)
		switch {
		case err == nil:
			s.Hashes[name] = Fingerprint(b)
		case os.IsNotExist(err):
			s.Hashes[name] = "absent"
		default:
			s.Hashes[name] = "unreadable"
		}
		s.editorConfigs = append(s.editorConfigs, name)
	}
	slices.Sort(s.editorConfigs)
	return nil
}

// FollowBuffer records, in a snapshot captured without it, the inputs a
// buffer analyzed at name reads beyond the captured ones: the .editorconfig
// files above it (see OverlaySnapshot).
func FollowBuffer(ctx context.Context, s *Snapshot, name string) error {
	return s.followEditorConfigs(ctx, []string{name})
}

// editorConfigsAbove returns the .editorconfig names in the folders of
// files and above them, up to the root, sorted.
func editorConfigsAbove(files []string) []string {
	dirs := map[string]bool{}
	for _, file := range files {
		for dir := path.Dir(file); !dirs[dir]; dir = path.Dir(dir) {
			dirs[dir] = true
			if dir == "." {
				break
			}
		}
	}
	out := make([]string, 0, len(dirs))
	for dir := range dirs {
		out = append(out, path.Join(dir, ".editorconfig"))
	}
	slices.Sort(out)
	return out
}

// optionalInput reports whether the input name is skipped when it cannot be
// read (a file too large): the configuration skips it, or (composer.lock)
// reads it not at all. The snapshot records it as unreadable then. It
// reads the others or fails.
func optionalInput(name string) bool {
	return name == "composer.lock" || path.Base(name) == ".editorconfig" || slices.Contains(config.ToolFiles, name) || name != "composer.json" && slices.Contains(config.VersionFiles, name)
}

// ReadConfined never follows a link outside root or reads a special file.
func ReadConfined(root *os.Root, name string, limit int64) ([]byte, error) {
	return safeio.ReadRootFile(root, name, limit)
}

// Fingerprint identifies exact bytes; it does not store supplied buffers.
func Fingerprint(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

// SnapshotOption changes what a snapshot analyzes.
type SnapshotOption func(*snapshotOptions)

type snapshotOptions struct{ complexity bool }

// WithComplexity has a snapshot analyze, when on, with the Complexity
// rules the configuration leaves enabled and no other, and lets Estimates
// report callable costs, as the command line's --complexity does.
func WithComplexity(on bool) SnapshotOption {
	return func(o *snapshotOptions) { o.complexity = on }
}

// BuildSnapshot constructs cancellable, root-confined project evidence.
func BuildSnapshot(ctx context.Context, root *os.Root, rules []analysis.Rule, paths []string, cache *VendorCache, opts ...SnapshotOption) (*Snapshot, error) {
	s, err := capture(ctx, root, rules, paths, cache, true, opts)
	if err != nil {
		return nil, err
	}
	return AnalyzeSnapshot(ctx, s)
}

// CaptureSnapshot captures bounded inputs without parsing or analyzing PHP.
func CaptureSnapshot(ctx context.Context, root *os.Root, rules []analysis.Rule, paths []string, cache *VendorCache, opts ...SnapshotOption) (*Snapshot, error) {
	return capture(ctx, root, rules, paths, cache, false, opts)
}

func capture(ctx context.Context, root *os.Root, rules []analysis.Rule, paths []string, cache *VendorCache, extractVendor bool, opts []SnapshotOption) (*Snapshot, error) {
	var o snapshotOptions
	for _, opt := range opts {
		opt(&o)
	}
	cfg, err := config.LoadConfined(root, rules...)
	if err != nil {
		return nil, err
	}
	acfg := cfg.Analysis()
	acfg.ProjectPath = ProjectPaths(func(name string) bool {
		_, err := root.Stat(name)
		return err == nil
	}, ".")
	// Snapshot paths are relative to the root.
	acfg.Format = cfg.AnalysisFormat(cfg.Root)
	registry := cfg.Registry(rules)
	if o.complexity {
		registry = SelectComplexity(registry, &acfg)
	}
	engine, err := analysis.NewEngine(registry, acfg)
	if err != nil {
		return nil, err
	}
	s := &Snapshot{Engine: engine, Complexity: o.complexity, Index: index.New(stubs.Index()), Sources: map[string][]byte{}, Hashes: map[string]string{}, VendorHashes: map[string]string{}, Config: cfg, Paths: append([]string{}, paths...), Captured: time.Now(), root: root, cache: cache}
	total := 0
	var keep func(name string, b []byte) error
	read := func(name string, limit int64) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, ok := s.Sources[name]; ok {
			return nil
		}
		b, err := ReadConfined(root, name, limit)
		if err != nil {
			return err
		}
		return keep(name, b)
	}
	keep = func(name string, b []byte) error {
		total += len(b)
		if total > MaxSnapshotBytes || len(s.Sources) >= MaxSnapshotFiles {
			return fmt.Errorf("snapshot input budget exceeded: more than %d project files or %d MiB; analyze narrower paths or exclude directories", MaxSnapshotFiles, MaxSnapshotBytes>>20)
		}
		s.Sources[name] = b
		s.Hashes[name] = Fingerprint(b)
		return nil
	}
	// Each once: custos.json may list a rule file twice.
	inputs := slices.Concat(configInputs, cfg.CustomRuleFiles)
	slices.Sort(inputs)
	for _, name := range slices.Compact(inputs) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		b, err := ReadConfined(root, name, config.MaxFileSize)
		switch {
		case err == nil && name == "composer.lock":
			s.Hashes[name] = Fingerprint(b) // only compared: neither kept nor counted
		case err == nil:
			err = keep(name, b)
		case os.IsNotExist(err):
			s.Hashes[name], err = "absent", nil
		case optionalInput(name):
			s.Hashes[name], err = "unreadable", nil
		}
		if err != nil {
			return nil, err
		}
	}
	if cfg.Baseline != "" {
		// Settings may spell root-relative paths as "./x" or "x/".
		s.Baseline = path.Clean(filepath.ToSlash(cfg.Baseline))
		if err := read(s.Baseline, MaxSnapshotBytes); err != nil {
			if !os.IsNotExist(err) {
				return nil, err
			}
			// Not generated yet: it suppresses nothing, as on the command
			// line, and creating it changes the snapshot's inputs.
			s.Hashes[s.Baseline] = "absent"
		}
	}
	l, err := discover(ctx, root, cfg, engine.FilePatterns(), vendorDirBytes(s.Sources["composer.json"]), paths)
	if err != nil {
		return nil, err
	}
	for _, name := range l.own {
		if err := read(name, syntax.MaxFileSize); err != nil {
			return nil, err
		}
	}
	s.Files, s.OwnFiles, s.Vendor, s.Stats = l.selected, l.php, l.vendor, l.stats
	if err := s.followEditorConfigs(ctx, s.Files); err != nil {
		return nil, err
	}
	if composer, ok := s.Sources["composer.json"]; ok {
		s.installed, _ = ReadConfined(root, installedJSON(composer), MaxSnapshotBytes)
	}
	s.Skipped, s.SkippedCount, s.unseen, s.links = l.skipped, l.skippedCount, l.unseen, l.links
	if err := s.readVendor(ctx, extractVendor); err != nil {
		return nil, err
	}
	digest := sha256.New()
	for _, name := range s.Vendor {
		digest.Write([]byte(name + "\x00" + s.VendorHashes[name] + "\n"))
	}
	s.Hashes[VendorDigest] = hex.EncodeToString(digest.Sum(nil))
	// Resolve from the captured bytes to avoid configuration races.
	captured, err := config.ResolveCaptured(root.Name(), s.Sources, rules...)
	if err != nil {
		return nil, err
	}
	a, _ := json.Marshal(cfg)
	b, _ := json.Marshal(captured)
	if string(a) != string(b) {
		return nil, fmt.Errorf("configuration changed during snapshot capture")
	}
	return s, nil
}

// readVendor hashes every vendor file, verifying hashes already in the
// manifest, and extracts declarations when asked. Cached entries whose stat
// is unchanged are trusted without a read.
func (s *Snapshot) readVendor(ctx context.Context, extractSymbols bool) error {
	opt := s.Config.Parse()
	// Declarations depend on the inference options too (inferred returns).
	parse := fmt.Sprint(opt.Version, opt.ShortOpenTag, s.Config.Infer())
	var cached map[string]vendorEntry
	if s.cache != nil && s.cache.parse == parse {
		cached = s.cache.files
	}
	entries := make([]vendorEntry, len(s.Vendor))
	errs := make([]error, len(s.Vendor))
	// Vendor is sorted, so each directory is one run: open it once and read
	// its files by base name.
	var runs [][2]int
	for i, name := range s.Vendor {
		if i == 0 || path.Dir(name) != path.Dir(s.Vendor[i-1]) {
			runs = append(runs, [2]int{i, i})
		}
		runs[len(runs)-1][1] = i + 1
	}
	err := Each(ctx, len(runs), func(r int) {
		var dir *os.Root
		defer func() {
			if dir != nil {
				_ = dir.Close()
			}
		}()
		for i := runs[r][0]; i < runs[r][1]; i++ {
			name := s.Vendor[i]
			st := s.Stats[name]
			old, known := cached[name]
			if known && old.settled && old.stat == st && (!extractSymbols || old.symbols != nil) {
				entries[i] = old
				continue
			}
			if dir == nil {
				if dir, errs[i] = s.root.OpenRoot(path.Dir(name)); errs[i] != nil {
					return
				}
			}
			b, err := ReadConfined(dir, path.Base(name), syntax.MaxFileSize)
			if err != nil {
				errs[i] = err
				return
			}
			e := vendorEntry{stat: st, hash: Fingerprint(b), settled: time.Unix(0, st.ModTime).Before(s.Captured.Add(-racyWindow))}
			if known && old.hash == e.hash {
				e.symbols = old.symbols
			}
			if extractSymbols && e.symbols == nil {
				e.symbols, _ = extractCaptured(name, b, opt, s.Config.Infer())
			}
			entries[i] = e
		}
	})
	if err != nil {
		return err
	}
	symbols := map[string]*index.FileSymbols{}
	files := make(map[string]vendorEntry, len(s.Vendor))
	for i, name := range s.Vendor {
		if errs[i] != nil {
			return errs[i]
		}
		e := entries[i]
		if known, ok := s.VendorHashes[name]; ok && known != e.hash {
			return fmt.Errorf("input changed during analysis: %s", name)
		}
		s.VendorHashes[name] = e.hash
		if extractSymbols {
			if e.symbols == nil {
				s.SkippedCount++
				if len(s.Skipped) < maxSkipped {
					s.Skipped = append(s.Skipped, name+" (unparsable)")
				}
			} else {
				symbols[name] = e.symbols
			}
		}
		// DropStaleInferred rewrites declarations with return dependencies,
		// so only dependency-free ones are shared between snapshots.
		if e.symbols != nil && len(e.symbols.ReturnDeps) > 0 {
			e.symbols = nil
		}
		files[name] = e
	}
	if extractSymbols {
		s.vendorSymbols = symbols
	}
	if s.cache != nil {
		s.cache.parse, s.cache.files = parse, files
	}
	return nil
}

// Source returns the captured bytes of a project input, or re-reads a vendor
// file and checks it against the manifest.
func (s *Snapshot) Source(name string) ([]byte, error) {
	if b, ok := s.Sources[name]; ok {
		return b, nil
	}
	hash, ok := s.VendorHashes[name]
	if !ok {
		return nil, fmt.Errorf("path unavailable: %s", name)
	}
	b, err := ReadConfined(s.root, name, syntax.MaxFileSize)
	if err != nil {
		return nil, err
	}
	if Fingerprint(b) != hash {
		return nil, fmt.Errorf("input changed: %s", name)
	}
	return b, nil
}

// ChangedInputs reports inputs that differ from the snapshot manifest. A file
// whose size and modification time are unchanged is trusted unless it was
// modified within racyWindow of the capture; every other file is hashed.
func ChangedInputs(ctx context.Context, s *Snapshot) ([]string, error) {
	var changed []string
	listedOnce := map[string]bool{}
	inputs := slices.DeleteFunc(slices.Concat(configInputs, s.Config.CustomRuleFiles, []string{s.Baseline}, s.editorConfigs), func(name string) bool {
		listed := listedOnce[name]
		listedOnce[name] = true
		return listed // each once, as captured
	})
	for _, name := range inputs {
		if err := ctx.Err(); err != nil {
			return nil, err // one read per folder analyzed (see editorConfigs)
		}
		if _, own := s.Stats[name]; name == "" || own && slices.Contains(config.ToolFiles, name) {
			continue // a project file too (a PHP-CS-Fixer one): checked as such below
		}
		hash, limit := "absent", int64(MaxSnapshotBytes)
		if optionalInput(name) {
			limit = config.MaxFileSize // as captured
		}
		b, err := ReadConfined(s.root, name, limit)
		switch {
		case err == nil:
			hash = Fingerprint(b)
		case os.IsNotExist(err):
		case optionalInput(name):
			hash = "unreadable"
		default:
			return nil, err
		}
		if hash != s.Hashes[name] {
			changed = append(changed, name)
		}
	}
	if len(changed) > 0 {
		return changed, nil
	}
	l, err := discover(ctx, s.root, s.Config, s.Engine.FilePatterns(), vendorDirBytes(s.Sources["composer.json"]), s.Paths)
	if err != nil {
		return nil, err
	}
	settled := s.Captured.Add(-racyWindow)
	seen := map[string]bool{}
	check := func(names []string, hashes map[string]string) error {
		for _, name := range names {
			seen[name] = true
			hash, known := hashes[name]
			st := l.stats[name]
			if known && st == s.Stats[name] && time.Unix(0, st.ModTime).Before(settled) {
				continue
			}
			if known {
				b, err := ReadConfined(s.root, name, syntax.MaxFileSize)
				if err != nil {
					return err
				}
				known = Fingerprint(b) == hash
			}
			if !known {
				changed = append(changed, name)
			}
		}
		return nil
	}
	if err := check(l.own, s.Hashes); err != nil {
		return nil, err
	}
	if err := check(l.vendor, s.VendorHashes); err != nil {
		return nil, err
	}
	for name := range s.Stats {
		if !seen[name] {
			changed = append(changed, name)
		}
	}
	sort.Strings(changed)
	return changed, nil
}

// ErrBaseline marks the error of a snapshot whose captured baseline does
// not decode.
var ErrBaseline = errors.New("unreadable baseline")

// AnalyzeSnapshot publishes index and flow copies before producing findings.
func AnalyzeSnapshot(ctx context.Context, s *Snapshot) (*Snapshot, error) {
	// A baseline that does not decode fails before the index and the flow
	// summaries are built for nothing.
	var bl *baseline.Baseline
	if src, ok := s.Sources[s.Baseline]; ok && s.Baseline != "" {
		var err error
		if bl, err = baseline.Parse(src, path.Dir(s.Baseline)); err != nil {
			return nil, fmt.Errorf("%w %s: %w", ErrBaseline, s.Baseline, err)
		}
	}
	if s.vendorSymbols == nil && len(s.Vendor) > 0 {
		if err := s.readVendor(ctx, true); err != nil {
			return nil, err
		}
	}
	opt := s.Config.Parse()
	// The project's PHP files: a configuration file captured (a
	// PHP-CS-Fixer one outside the paths) is no project code.
	var semantic []string
	for _, name := range s.OwnFiles {
		if _, ok := s.Sources[name]; ok {
			semantic = append(semantic, name)
		}
	}
	sort.Strings(semantic)
	extracted := make([]*index.FileSymbols, len(semantic))
	errs := make([]error, len(semantic))
	if err := Each(ctx, len(semantic), func(i int) {
		extracted[i], errs[i] = extractCaptured(semantic[i], s.Sources[semantic[i]], opt, s.Config.Infer())
	}); err != nil {
		return nil, err
	}
	all := map[string]*index.FileSymbols{}
	for i, name := range semantic {
		if errs[i] != nil {
			return nil, errs[i]
		}
		all[name] = extracted[i]
	}
	// A copy: appending vendor names must not reorder semantic in place.
	names := slices.Clone(semantic)
	for name, symbols := range s.vendorSymbols {
		if all[name] == nil {
			all[name] = symbols
			names = append(names, name)
		}
	}
	// Declarations are added in path order so duplicates resolve identically.
	sort.Strings(names)
	s.Index.DeferTypeAliases()
	for _, name := range names {
		s.Symbols = append(s.Symbols, all[name])
		s.Index.Add(all[name])
	}
	for _, symbols := range s.Symbols {
		s.Index.DropStaleInferred(symbols)
	}
	s.Index.LinkTypeAliases()
	s.Index.SetWorld(s.world())
	s.Index.Freeze()
	s.Engine = s.Engine.WithIndex(s.Index)
	s.complexityScope = nil
	if s.Engine.NeedsComplexity() || s.Complexity {
		// The analyzed files are always in scope; the rest of the captured
		// project within the budgets of a command-line run.
		analyzed := make(map[string]bool, len(s.Files))
		for _, name := range s.Files {
			analyzed[name] = true
		}
		var requested, others []string
		for _, name := range semantic {
			if analyzed[name] {
				requested = append(requested, name)
			} else {
				others = append(others, name)
			}
		}
		s.complexityScope = capturedComplexityScope(s.Sources, requested, others, opt, s.Index, s.Config.PHP)
		if s.Engine.NeedsComplexity() {
			s.Engine = s.Engine.WithComplexity(s.complexityScope.Snapshot())
		}
	}

	if s.Engine.NeedsFlow() {
		var srcs [][]byte
		for _, name := range s.OwnFiles {
			srcs = append(srcs, s.Sources[name])
		}
		s.Engine = s.Engine.WithFlow(BuildFlowSnapshot(ctx, s.OwnFiles, srcs, opt, s.Index, confinedVendorFlow(s.root, vendorDirBytes(s.Sources["composer.json"]), s.Index, opt, s.Config.Flow)))
	}
	analyzer := s.Engine
	if bl != nil {
		// Checks see the findings the baseline hides as silenced.
		s.Recorded = bl
		analyzer = s.Engine.WithRecorded(bl.Recorder)
	}
	results := make([]diagnostic.FileResult, len(s.Files))
	if err := Each(ctx, len(s.Files), func(i int) {
		results[i] = AnalyzeBuffer(analyzer, s.Files[i], s.Sources[s.Files[i]], opt)
		dropEdits(results[i].Findings)
	}); err != nil {
		return nil, err
	}
	s.Results = results
	return s, nil
}

// Estimates reports the costs of the callables in the analyzed files of a
// snapshot taken WithComplexity, after AnalyzeSnapshot, and the files whose
// estimates an incomplete project scope leaves unknown.
func (s *Snapshot) Estimates() ([]Estimate, []diagnostic.AnalysisLocation) {
	if s.complexityScope == nil || !s.Complexity {
		return nil, nil
	}
	sources := map[string][]byte{}
	patterns := s.Engine.FilePatterns()
	for _, r := range s.Results {
		if r.Err == nil && phpSource(r.Path, patterns) {
			sources[r.Path] = r.Src
		}
	}
	return complexityEstimates(s.complexityScope, s.Results, sources)
}

// Captured sources receive the same index crash isolation as disk sources.
func extractCaptured(name string, src []byte, opt syntax.Options, options infer.Options) (symbols *index.FileSymbols, err error) {
	defer func() {
		if recover() != nil {
			symbols = nil
			err = fmt.Errorf("semantic extraction failed for %s", name)
		}
	}()
	return extract(name, src, opt, options), nil
}

// OverlaySnapshot replaces one file with supplied bytes and rebuilds semantic
// publication using captured sources only. Disk hashes remain the input manifest.
func OverlaySnapshot(ctx context.Context, s *Snapshot, name string, src []byte) (*Snapshot, error) {
	total := len(src)
	for path, b := range s.Sources {
		if path != name {
			total += len(b)
		}
	}
	if total > MaxSnapshotBytes || (s.Sources[name] == nil && len(s.Sources) >= MaxSnapshotFiles) {
		return nil, fmt.Errorf("buffer snapshot budget exceeded")
	}
	// The buffer's folder may hold no file captured; on cancel, s is left
	// as it was.
	if err := FollowBuffer(ctx, s, name); err != nil {
		return nil, err
	}
	s.Sources[name] = src
	found := false
	for _, path := range s.OwnFiles {
		if path == name {
			found = true
		}
	}
	if !found {
		s.OwnFiles = append(s.OwnFiles, name)
		sort.Strings(s.OwnFiles)
	}
	s.Files = []string{name}
	s.Results = nil
	s.Symbols = nil
	s.Index = index.New(stubs.Index())
	return AnalyzeSnapshot(ctx, s)
}

// installedJSON is the path of the installed.json Composer writes into the
// vendor directory composer.json configures.
func installedJSON(composer []byte) string {
	return path.Join(vendorDirBytes(composer), "composer", "installed.json")
}

// world derives the index world from the captured Composer metadata. Its
// paths are relative to the project root, like the snapshot's.
func (s *Snapshot) world() index.World {
	composer := s.Sources["composer.json"]
	vendor := index.World{Vendor: vendorDirBytes(composer)}
	// A skipped vendor file may declare any name; a link of the project,
	// unless it leads to a PHP file left out, only those autoloading reaches
	// through it.
	if s.installed == nil || s.SkippedCount > s.links {
		return vendor
	}
	// composerWorld reads composer.json, then the installed.json it names.
	read := func(name string) ([]byte, error) {
		if name == "composer.json" {
			return composer, nil
		}
		return s.installed, nil
	}
	scope := s.Paths
	if len(scope) == 0 {
		scope = s.Config.Paths
	}
	indexed := append(append([]string{}, s.OwnFiles...), s.Vendor...)
	w := composerWorld(read, s.Index.Symbols, s.Index.LoaderFacts, scope, indexed, s.unseen)
	w.Vendor = vendor.Vendor
	return w
}
