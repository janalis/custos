// Command architecture checks package ownership and inspection completeness.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	phpversion "github.com/janalis/custos/internal/php/version"
	"github.com/janalis/custos/internal/testing/specmd"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("architecture", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "repository root")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	problems, err := check(*root)
	if err != nil {
		fmt.Fprintln(stderr, "architecture:", err)
		return 2
	}
	for _, problem := range problems {
		fmt.Fprintln(stdout, problem)
	}
	if len(problems) > 0 {
		return 1
	}
	fmt.Fprintln(stdout, "architecture: package boundaries and inspection catalogue verified")
	return 0
}

func check(root string) ([]string, error) {
	fixes, err := loadFixes(root)
	if err != nil {
		return nil, err
	}
	expected := map[string]bool{}
	native := map[string]bool{}
	// optionTypes maps RuleID.OPTION to the option's declared type.
	optionTypes := map[string]string{}
	for _, name := range []string{"rules.json", "native-rules.json"} {
		raw, err := os.ReadFile(filepath.Join(root, "internal/inspection/meta", name))
		if err != nil {
			return nil, err
		}
		var facts []struct {
			ID      string `json:"id"`
			Options []struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"options"`
		}
		if err := json.Unmarshal(raw, &facts); err != nil {
			return nil, err
		}
		for _, fact := range facts {
			if expected[fact.ID] {
				return nil, fmt.Errorf("duplicate catalogue ID %s", fact.ID)
			}
			expected[fact.ID] = true
			native[fact.ID] = name == "native-rules.json"
			for _, o := range fact.Options {
				optionTypes[fact.ID+"."+o.Name] = o.Type
			}
		}
	}
	var problems []string
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	ids := map[string]string{}
	constructors := map[string]bool{}
	ruleDirs := map[string]bool{}
	listed := map[string]int{}
	packageDocs := map[string][]string{}
	// Marker methods (Semantic, Flow) by "dir.receiver", and the receiver
	// that declares each rule directory's ID.
	markers := map[string]map[string]bool{}
	idRecv := map[string]string{}
	// Exported semanticquery declarations and the packages that use them.
	shared := map[string]string{}
	users := map[string]map[string]bool{}
	use := func(name, user string) {
		if users[name] == nil {
			users[name] = map[string]bool{}
		}
		users[name][user] = true
	}
	packages := map[string]bool{}
	for _, base := range []string{"internal", "cmd", "pkg"} {
		if _, err := os.Stat(filepath.Join(root, base)); base == "pkg" && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		err := filepath.WalkDir(filepath.Join(root, base), func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.IsDir() && numberedTestFile.MatchString(entry.Name()) {
				rel, _ := filepath.Rel(root, path)
				report("%s: name a test file after what it tests, not a number or a work round", filepath.ToSlash(rel))
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			from := filepath.ToSlash(filepath.Dir(rel))
			if !strings.HasPrefix(from, "internal/inspection/rules/") {
				packages[from] = true
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			imports := map[string]string{}
			for _, im := range file.Imports {
				target, _ := strconv.Unquote(im.Path.Value)
				alias := filepath.Base(target)
				if im.Name != nil {
					alias = im.Name.Name
				}
				imports[alias] = target
				if analysisLayer(from) && systemPackage(target) {
					report("%s: analysis code cannot use %s; adapters own system access", rel, target)
				}
				target = strings.TrimPrefix(target, "github.com/janalis/custos/")
				if (strings.HasPrefix(target, "internal/") || strings.HasPrefix(target, "pkg/")) && !allowed(from, target) {
					report("%s: forbidden dependency on %s", rel, target)
				}
			}
			if sharedPackages[from] {
				declared := map[*ast.Ident]bool{}
				for _, decl := range file.Decls {
					switch decl := decl.(type) {
					case *ast.FuncDecl:
						if decl.Recv == nil && decl.Name.IsExported() {
							shared[from+"."+decl.Name.Name] = rel
							declared[decl.Name] = true
						}
					case *ast.GenDecl:
						for _, spec := range decl.Specs {
							var names []*ast.Ident
							switch spec := spec.(type) {
							case *ast.TypeSpec:
								names = []*ast.Ident{spec.Name}
							case *ast.ValueSpec:
								names = spec.Names
							}
							for _, name := range names {
								if name.IsExported() {
									shared[from+"."+name.Name] = rel
									declared[name] = true
								}
							}
						}
					}
				}
				ast.Inspect(file, func(node ast.Node) bool {
					if id, ok := node.(*ast.Ident); ok && !declared[id] && id.IsExported() {
						use(from+"."+id.Name, from)
					}
					return true
				})
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if sel, ok := node.(*ast.SelectorExpr); ok && directRead(from, imports, sel) {
					report("%s:%d: read files through internal/platform/safeio, not os.%s", rel, fset.Position(sel.Pos()).Line, sel.Sel.Name)
				}
				if sel, ok := node.(*ast.SelectorExpr); ok {
					if x, ok := sel.X.(*ast.Ident); ok && sharedPackages[strings.TrimPrefix(imports[x.Name], "github.com/janalis/custos/")] {
						use(strings.TrimPrefix(imports[x.Name], "github.com/janalis/custos/")+"."+sel.Sel.Name, from)
					}
				}
				if strings.HasPrefix(from, "internal/inspection/rules/") && spanSourceSlice(node) {
					report("%s:%d: take a node's source with ctx.Text, not a slice of Src", rel, fset.Position(node.Pos()).Line)
				}
				if strings.HasPrefix(from, "internal/inspection/rules/") && oneEditFix(node) {
					report("%s:%d: build a one-edit fix with astquery.EditFix, DeleteFix, RiskyEditFix or LazyEditFix", rel, fset.Position(node.Pos()).Line)
				}
				if strings.HasPrefix(from, "internal/inspection/") && versionOrdering(node, imports) {
					report("%s:%d: compare PHP versions with AtLeast or Below", rel, fset.Position(node.Pos()).Line)
				}
				return true
			})
			isRule := strings.HasPrefix(from, "internal/inspection/rules/")
			if isRule {
				ruleDirs[from] = true
				if file.Doc != nil {
					packageDocs[from] = append(packageDocs[from], strings.Join(strings.Fields(file.Doc.Text()), " "))
				}
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if isRule {
					if shared := copiedHelper(fset, fn); shared != "" {
						report("%s:%d: %s copies %s; call it instead", rel, fset.Position(fn.Pos()).Line, fn.Name.Name, shared)
					}
					if fn.Name.Name == "init" {
						report("%s: inspections cannot register through init", rel)
					}
					if constructor(fn, imports) {
						constructors[from] = true
					}
					if recv := receiver(fn); recv != "" && (fn.Name.Name == "Semantic" || fn.Name.Name == "Flow") {
						if markers[from+"."+recv] == nil {
							markers[from+"."+recv] = map[string]bool{}
						}
						markers[from+"."+recv][fn.Name.Name] = true
					}
					if fn.Name.Name == "ID" && fn.Recv != nil && fn.Body != nil {
						ast.Inspect(fn.Body, func(node ast.Node) bool {
							ret, ok := node.(*ast.ReturnStmt)
							if !ok || len(ret.Results) != 1 {
								return true
							}
							lit, ok := ret.Results[0].(*ast.BasicLit)
							if !ok || lit.Kind != token.STRING {
								return true
							}
							id, _ := strconv.Unquote(lit.Value)
							if previous := ids[id]; previous != "" {
								report("%s: duplicate inspection ID %s (also %s)", rel, id, previous)
							}
							ids[id] = from
							idRecv[from] = receiver(fn)
							if filepath.Base(from) != strings.ToLower(id) {
								report("%s: directory must be lowercase ID %s", rel, id)
							}
							if !expected[id] {
								report("%s: unknown inspection ID %s", rel, id)
							}
							return true
						})
					}
				}
				if from == "internal/inspection/catalogue" && fn.Name.Name == "All" {
					ast.Inspect(fn.Body, func(node ast.Node) bool {
						call, ok := node.(*ast.CallExpr)
						if !ok {
							return true
						}
						sel, ok := call.Fun.(*ast.SelectorExpr)
						if !ok || sel.Sel.Name != "New" {
							return true
						}
						name, ok := sel.X.(*ast.Ident)
						if !ok {
							return true
						}
						target := strings.TrimPrefix(imports[name.Name], "github.com/janalis/custos/")
						if strings.HasPrefix(target, "internal/inspection/rules/") {
							listed[target]++
						}
						return true
					})
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for id := range expected {
		owner := ids[id]
		if owner == "" {
			report("%s: inspection implementation missing", id)
			continue
		}
		if !constructors[owner] {
			report("%s: New constructor missing", id)
		}
		if listed[owner] != 1 {
			report("%s: catalogue must construct inspection exactly once (got %d)", id, listed[owner])
		}
		spec, err := os.ReadFile(filepath.Join(root, "specs", id+".md"))
		if err != nil {
			report("%s: specification missing", id)
		} else {
			for _, problem := range specProblems(string(spec), ruleKind(markers[owner+"."+idRecv[owner]])) {
				report("%s: %s", id, problem)
			}
			for _, problem := range specConventions(string(spec), native[id], fixes, id) {
				report("%s: %s", id, problem)
			}
			for _, heading := range missingSpecHeadings(string(spec)) {
				report("%s: specification section %q missing; use the headings of specs/_TEMPLATE.md", id, heading)
			}
		}
		if m := specMechanics.Find(spec); m != nil {
			report("%s: specification describes behavior only; move %q to the rule's NOTES.md", id, m)
		}
		checkPackageDoc(report, id, owner, native[id], packageDocs[owner])
		fixtures, err := os.ReadDir(filepath.Join(root, owner, "testdata"))
		hasPHP := false
		for _, fixture := range fixtures {
			name := fixture.Name()
			if fixture.IsDir() {
				checkFixed(report, filepath.Join(root, owner, "testdata"), owner, name+"/composer.fixed.json")
				name += "/composer.config.json"
			} else if strings.HasSuffix(name, ".php") {
				hasPHP = true
				checkFixed(report, filepath.Join(root, owner, "testdata"), owner, name)
			}
			checkFixtureName(report, owner, name)
			if strings.HasSuffix(name, ".json") {
				checkSidecar(report, filepath.Join(root, owner, "testdata"), owner, name, id, optionTypes)
			}
		}
		if err != nil || !hasPHP {
			report("%s: own PHP fixtures missing", id)
		}
	}
	for owner := range ruleDirs {
		found := false
		for _, dir := range ids {
			if dir == owner {
				found = true
			}
		}
		if !found {
			report("%s: rule directory has no inspection ID", owner)
		}
	}
	for owner := range constructors {
		if listed[owner] != 1 {
			report("%s: constructor is absent or repeated in catalogue", owner)
		}
	}
	for owner := range listed {
		if !constructors[owner] {
			report("%s: catalogue references missing constructor", owner)
		}
	}
	for name, rel := range shared {
		if len(users[name]) == 0 {
			report("%s: %s has no user outside tests; delete it", rel, name[strings.LastIndexByte(name, '.')+1:])
		}
		if len(users[name]) == 1 {
			for user := range users[name] {
				if strings.HasPrefix(user, "internal/inspection/rules/") {
					report("%s: %s is used only by %s; keep it in that rule", rel, name[strings.LastIndexByte(name, '.')+1:], user)
				}
			}
		}
	}
	if doc, err := os.ReadFile(filepath.Join(root, "docs/contributing/architecture.md")); err == nil {
		for _, pkg := range undocumentedPackages(string(doc), packages) {
			report("%s: package missing from the ownership table of docs/contributing/architecture.md", pkg)
		}
	}
	sort.Strings(problems)
	return problems, nil
}

// undocumentedPackages returns the packages that the ownership table of
// the architecture document neither lists as a row nor names, in
// backquotes, in the row of their closest listed ancestor.
func undocumentedPackages(doc string, packages map[string]bool) []string {
	rows := map[string]string{}
	for _, line := range strings.Split(doc, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		key, text, _ := strings.Cut(line[3:], "`")
		rows[key] = text
	}
	var missing []string
	for pkg := range packages {
		if _, ok := rows[pkg]; ok {
			continue
		}
		owner := ""
		for key := range rows {
			if strings.HasPrefix(pkg, key+"/") && len(key) > len(owner) {
				owner = key
			}
		}
		rel := strings.TrimPrefix(pkg, owner+"/")
		if owner == "" || !strings.Contains(rows[owner], "`"+rel+"`") && !strings.Contains(rows[owner], "`"+rel[strings.LastIndexByte(rel, '/')+1:]+"`") {
			missing = append(missing, pkg)
		}
	}
	return missing
}

// checkPackageDoc requires every package comment of a rule package to
// open with the sentence naming its inspection, and at least one to exist.
func checkPackageDoc(report func(string, ...any), id, owner string, native bool, docs []string) {
	kind := ""
	if native {
		kind = "native "
	}
	want := fmt.Sprintf("Package %s implements the %s%s inspection.", filepath.Base(owner), kind, id)
	if len(docs) == 0 {
		report("%s: package comment missing; start it with %q", owner, want)
	}
	for _, doc := range docs {
		if doc != want && !strings.HasPrefix(doc, want+" ") {
			report("%s: package comment must start with %q", owner, want)
		}
	}
}

// fixtureMarkup is the finding markup of a fixture, which its .fixed file
// leaves out.
var fixtureMarkup = regexp.MustCompile(`</?(?:error|warning|weak_warning|info)(?:\s[^>]*)?>|<caret>`)

// checkFixed rejects a .fixed file that only restates its fixture: the same
// text once markup and whitespace are left out, which is what the fixture
// test already requires when there is no .fixed file.
func checkFixed(report func(string, ...any), dir, owner, name string) {
	if !strings.Contains(name, ".fixed.") {
		return
	}
	fixed, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return // a directory case without one
	}
	src, err := os.ReadFile(filepath.Join(dir, strings.Replace(name, ".fixed.", ".", 1)))
	norm := func(b []byte) string {
		return strings.Join(strings.Fields(fixtureMarkup.ReplaceAllString(string(b), "")), " ")
	}
	if err == nil && norm(src) == norm(fixed) {
		report("%s/testdata/%s: the fixes leave the fixture unchanged; delete the .fixed file", owner, name)
	}
}

