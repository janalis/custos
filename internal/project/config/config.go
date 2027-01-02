// Package config loads custos.json and derives defaults from composer.json.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/janalis/custos/internal/diagnostic"
	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/inspection/meta"
	"github.com/janalis/custos/internal/inspection/pattern"
	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/platform/safeio"
	"github.com/janalis/custos/internal/semantic/flow"
)

// FileName is the project configuration file.
const FileName = "custos.json"

// MaxFileSize bounds custos.json and composer.json (both come from the
// analyzed repository: a huge file, or a symlink to a device, must fail
// instead of exhausting memory or blocking).
const MaxFileSize = 8 << 20

// RuleSettings is the JSON shape of one rule override.
type RuleSettings struct {
	Enabled  *bool          `json:"enabled,omitempty"`
	Severity string         `json:"severity,omitempty"`
	Options  map[string]any `json:"options,omitempty"`
}

// FlowSettings configures optional runtime assumptions and how cross-file
// flow is summarized.
type FlowSettings struct {
	Assertions *bool `json:"assertions,omitempty"`
	Order      *bool `json:"order,omitempty"`
}

// File is the JSON shape of custos.json (also accepted as LSP
// initializationOptions).
type File struct {
	Flow            *FlowSettings           `json:"flow,omitempty"`
	PHP             string                  `json:"php,omitempty"`
	ComparisonStyle string                  `json:"comparisonStyle,omitempty"` // regular | yoda
	TypeCheck       string                  `json:"typeCheck,omitempty"`       // off | proven | documented
	ShortOpenTag    *bool                   `json:"shortOpenTag,omitempty"`
	ParseOnce       *bool                   `json:"parseOnce,omitempty"`
	Paths           []string                `json:"paths,omitempty"`
	Exclude         []string                `json:"exclude,omitempty"`
	Baseline        string                  `json:"baseline,omitempty"` // baseline file, relative to the root
	Rules           map[string]RuleSettings `json:"rules,omitempty"`
	// CustomRules declares the project's own pattern rules; CustomRuleFiles
	// names JSON files, relative to the root, each holding a list of them.
	CustomRules     []pattern.Definition `json:"customRules,omitempty"`
	CustomRuleFiles []string             `json:"customRuleFiles,omitempty"`
	// CustomRuleTests is the directory of the rules' fixtures (custos
	// test-rules), relative to the root; default DefaultRuleTests.
	CustomRuleTests string `json:"customRuleTests,omitempty"`
	// Format configures custos format.
	Format *FormatFile `json:"format,omitempty"`
}

// DefaultRuleTests is where custos test-rules looks for rule fixtures.
const DefaultRuleTests = "custos-tests"

// Config is the resolved configuration.
type Config struct {
	Flow flow.Options
	// FlowOrder summarizes cross-file flow in the order the last run saved
	// (see project.Options.FlowOrder).
	FlowOrder bool
	// ParseOnce keeps each analyzed file's syntax tree between phases (see
	// project.Options.ParseOnce).
	ParseOnce bool
	Root      string // directory of custos.json / composer.json (or cwd)
	PHP       phpversion.Version
	PHPSource string // where PHP came from: config | composer | .php-version | default
	// PHPUnit is the PHPUnit version composer.json, else phpunit.xml,
	// names, numbered as the PHPUnit rules do; 0 when none does.
	PHPUnit         int
	ComparisonStyle analysis.ComparisonStyle
	TypeCheck       analysis.TypeCheck
	ShortOpenTag    bool
	Paths           []string
	Exclude         []string
	Baseline        string
	Rules           map[string]analysis.RuleConfig
	// Warnings name what the configuration sets to no effect: options a
	// rule does not have, misspelled or removed. Sorted.
	Warnings []string `json:"-"`
	// Custom holds the compiled custom rules, declared in Definitions
	// (inline ones first, then those of CustomRuleFiles, in order).
	Custom          []analysis.Rule `json:"-"`
	Definitions     []pattern.Definition
	CustomRuleFiles []string
	CustomRuleTests string // fixtures directory, relative to the root
	Format          FormatConfig
}

