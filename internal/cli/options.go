package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/project"
	"github.com/janalis/custos/internal/project/config"
)

// common holds flags shared by analyse and fixing.
type common struct {
	fs         *flagSet
	php        string
	style      string
	configDir  string
	only       string
	all        bool
	exclude    string
	profile    string
	memProf    string
	noCache    bool
	flowOrder  bool
	parseOnce  bool
	complexity bool
	allowRisky bool
	// stdin is standard input when the command can analyze it; input says
	// whether and as which file.
	stdin io.Reader
	input stdinFlags
	// extra are the rules a program embedding custos adds (see RunWith).
	extra []analysis.Rule
	// rules narrows the registered rules (custom ones included) to those
	// the command may run; nil runs every one.
	rules func([]analysis.Rule) []analysis.Rule
}

// cacheDir is where declarations of dependencies are kept between runs
// with the cross-file summaries of the analyzed files (see
// project.CacheDir); "" with --no-cache.
func (c *common) cacheDir() string {
	if c.noCache {
		return ""
	}
	return project.CacheDir()
}

// flagSet is the flags of one command. Help that was asked for goes to
// stdout; a mistake is returned, for run to report once.
type flagSet struct {
	*flag.FlagSet
	stdout, stderr io.Writer
}

func newFlagSet(name string, stdout, stderr io.Writer) *flagSet {
	return &flagSet{flag.NewFlagSet(name, flag.ContinueOnError), stdout, stderr}
}

// Parse reads the flags, which the flag package would also report on its own.
func (fs *flagSet) Parse(args []string) error {
	usage := fs.Usage // NewFlagSet sets one
	fs.Usage = func() {}
	fs.SetOutput(io.Discard)
	err := fs.FlagSet.Parse(args)
	fs.SetOutput(fs.stdout)
	switch {
	case errors.Is(err, flag.ErrHelp):
		usage()
	case err != nil:
		err = fmt.Errorf("%w (custos %s -h lists the flags)", err, fs.Name())
	}
	fs.SetOutput(fs.stderr)
	return err
}

// noArgs rejects arguments of a command that takes only flags.
func noArgs(command string, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("%s takes no arguments, got %q", command, args[0])
	}
	return nil
}

func newCommon(name string, stdout, stderr io.Writer, extra []analysis.Rule) *common {
	c := &common{fs: newFlagSet(name, stdout, stderr), extra: extra}
	c.fs.StringVar(&c.style, "comparison-style", "", "operand order in comparisons: regular or yoda (default: custos.json)")
	c.fs.StringVar(&c.php, "php", "", "target PHP version (default: custos.json, composer.json, else "+phpversion.Default.String()+")")
	c.fs.StringVar(&c.configDir, "config", "", "directory to look for custos.json (default: first path)")
	c.fs.StringVar(&c.only, "rule", "", "comma-separated rule IDs to run (default: enabled rules)")
	c.fs.BoolVar(&c.all, "all", false, "enable every rule, including disabled-by-default ones")
	c.fs.StringVar(&c.exclude, "exclude", "", "comma-separated extra directories to exclude")
	c.fs.StringVar(&c.profile, "cpuprofile", "", "write a CPU profile to this file")
	c.fs.StringVar(&c.memProf, "memprofile", "", "write an allocation profile to this file")
	c.fs.BoolVar(&c.noCache, "no-cache", false, "do not reuse or save declarations of dependencies and cross-file summaries between runs")
	c.fs.BoolVar(&c.flowOrder, "flow-order", false, "use the last saved cross-file summary order as a scheduling hint")
	parseOnce, complexity := "keep each analyzed file's syntax tree between phases: faster, more memory", "report callable costs and algorithm optimization opportunities"
	if name == "fix" {
		parseOnce = "ignored: fix parses each file again after every round of fixes"
		complexity = "apply only the quick-fixes of the Complexity rules (all but those custos.json disables)"
	}
	c.fs.BoolVar(&c.parseOnce, "parse-once", false, parseOnce)
	c.fs.BoolVar(&c.complexity, "complexity", false, complexity)
	return c
}

type setup struct {
	project *project.Project
	cfg     *config.Config
}