// retiredFixtureNames are fixture names replaced by the documented scheme:
// findings in basic.php, code that must not be reported in
// false-positives*.php.
var retiredFixtureNames = map[string]string{
	"positive": "basic",
	"negative": "false-positives",
	"valid":    "false-positives",
}

func checkFixtureName(report func(string, ...any), owner, name string) {
	base := name
	for _, suffix := range []string{".fixed.php", ".php", ".json"} {
		if strings.HasSuffix(base, suffix) {
			base = strings.TrimSuffix(base, suffix)
			break
		}
	}
	if use, ok := retiredFixtureNames[base]; ok {
		report("%s/testdata/%s: rename the fixture to %s", owner, name, use)
	}
}

// checkSidecar rejects fixture settings that only restate the defaults: an
// empty sidecar, empty options or the default PHP version.
func checkSidecar(report func(string, ...any), dir, owner, name, id string, optionTypes map[string]string) {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return // a manifest case without settings
	}
	var cfg map[string]json.RawMessage
	if err := json.Unmarshal(raw, &cfg); err != nil {
		report("%s/testdata/%s: invalid sidecar: %v", owner, name, err)
		return
	}
	if len(cfg) == 0 {
		report("%s/testdata/%s: empty sidecar; delete it", owner, name)
	}
	if options, ok := cfg["options"]; ok {
		var set map[string]any
		if json.Unmarshal(options, &set) == nil && len(set) == 0 {
			report("%s/testdata/%s: empty options; remove the key", owner, name)
		}
		for key, value := range set {
			if _, quoted := value.(string); !quoted {
				continue
			}
			full := key // RuleID.OPTION sets an option of a with rule
			if !strings.Contains(key, ".") {
				full = id + "." + key
			}
			if t := optionTypes[full]; t == "bool" || t == "int" {
				report("%s/testdata/%s: option %s is of type %s; write it unquoted, as in custos.json", owner, name, key, t)
			}
		}
	}
	if php, ok := cfg["php"]; ok {
		var version string
		if json.Unmarshal(php, &version) == nil {
			if v, err := phpversion.Parse(version); err == nil && v == phpversion.Default {
				report("%s/testdata/%s: php %q is the default; remove the key", owner, name, version)
			}
		}
	}
}