// BaselinePath returns the path of the baseline the configuration names,
// "" when it names none (or c is nil).
func (c *Config) BaselinePath() string {
	if c == nil || c.Baseline == "" {
		return ""
	}
	return filepath.Join(c.Root, c.Baseline)
}

// VersionFiles names the files at the root, besides custos.json and its
// rule files, that a configuration reads the PHP and PHPUnit versions from
// (the format settings read the other tools' files of their own).
var VersionFiles = slices.Concat([]string{"composer.json", ".php-version"}, phpunitFiles)

// phpunitFiles are PHPUnit's configuration files, in the order it looks for
// them.
var phpunitFiles = []string{"phpunit.xml", "phpunit.dist.xml", "phpunit.xml.dist"}

// ToolFiles names the other tools' files at the root a configuration reads
// the format settings and the comparison style from.
var ToolFiles = slices.Concat([]string{"pint.json"}, csFixerFiles, magoFiles)

// DefaultExclude are directory names skipped during discovery.
var DefaultExclude = []string{"vendor", "node_modules", ".git", ".idea", ".custos", "var/cache"}

// Load finds custos.json starting at dir and walking up; composer.json in
// the same root supplies the PHP version when the config does not. extra
// are rules outside the catalogue that rules entries may configure: those a
// program embedding custos adds (see cli.RunWith).
func Load(dir string, extra ...analysis.Rule) (*Config, error) {
	root, err := findRoot(dir)
	if err != nil {
		return nil, err
	}
	var f File
	if b, err := safeio.ReadFile(filepath.Join(root, FileName), MaxFileSize); err == nil {
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, DecodeError(filepath.Join(root, FileName), err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return Resolve(root, f, extra...)
}

// Resolve turns a File into a Config rooted at root (extra as for Load).
func Resolve(root string, f File, extra ...analysis.Rule) (*Config, error) {
	return resolve("config", root, f, readIn(root), extra)
}

// readIn reads the files of root a configuration is completed from.
func readIn(root string) func(string) ([]byte, error) {
	return func(name string) ([]byte, error) { return safeio.ReadFile(filepath.Join(root, name), MaxFileSize) }
}

// resolve resolves f, whose errors and warnings name source, completing it
// from the project files read returns.
func resolve(source, root string, f File, read func(string) ([]byte, error), extra []analysis.Rule) (*Config, error) {
	var err error
	c := &Config{Root: root, Paths: f.Paths, Baseline: f.Baseline, Exclude: append(append([]string{}, DefaultExclude...), f.Exclude...), Rules: map[string]analysis.RuleConfig{}}
	// The configuration comes with the analyzed code: it must not point
	// custos (and `custos fix`) at files outside the project.
	for _, p := range f.Paths {
		if !insideRoot(p) {
			return nil, fmt.Errorf("%s: paths entry %q leaves the project root", source, p)
		}
	}
	c.CustomRuleTests = DefaultRuleTests
	if f.CustomRuleTests != "" {
		if !insideRoot(f.CustomRuleTests) {
			return nil, fmt.Errorf("%s: customRuleTests %q leaves the project root", source, f.CustomRuleTests)
		}
		c.CustomRuleTests = f.CustomRuleTests
	} else {
		// Rule fixtures hold markup, not project code. Exclusions match
		// at any depth, so only the distinctive default name is excluded
		// for the project; a chosen directory is excluded by choice.
		c.Exclude = slices.Insert(c.Exclude, len(DefaultExclude), DefaultRuleTests)
	}
	if f.Baseline != "" && !insideRoot(f.Baseline) {
		return nil, fmt.Errorf("%s: baseline %q leaves the project root", source, f.Baseline)
	}
	switch {
	case f.PHP != "":
		v, err := phpversion.Parse(f.PHP)
		if err != nil {
			return nil, fmt.Errorf("%s: php: %w", source, err)
		}
		c.PHP, c.PHPSource = v, "config"
	default:
		if v, ok := composerPHPRead(read); ok {
			c.PHP, c.PHPSource = v, "composer"
		} else if v, ok := phpVersionFileRead(read); ok {
			c.PHP, c.PHPSource = v, ".php-version"
		} else {
			c.PHP, c.PHPSource = phpversion.Default, "default"
		}
	}
	switch strings.ToLower(f.ComparisonStyle) {
	case "":
		var found bool
		if c.ComparisonStyle, found = csFixerStyleRead(read); !found {
			c.ComparisonStyle, _ = magoStyleRead(read)
		}
	case "regular":
	case "yoda":
		c.ComparisonStyle = analysis.StyleYoda
	default:
		return nil, fmt.Errorf("%s: comparisonStyle must be regular or yoda, got %q", source, f.ComparisonStyle)
	}
	level := f.TypeCheck
	if level == "" {
		level = meta.DefaultTypeCheck
	}
	switch strings.ToLower(level) {
	case "off":
	case "proven":
		c.TypeCheck = analysis.TypeCheckProven
	case "documented":
		c.TypeCheck = analysis.TypeCheckDocumented
	default:
		return nil, fmt.Errorf("%s: typeCheck must be off, proven or documented, got %q", source, f.TypeCheck)
	}
	if f.Flow != nil && f.Flow.Assertions != nil {
		c.Flow.Assertions = *f.Flow.Assertions
	}
	if f.Flow != nil && f.Flow.Order != nil {
		c.FlowOrder = *f.Flow.Order
	}
	if f.ShortOpenTag != nil {
		c.ShortOpenTag = *f.ShortOpenTag
	}
	if f.ParseOnce != nil {
		c.ParseOnce = *f.ParseOnce
	}
	if c.Format, err = resolveFormat(f.Format, read); err != nil {
		return nil, err
	}
	if err := c.compileCustom(source, f, read); err != nil {
		return nil, err
	}
	for id, rs := range f.Rules {
		m, err := analysis.Resolve(append(extra[:len(extra):len(extra)], c.Custom...), id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", source, err)
		}
		// Rules outside the catalogue read options they need not declare.
		if _, catalogue := meta.Lookup(m.ID); catalogue {
			c.Warnings = append(c.Warnings, unknownOptions(source, m.ID, m.Options, rs.Options)...)
		}
		rc := analysis.RuleConfig{Enabled: rs.Enabled, Options: rs.Options}
		switch rs.Severity {
		case "":
		case "error", "warning", "info":
			rc.Severity = diagnostic.Severity(rs.Severity)
		default:
			return nil, fmt.Errorf("%s: rule %s: invalid severity %q", source, id, rs.Severity)
		}
		c.Rules[m.ID] = rc
	}
	slices.Sort(c.Warnings)
	v := composerPHPUnitRead(read)
	if v == 0 {
		v = schemaPHPUnitRead(read)
	}
	c.PHPUnit = v
	if v > 0 {
		// Fallback for the PHPUnit rules when PHPUnit itself is not
		// indexed (see rules/phpunit detectedPHPUnitVersion).
		for _, id := range []string{"PhpUnitTests", "PhpUnitDeprecations"} {
			rc := c.Rules[id]
			if rc.Options == nil {
				rc.Options = map[string]any{}
			}
			rc.Options["@composerPHPUnit"] = v
			c.Rules[id] = rc
		}
	}
	if len(c.Paths) == 0 {
		c.Paths = []string{"."}
	}
	return c, nil
}

// compileCustom compiles the custom rules f declares, inline and in its
// rule files.
func (c *Config) compileCustom(source string, f File, read func(string) ([]byte, error)) error {
	defs := append([]pattern.Definition{}, f.CustomRules...)
	c.unknownKeys(source, defs)
	var files []string
	for _, name := range f.CustomRuleFiles {
		if !insideRoot(name) {
			return fmt.Errorf("config: customRuleFiles entry %q leaves the project root", name)
		}
		// One spelling per file: snapshots capture the files by this name.
		name = path.Clean(filepath.ToSlash(name))
		files = append(files, name)
		b, err := read(name)
		if err != nil {
			return fmt.Errorf("config: customRuleFiles entry %q: %w", name, err)
		}
		var more []pattern.Definition
		if err := json.Unmarshal(b, &more); err != nil {
			return DecodeError("config: "+name, err)
		}
		c.unknownKeys(name, more)
		defs = append(defs, more...)
	}
	seen := map[string]bool{}
	for _, d := range defs {
		r, err := pattern.Compile(d)
		if err != nil {
			return fmt.Errorf("config: %w", err)
		}
		id := strings.ToLower(d.ID) // IDs are looked up regardless of case
		if seen[id] {
			return fmt.Errorf("config: custom rule %s declared twice", d.ID)
		}
		seen[id] = true
		c.Custom = append(c.Custom, r)
	}
	if len(defs) > 0 {
		c.Definitions = defs
	}
	c.CustomRuleFiles = files
	return nil
}

// unknownKeys warns of the keys of the custom rules defs, read from source,
// that declare nothing: a misspelled one would be ignored.
func (c *Config) unknownKeys(source string, defs []pattern.Definition) {
	for i := range defs {
		for _, key := range defs[i].TakeUnknownKeys() {
			c.Warnings = append(c.Warnings, fmt.Sprintf("%s: custom rule %s has no key %q", source, defs[i].ID, key))
		}
	}
}

// Registry returns the rules to run: base, then the project's custom rules.
func (c *Config) Registry(base []analysis.Rule) []analysis.Rule {
	return append(base[:len(base):len(base)], c.Custom...)
}

// unknownOptions warns of each option set for rule id that it does not
// declare: the rule would ignore it. Keys starting with "@" are the
// configuration's own (see resolve).
func unknownOptions(source, id string, declared []meta.Option, set map[string]any) []string {
	known := make([]string, 0, len(declared))
	for _, o := range declared {
		known = append(known, o.Name)
	}
	slices.Sort(known)
	hint := "it has no options"
	if len(known) > 0 {
		hint = "its options are " + strings.Join(known, ", ")
	}
	var out []string
	for name := range set {
		if !strings.HasPrefix(name, "@") && !slices.Contains(known, name) {
			out = append(out, fmt.Sprintf("%s: rule %s has no option %q; %s", source, id, name, hint))
		}
	}
	return out
}

// composerPHPUnit returns the lowest PHPUnit version composer.json allows
// (require-dev, else require), as the PHPUnit rules number versions
// (9.1 → 91; 10 and later → 100); 0 when none is declared.
func composerPHPUnit(root string) int {
	return composerPHPUnitRead(func(name string) ([]byte, error) { return safeio.ReadFile(filepath.Join(root, name), MaxFileSize) })
}

func composerPHPUnitRead(read func(string) ([]byte, error)) int {
	b, err := read("composer.json")
	if err != nil {
		return 0
	}
	var c struct {
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
	}
	if json.Unmarshal(b, &c) != nil {
		return 0
	}
	constraint := c.RequireDev["phpunit/phpunit"]
	if constraint == "" {
		constraint = c.Require["phpunit/phpunit"]
	}
	best := 0
	for _, m := range unitVersionRe.FindAllStringSubmatch(constraint, -1) {
		major, _ := strconv.Atoi(m[1])
		minor, _ := strconv.Atoi(m[2])
		v := major*10 + min(minor, 9)
		if major >= 10 {
			v = 100
		}
		if best == 0 || v < best {
			best = v
		}
	}
	return best
}

var unitVersionRe = regexp.MustCompile(`(\d+)(?:\.(\d+))?`)

// schemaPHPUnitRead returns the PHPUnit version that the first of
// phpunitFiles naming a schema URL names, numbered as composerPHPUnit does;
// 0 when none names one. A project whose PHPUnit lives outside
// vendor/ (symfony/phpunit-bridge) still declares the schema it targets.
func schemaPHPUnitRead(read func(string) ([]byte, error)) int {
	for _, name := range phpunitFiles {
		b, err := read(name)
		if err != nil {
			continue
		}
		if m := schemaVersionRe.FindSubmatch(b); m != nil {
			major, _ := strconv.Atoi(string(m[1]))
			minor, _ := strconv.Atoi(string(m[2]))
			if major >= 10 {
				return 100
			}
			return major*10 + min(minor, 9)
		}
	}
	return 0
}

var schemaVersionRe = regexp.MustCompile(`schema\.phpunit\.de/(\d+)\.(\d+)/phpunit\.xsd`)

// insideRoot reports whether the relative path p stays within the root
// directory (no absolute path, no leading "..", no volume name).
func insideRoot(p string) bool {
	if filepath.IsAbs(p) || filepath.VolumeName(p) != "" || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) {
		return false
	}
	c := filepath.ToSlash(filepath.Clean(p))
	return c != ".." && !strings.HasPrefix(c, "../")
}

// Analysis returns the analysis.Config view.
func (c *Config) Analysis() analysis.Config {
	return analysis.Config{Flow: c.Flow, PHP: c.PHP, PHPAssumed: c.PHPSource == "default", ComparisonStyle: c.ComparisonStyle, TypeCheck: c.TypeCheck, Rules: c.Rules, Format: c.AnalysisFormat("")}
}

func findRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for d := dir; ; d = filepath.Dir(d) {
		for _, marker := range []string{FileName, "composer.json"} {
			if _, err := os.Stat(filepath.Join(d, marker)); err == nil {
				return d, nil
			}
		}
		if parent := filepath.Dir(d); parent == d {
			return dir, nil
		}
	}
}