func (c *common) prepare(args []string) (*setup, error) {
	if err := c.fs.Parse(args); err != nil {
		return nil, err
	}
	paths := c.fs.Args()
	var buffer []byte
	if c.stdin != nil {
		if err := c.input.take(&paths, "analyzed"); err != nil {
			return nil, err
		}
		if c.input.on {
			var err error
			if buffer, err = readStdin(c.stdin); err != nil {
				return nil, err
			}
			paths = []string{c.input.name()}
		}
	}
	cfg, err := loadConfig(c.configDir, c.input.where(paths), c.php, c.extra)
	if err != nil {
		return nil, err
	}
	for _, warning := range cfg.Warnings {
		fmt.Fprintf(c.fs.Output(), "custos: %s\n", warning)
	}
	switch c.style {
	case "":
	case "regular":
		cfg.ComparisonStyle = analysis.StyleRegular
	case "yoda":
		cfg.ComparisonStyle = analysis.StyleYoda
	default:
		return nil, fmt.Errorf("--comparison-style must be regular or yoda, got %q", c.style)
	}
	acfg := cfg.Analysis()
	acfg.EnableAll = c.all
	acfg.LabelRules = c.profile != ""
	acfg.ProjectPath = project.DiskProjectPaths(cfg.Root)
	if c.only != "" {
		ids := splitList(c.only)
		if len(ids) == 0 {
			return nil, fmt.Errorf("--rule names no rule, got %q", c.only)
		}
		for _, id := range ids {
			m, err := analysis.Resolve(cfg.Registry(c.extra), id)
			if err != nil {
				return nil, err
			}
			acfg.Only = append(acfg.Only, m.ID)
		}
	}
	var scope []string
	for _, p := range cfg.Paths {
		scope = append(scope, filepath.Join(cfg.Root, p))
	}
	if len(paths) == 0 {
		paths = fromWorkingDir(scope)
	}
	exclude := append(slices.Clip(cfg.Exclude), splitList(c.exclude)...)
	rules := cfg.Registry(rulesWithExtra(c.extra))
	if c.complexity {
		rules = project.SelectComplexity(rules, &acfg)
	}
	if c.rules != nil {
		rules = c.rules(rules)
	}
	p, err := project.Open(rules, project.Options{Root: cfg.Root, Paths: paths, Buffer: buffer, Exclude: exclude, Scope: scope, Cache: c.cacheDir(), FlowOrder: c.flowOrder || cfg.FlowOrder, ParseOnce: c.parseOnce || cfg.ParseOnce, AllowRiskyFixes: c.allowRisky, Analysis: acfg, Parse: cfg.Parse()})
	if err != nil {
		return nil, err
	}
	return &setup{project: p, cfg: cfg}, nil
}

// stdinFlags are the flags of a command that reads standard input in place
// of files.
type stdinFlags struct {
	on   bool
	path string
}

func (f *stdinFlags) register(fs *flagSet, verb string) {
	fs.BoolVar(&f.on, "stdin", false, verb+` (as the path "-")`)
	fs.StringVar(&f.path, "stdin-path", "", "file that standard input stands for: configuration, .editorconfig, exclusions and messages")
}

// take reads the path "-" as --stdin, which no other path goes with.
func (f *stdinFlags) take(paths *[]string, done string) error {
	if len(*paths) == 1 && (*paths)[0] == "-" {
		f.on, *paths = true, nil
	}
	if f.on && len(*paths) > 0 {
		return errors.New(`standard input ("-" or --stdin) cannot be ` + done + " with other paths")
	}
	if !f.on && f.path != "" {
		return errors.New(`--stdin-path names standard input: add --stdin or the path "-"`)
	}
	return nil
}

// name is the file standard input stands for.
func (f *stdinFlags) name() string {
	if f.path == "" {
		return "stdin.php"
	}
	return f.path
}

// where returns the paths the configuration is looked for from: paths, or
// the file standard input stands for, if any.
func (f *stdinFlags) where(paths []string) []string {
	switch {
	case !f.on:
		return paths
	case f.path == "":
		return nil
	}
	return []string{f.path}
}