// ruleKind is the spec front matter kind a rule's marker methods call for:
// flow when it needs project-local callable summaries, semantic when it
// needs the project symbol index, syntax otherwise.
func ruleKind(marker map[string]bool) string {
	switch {
	case marker["Flow"]:
		return "flow"
	case marker["Semantic"]:
		return "semantic"
	}
	return "syntax"
}

var (
	specKind = regexp.MustCompile(`(?m)^kind:[ \t]*(\S*)`)
	// optionLabel is a Detection, Exceptions or Fix item label: rule pages
	// and `custos explain` show options without them.
	optionLabel = regexp.MustCompile(`\b[DEF]\d+[a-z]?\b`)
	tableRule   = regexp.MustCompile(`^\|[\s:|-]*\|$`)
)

// specProblems checks a spec against its rule's code and the authoring
// guide (docs/contributing/adding-a-rule.md): its kind matches the rule's
// marker methods, and its Options section, which users read, neither
// refers to D/E/F labels nor leaves a table without rows.
func specProblems(spec, kind string) []string {
	var problems []string
	got := ""
	if m := specKind.FindStringSubmatch(spec); m != nil {
		got = m[1]
	}
	if got != kind {
		problems = append(problems, fmt.Sprintf("specification kind %q, code calls for %q", got, kind))
	}
	options := specmd.Section(spec, "Options")
	if label := optionLabel.FindString(options); label != "" {
		problems = append(problems, fmt.Sprintf("specification Options refers to %s; describe the behavior in words", label))
	}
	table, rows := false, 0
	for _, line := range strings.Split(options, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case tableRule.MatchString(line):
			table = true
		case table && strings.HasPrefix(line, "|"):
			rows++
		}
	}
	if table && rows == 0 {
		problems = append(problems, "specification Options has an empty table; write None.")
	}
	if !exceptionLabel.MatchString(specmd.Section(spec, "Exceptions (no report)")) {
		problems = append(problems, "specification Exceptions lists no numbered case (E1, E2, …)")
	}
	return problems
}