// versionRe matches a version in a composer constraint: `7.4`, `8.2.12`
// (the patch is ignored) or a bare major (`5`, `5.*`, `^7`).
var versionRe = regexp.MustCompile(`(\d+)(?:\.(\d+))?`)

// composerPHPRead reads config.platform.php, else the lowest version in require.php.
// phpVersionFileRead reads the version that `.php-version` (phpenv, the
// Symfony CLI and similar tools) pins: its first line, `8.2` or `8.2.12`.
func phpVersionFileRead(read func(string) ([]byte, error)) (phpversion.Version, bool) {
	b, err := read(".php-version")
	if err != nil {
		return 0, false
	}
	line, _, _ := strings.Cut(string(b), "\n")
	if strings.TrimSpace(line) == "" {
		return 0, false
	}
	v, err := phpversion.Parse(line)
	return v, err == nil
}

func composerPHPRead(read func(string) ([]byte, error)) (phpversion.Version, bool) {
	b, err := read("composer.json")
	if err != nil {
		return 0, false
	}
	var c struct {
		Require map[string]string `json:"require"`
		Config  struct {
			Platform map[string]string `json:"platform"`
		} `json:"config"`
	}
	if json.Unmarshal(b, &c) != nil {
		return 0, false
	}
	for _, s := range []string{c.Config.Platform["php"], c.Require["php"]} {
		if s == "" {
			continue
		}
		if v, ok := lowestVersion(s); ok {
			return v, true
		}
	}
	return 0, false
}

// lowestVersion returns the smallest supported version mentioned in a
// composer constraint such as "^7.4 || ^8.0", ">=8.1" or "5.*". A bare
// major stands for its lowest supported minor (5 for 5.3, 7 for 7.0).
func lowestVersion(constraint string) (phpversion.Version, bool) {
	var best phpversion.Version
	for _, m := range versionRe.FindAllStringSubmatchIndex(constraint, -1) {
		if m[0] > 0 && constraint[m[0]-1] == '.' {
			continue // the patch of a version already read
		}
		major := constraint[m[2]:m[3]]
		var v phpversion.Version
		var err error
		if m[4] >= 0 {
			v, err = phpversion.Parse(major + "." + constraint[m[4]:m[5]])
		} else {
			v, err = lowestMinor(major)
		}
		if err != nil {
			continue
		}
		if best == 0 || v < best {
			best = v
		}
	}
	return best, best != 0
}

// lowestMinor returns the lowest supported version of a major version.
func lowestMinor(major string) (phpversion.Version, error) {
	if major == "5" {
		return phpversion.Min, nil
	}
	return phpversion.Parse(major + ".0")
}