// readStdin reads the source on standard input, bounded as files are: a cut
// text would be taken for the whole.
func readStdin(stdin io.Reader) ([]byte, error) {
	src, err := io.ReadAll(io.LimitReader(stdin, syntax.MaxFileSize+1))
	if err != nil {
		return nil, err
	}
	if len(src) > syntax.MaxFileSize {
		return nil, fmt.Errorf("standard input exceeds %d bytes", syntax.MaxFileSize)
	}
	return src, nil
}

// splitList reads a comma-separated flag: blanks around an item and empty
// items do not count.
func splitList(value string) []string {
	var out []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// fromWorkingDir rewrites absolute paths below the working directory
// relative to it, so that reports name the configured paths' files the way
// they name files given on the command line. Other paths stay as they are.
func fromWorkingDir(paths []string) []string {
	wd, _ := os.Getwd() // empty on failure: Rel then fails and paths stay
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = p
		if rel, err := filepath.Rel(wd, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			out[i] = rel
		}
	}
	return out
}

// loadConfig loads the configuration from configDir, else from the first
// path (its directory when it names a file), else from the working
// directory; php, unless empty, overrides the target version.
func loadConfig(configDir string, paths []string, php string, extra []analysis.Rule) (*config.Config, error) {
	dir, err := startDir(configDir)
	if err != nil {
		return nil, err
	}
	if configDir == "" {
		if len(paths) > 0 {
			dir = paths[0]
			if st, err := os.Stat(dir); err == nil && !st.IsDir() {
				dir = filepath.Dir(dir)
			}
		}
	}
	cfg, err := config.Load(dir, extra...)
	if err != nil {
		return nil, err
	}
	if php != "" {
		v, err := phpversion.Parse(php)
		if err != nil {
			return nil, fmt.Errorf("--php: %w", err)
		}
		cfg.PHP, cfg.PHPSource = v, "flag"
	}
	return cfg, nil
}

// startDir is the directory --config names, the working directory without
// it. The configuration file itself stands for its directory; anything else
// would silently leave the defaults in place.
func startDir(configDir string) (string, error) {
	if configDir == "" {
		return ".", nil
	}
	st, err := os.Stat(configDir)
	switch {
	case err != nil:
		return "", fmt.Errorf("--config: %w", err)
	case st.IsDir():
		return configDir, nil
	case filepath.Base(configDir) == config.FileName:
		return filepath.Dir(configDir), nil
	}
	return "", fmt.Errorf("--config must be a directory or its %s, got %q", config.FileName, configDir)
}

func (c *common) startProfile() (func(), error) {
	if c.profile == "" && c.memProf == "" {
		return func() {}, nil
	}
	// Profiling is the process's: runs that profile at once take turns.
	profiling.Lock()
	stop, err := c.startProfiles()
	if err != nil {
		profiling.Unlock()
		return nil, err
	}
	// Once: callers also defer it, so a panic in the run releases the turn.
	return sync.OnceFunc(func() { stop(); profiling.Unlock() }), nil
}

// profiling serializes the runs that profile (see startProfile).
var profiling sync.Mutex

func (c *common) startProfiles() (func(), error) {
	stopCPU, err := c.startCPUProfile()
	if err != nil {
		return nil, err
	}
	if c.memProf == "" {
		return stopCPU, nil
	}
	f, err := os.Create(c.memProf)
	if err != nil {
		stopCPU()
		return nil, err
	}
	// Run turns allocation sampling off; sample from here, at the runtime's
	// default rate, so the profile covers the run as the CPU profile does.
	runtime.MemProfileRate = memProfileRate
	return func() {
		stopCPU()
		// The profile holds the allocations up to the last collection. Like
		// the CPU profile's, a failed write only leaves a truncated profile;
		// the command's own result stands.
		runtime.GC()
		_ = pprof.Lookup("allocs").WriteTo(f, 0)
		f.Close()
		// Later runs of the process sample nothing again.
		runtime.MemProfileRate = 0
	}, nil
}

// memProfileRate is the runtime's default allocation sampling rate.
const memProfileRate = 512 * 1024

func (c *common) startCPUProfile() (func(), error) {
	if c.profile == "" {
		return func() {}, nil
	}
	f, err := os.Create(c.profile)
	if err != nil {
		return nil, err
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		f.Close()
		return nil, err
	}
	return func() { pprof.StopCPUProfile(); f.Close() }, nil
}