// exceptionLabel is the label of a case in a specification's Exceptions
// section, as specs/_TEMPLATE.md numbers them (E1, E2, …).
var exceptionLabel = regexp.MustCompile(`\bE\d+[a-z]?\b`)

// nativeOpener starts the Divergences section of every native specification
// (specs/_TEMPLATE.md).
const nativeOpener = "Native custos inspection, independently specified; no EA counterpart or EA conformance requirement."

// specNeeds are the values the front matter's needs list may hold
// (specs/_TEMPLATE.md).
var specNeeds = map[string]bool{"names": true, "index": true, "hierarchy": true, "types": true, "flow": true, "stubs": true, "composer": true}

var (
	specNeedsLine = regexp.MustCompile(`(?m)^needs:[ \t]*\[([^\]]*)\]`)
	specMin53     = regexp.MustCompile(`(?m)^php:.*\bmin:[ \t]*"5\.3"`)
)

// loadFixes reads which rules offer a quick-fix, as the generated rule
// descriptions record it from the fixtures (make rules-doc). A tree
// without them (a test layout) checks no Fix section.
func loadFixes(root string) (map[string]bool, error) {
	raw, err := os.ReadFile(filepath.Join(root, "internal/inspection/meta/descriptions.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var descs map[string]struct {
		Fix bool `json:"fix"`
	}
	if err := json.Unmarshal(raw, &descs); err != nil {
		return nil, fmt.Errorf("descriptions.json: %w", err)
	}
	fixes := map[string]bool{}
	for id, d := range descs {
		fixes[id] = d.Fix
	}
	return fixes, nil
}

// specConventions returns where spec departs from the conventions of
// specs/_TEMPLATE.md that the published pages and the tools rely on: the
// section order, the needs values, the lowest PHP version left implicit, a
// native rule's Divergences opener, and a Fix section that agrees with the
// fixtures (fixes nil: not checked).
func specConventions(spec string, native bool, fixes map[string]bool, id string) []string {
	var problems []string
	at := map[string]int{}
	for i, line := range strings.Split(spec, "\n") {
		if h, ok := strings.CutPrefix(strings.TrimRight(line, " \t\r"), "## "); ok && at[h] == 0 {
			at[h] = i + 1
		}
	}
	last := ""
	for _, h := range specHeadings {
		if at[h] == 0 {
			continue
		}
		if last != "" && at[h] < at[last] {
			problems = append(problems, fmt.Sprintf("specification section %q comes before %q; follow the order of specs/_TEMPLATE.md", h, last))
		}
		last = h
	}
	if m := specNeedsLine.FindStringSubmatch(spec); m != nil {
		for _, need := range strings.Split(m[1], ",") {
			if need = strings.TrimSpace(need); need != "" && !specNeeds[need] {
				problems = append(problems, fmt.Sprintf("specification needs %q; use the values of specs/_TEMPLATE.md", need))
			}
		}
	}
	if specMin53.MatchString(spec) {
		problems = append(problems, `specification php.min "5.3" is the lowest supported version; leave it empty`)
	}
	if native && !strings.HasPrefix(strings.Join(strings.Fields(specmd.Section(spec, "Divergences")), " "), nativeOpener) {
		problems = append(problems, "specification Divergences must start with: "+nativeOpener)
	}
	for line := range strings.SplitSeq(specmd.Section(spec, "PHP versions"), "\n") {
		line = strings.TrimSpace(line)
		if specNoGating[line] {
			problems = append(problems, fmt.Sprintf("specification PHP versions says %q; write: No gating.", line))
		} else if m := specAndLater.FindStringSubmatch(line); m != nil {
			problems = append(problems, fmt.Sprintf("specification PHP versions says %q; write: Requires PHP %s or later.", line, m[1]))
		}
	}
	if fix, ok := fixes[id]; ok {
		none := strings.HasPrefix(strings.TrimSpace(specmd.Section(spec, "Fix")), "None")
		if fix && none {
			problems = append(problems, "specification Fix says None, but the fixtures show a quick-fix")
		} else if !fix && !none {
			problems = append(problems, "specification Fix describes a quick-fix the fixtures never apply; write None.")
		}
	}
	return problems
}

// numberedTestFile matches test files named after a sequence or a work
// round (`parser_2_test.go`, `round19_test.go`, `followup2_test.go`).
var numberedTestFile = regexp.MustCompile(`(_\d+|^round\d+|followup\d+)(_internal)?_test\.go$`)

// specNoGating are the synonyms of the "No gating." line a PHP versions
// section uses for a rule every supported version runs.
var specNoGating = map[string]bool{
	"No version restriction.": true, "Diagnostics have no PHP-version restriction.": true,
	"Diagnostics have no gating.": true, "Reporting has no version restriction.": true,
	"Diagnostics have no restriction.": true, "No PHP-version restriction.": true,
	"No version gating.": true, "No restriction.": true,
}

// specAndLater is the synonym of the "Requires PHP X.Y or later." line.
var specAndLater = regexp.MustCompile(`^PHP (\d\.\d+) and later\.$`)

// specHeadings are the sections every specification has, spelled as in
// specs/_TEMPLATE.md: the rule reference renders some of them by title, so
// a section under another title never reaches the published page.
var specHeadings = []string{"Summary", "Detection", "Exceptions (no report)", "Report", "Fix", "Options", "PHP versions", "Examples", "Divergences"}

// missingSpecHeadings returns the template headings spec lacks.
func missingSpecHeadings(spec string) []string {
	lines := map[string]bool{}
	for _, line := range strings.Split(spec, "\n") {
		lines[strings.TrimRight(line, " \t\r")] = true
	}
	var missing []string
	for _, heading := range specHeadings {
		if !lines["## "+heading] {
			missing = append(missing, heading)
		}
	}
	return missing
}

// versionOrdering reports an ordering comparison (<, <=, >, >=) with a
// constant of the PHP version package: inspections write
// v.AtLeast(phpversion.PHP80) or v.Below(phpversion.PHP80) instead, one
// spelling for every version gate.
func versionOrdering(node ast.Node, imports map[string]string) bool {
	bin, ok := node.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch bin.Op {
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
	default:
		return false
	}
	for _, side := range []ast.Expr{bin.X, bin.Y} {
		if sel, ok := side.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && imports[x.Name] == "github.com/janalis/custos/internal/php/version" {
				return true
			}
		}
	}
	return false
}

// receiver returns the type name of a method's receiver, or "".
func receiver(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return ""
	}
	typ := fn.Recv.List[0].Type
	if star, ok := typ.(*ast.StarExpr); ok {
		typ = star.X
	}
	if id, ok := typ.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// sharedPackages hold the queries several rules share (syntax, flow and
// semantic); a query only one rule uses belongs in that rule.
var sharedPackages = map[string]bool{
	"internal/inspection/astquery":      true,
	"internal/inspection/flowquery":     true,
	"internal/inspection/semanticquery": true,
}

// specMechanics matches implementation detail a spec must not carry
// (docs/contributing/adding-a-rule.md): analysis budgets, repository paths
// (a glob such as **/testdata/** in an option default is not one) and Go
// source files. A rule about a budget of its own (a configured limit)
// names it otherwise.
var specMechanics = regexp.MustCompile(`(?i)\banalysis[- ]budgets?\b|\bbudget exhaustion\b|\b(?:internal|cmd|tools)/[a-z]|(?:^|[\s\x60(])testdata/|\b[a-z_]+\.go\b`)

func allowed(from, to string) bool {
	within := func(prefix string) bool { return to == prefix || strings.HasPrefix(to, prefix+"/") }
	if within("pkg") && !strings.HasPrefix(from, "pkg/") {
		return false // the public API wraps the internals, never the reverse
	}
	switch {
	case from == "pkg/custos/ast":
		return within("internal/php/syntax")
	case strings.HasPrefix(from, "pkg/"):
		return within("internal/cli") || within("internal/inspection/analysis") || within("internal/inspection/meta") || within("internal/inspection/pattern") || within("internal/diagnostic") || within("internal/php") || within("internal/semantic/types") || within("pkg/custos/ast")
	case strings.HasPrefix(from, "internal/php/"):
		return within("internal/php")
	case from == "internal/format":
		return within("internal/php")
	case from == "internal/format/editorconfig":
		return false // standard library only
	case strings.HasPrefix(from, "internal/semantic/"):
		return within("internal/php") || within("internal/semantic")
	case from == "internal/diagnostic":
		return within("internal/php")
	case from == "internal/diagnostic/markup":
		return within("internal/diagnostic") && to != "internal/diagnostic/markup"
	case from == "internal/fixing":
		return within("internal/php") || within("internal/diagnostic")
	case from == "internal/inspection/meta":
		return within("internal/diagnostic")
	case from == "internal/inspection/analysis":
		return within("internal/php") || within("internal/semantic") || within("internal/diagnostic") || within("internal/inspection/meta")
	case from == "internal/inspection/astquery":
		return within("internal/php") || within("internal/diagnostic")
	case from == "internal/inspection/flowquery":
		return within("internal/php") || within("internal/inspection/astquery")
	case strings.HasPrefix(from, "internal/inspection/rules/"):
		return within("internal/php") || within("internal/format") || within("internal/semantic") || within("internal/diagnostic") || within("internal/inspection/analysis") || within("internal/inspection/meta") || within("internal/inspection/astquery") || within("internal/inspection/flowquery") || within("internal/inspection/semanticquery") || within("internal/inspection/phpunit")
	case from == "internal/inspection/pattern":
		// Custom rules resolve names and types as the rules do.
		return within("internal/php") || within("internal/semantic") || within("internal/diagnostic") || within("internal/inspection/analysis") || within("internal/inspection/meta") || within("internal/inspection/astquery") || within("internal/inspection/semanticquery")
	case from == "internal/inspection/catalogue":
		return within("internal/inspection/analysis") || within("internal/inspection/rules")
	case strings.HasPrefix(from, "internal/inspection/"):
		return within("internal/php") || within("internal/semantic") || within("internal/diagnostic") || within("internal/inspection/analysis") || within("internal/inspection/meta") || within("internal/inspection/astquery") || within("internal/inspection/flowquery")
	case from == "internal/editor/mcp":
		return within("internal/platform/safeio") || within("internal/format") || within("internal/php") || within("internal/semantic") || within("internal/diagnostic") || within("internal/fixing") || within("internal/project") || within("internal/output/diff") || within("internal/inspection/analysis") || within("internal/inspection/meta")
	case strings.HasPrefix(from, "internal/project"):
		// Orchestration: never the adapters, the catalogue, the rules or
		// the test harnesses; the adapters hand it the inspection list.
		return within("internal/project") || within("internal/php") || within("internal/semantic") || within("internal/diagnostic") || within("internal/fixing") || within("internal/format") || within("internal/platform") || within("internal/inspection/analysis") || within("internal/inspection/meta") || within("internal/inspection/pattern")
	case strings.HasPrefix(from, "internal/output/"):
		return within("internal/diagnostic") || within("internal/php") || within("internal/inspection/meta")
	case strings.HasPrefix(from, "internal/platform/"):
		return within("internal/platform")
	case from == "internal/editor/lsp":
		return within("internal/platform/safeio") || within("internal/php") || within("internal/format") || within("internal/semantic") || within("internal/diagnostic") || within("internal/fixing") || within("internal/project") || within("internal/inspection/analysis") || within("internal/inspection/catalogue") || within("internal/inspection/meta")
	case from == "internal/cli":
		return !within("internal/testing")
	case strings.HasPrefix(from, "internal/testing/"):
		return !within("internal/cli") && !within("internal/editor")
	case strings.HasPrefix(from, "cmd/"):
		return within("internal/cli")
	default:
		// A new package states what it may use.
		return false
	}
}

// analysisLayer reports packages that turn source text into findings and
// edits: they compute, and adapters supply whatever comes from the system.
func analysisLayer(from string) bool {
	for _, prefix := range []string{"internal/php", "internal/semantic", "internal/inspection", "internal/diagnostic", "internal/fixing", "internal/format"} {
		if from == prefix || strings.HasPrefix(from, prefix+"/") {
			return true
		}
	}
	return false
}

// directRead reports whether sel opens or reads a file with package os
// outside the platform and test-support packages: production reads go
// through safeio, which bounds their size and refuses non-regular files.
func directRead(from string, imports map[string]string, sel *ast.SelectorExpr) bool {
	x, ok := sel.X.(*ast.Ident)
	if !ok || imports[x.Name] != "os" || strings.HasPrefix(from, "internal/platform/") || strings.HasPrefix(from, "internal/testing/") {
		return false
	}
	switch sel.Sel.Name {
	case "ReadFile", "Open", "OpenFile":
		return true
	}
	return false
}

// systemPackage reports standard packages reaching the filesystem, the
// network, processes or the environment.
func systemPackage(path string) bool {
	switch path {
	case "os", "syscall", "plugin", "net", "net/http", "net/rpc", "net/smtp":
		return true
	}
	return strings.HasPrefix(path, "os/") || strings.HasPrefix(path, "net/http/") || strings.HasPrefix(path, "net/rpc/")
}

func constructor(fn *ast.FuncDecl, imports map[string]string) bool {
	if fn.Name.Name != "New" || fn.Recv != nil {
		return false
	}
	if len(fn.Type.Params.List) != 0 || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return false
	}
	result, ok := fn.Type.Results.List[0].Type.(*ast.SelectorExpr)
	if !ok || result.Sel.Name != "Rule" {
		return false
	}
	qualifier, ok := result.X.(*ast.Ident)
	return ok && imports[qualifier.Name] == "github.com/janalis/custos/internal/inspection/analysis"
}
