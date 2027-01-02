package lsp

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/semantic/index"
)

const navigationLib = `<?php
namespace App;

const ANSWER = 42;

function helper(): int { return 1; }

class User {}

/** @method int magic() */
class Repo
{
    const LIMIT = 10;

    /** @return User|null */
    public function find(int $id): ?object { return null; }
}

class Sub extends Repo
{
    public function again() { return parent::find(1) ?? self::LIMIT; }
}

interface Shape {}

enum Suit {}

$anonymous = new class {};
`

const navigationMain = `<?php
namespace App\Main;

use App\Repo;
use function App\helper;
use const App\ANSWER;
use App\Missing;
use App\{User as Account};
use function App\{helper as h};
use const App\{ANSWER as A};

$repo = new Repo();
$found = $repo->find(1);
$repo->magic();
helper();
\App\helper();
echo ANSWER, \App\ANSWER, Repo::LIMIT, Repo::NOPE;
strlen('x');
echo PHP_EOL;
$repo->prop;
self::find(1);
$unknown;
/** @param int[] $l */
function ids(array $l) { return $l; }
`

// openText opens text at path in s, as didOpen does, and returns its URI.
func openText(s *Server, path, text string) string {
	uri := pathURI(path)
	s.mu.Lock()
	s.docs[uri] = &document{uri: uri, path: path, text: []byte(text), lines: syntax.NewLineIndex([]byte(text))}
	s.mu.Unlock()
	return uri
}

// at is the position of the nth occurrence (from 0) of marker in text,
// shifted by shift bytes.
func positionOf(t *testing.T, uri, text, marker string, n, shift int) positionParams {
	t.Helper()
	offset := -1
	for i := 0; i <= n; i++ {
		next := strings.Index(text[offset+1:], marker)
		if next < 0 {
			t.Fatalf("no %q #%d", marker, n)
		}
		offset += next + 1
	}
	var p positionParams
	p.TextDocument.URI = uri
	p.Position.Line, p.Position.Character = syntax.NewLineIndex([]byte(text)).UTF16Column(uint32(offset + shift))
	return p
}

func TestDefinitionAndHover(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib.php")
	writeTestFile(t, lib, navigationLib)
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("no index wanted")
	}
	s.buildIndex()
	main := filepath.Join(dir, "main.php")
	uri := openText(s, main, navigationMain)
	libLine := func(marker string) int {
		before, _, found := strings.Cut(navigationLib, marker)
		if !found {
			t.Fatalf("no %q in the library", marker)
		}
		return strings.Count(before, "\n")
	}
	for _, tc := range []struct {
		marker string
		n      int
		want   string // declaration in lib.php, "" for none
	}{
		{"Repo;", 0, "class Repo"},
		{"helper;", 0, "function helper"},
		{"ANSWER;", 0, "const ANSWER"},
		{"Missing", 0, ""},
		{"User as", 0, "class User"},
		{"helper as", 0, "function helper"},
		{"ANSWER as", 0, "const ANSWER"},
		{"Repo()", 0, "class Repo"},
		{"find(1)", 0, "public function find"},
		{"magic()", 0, "class Repo"},
		{"helper()", 0, "function helper"},
		{"helper()", 1, "function helper"},
		{"ANSWER,", 0, "const ANSWER"},
		{"ANSWER,", 1, "const ANSWER"},
		{"LIMIT", 0, "const LIMIT"},
		{"NOPE", 0, ""},
		{"strlen", 0, ""},
		{"PHP_EOL", 0, ""},
		{"prop", 0, ""},
		{"self", 0, ""},
		{"find(1)", 1, ""},
		{"\n\n", 0, ""},
	} {
		got := s.definitionNow(positionOf(t, uri, navigationMain, tc.marker, tc.n, 0))
		switch {
		case tc.want == "" && got != nil:
			t.Errorf("%s #%d: %+v, want none", tc.marker, tc.n, got)
		case tc.want == "":
		case got == nil:
			t.Errorf("%s #%d: no definition", tc.marker, tc.n)
		case got.URI != pathURI(lib) || got.Range.Start.Line != libLine(tc.want):
			t.Errorf("%s #%d: %+v, want line %d of %s", tc.marker, tc.n, got, libLine(tc.want), lib)
		}
	}
	// In the library itself: parent and self name the classes around.
	libURI := openText(s, lib, navigationLib)
	for marker, want := range map[string]string{"find(1)": "public function find", "LIMIT;": "const LIMIT"} {
		if got := s.definitionNow(positionOf(t, libURI, navigationLib, marker, 0, 0)); got == nil || got.Range.Start.Line != libLine(want) {
			t.Errorf("%s: %+v", marker, got)
		}
	}

	// Hover: the PHPDoc type, and the native one when it differs.
	h := s.hoverNow(positionOf(t, uri, navigationMain, "$l;", 0, 0))
	if h == nil || h.Contents.Kind != "plaintext" || h.Contents.Value != "int[]\nnative: array" {
		t.Fatalf("hover: %+v", h)
	}
	s.hoverMarkdown = true
	h = s.hoverNow(positionOf(t, uri, navigationMain, "$l;", 0, 0))
	if h == nil || h.Contents.Kind != "markdown" || h.Contents.Value != "```php\nint[]\n```\nnative: `array`" {
		t.Fatalf("markdown hover: %+v", h)
	}
	if h := s.hoverNow(positionOf(t, uri, navigationMain, "1);", 0, 0)); h == nil || h.Contents.Value != "```php\nint\n```" {
		t.Fatalf("literal hover: %+v", h)
	}
	// The variable an assignment writes has the assigned value's type.
	if h := s.hoverNow(positionOf(t, uri, navigationMain, "$found", 0, 0)); h == nil || h.Contents.Value != "```php\nnull|object\n```" {
		t.Fatalf("assigned variable: %+v", h)
	}
	for _, marker := range []string{"$unknown", "\n\n"} {
		if h := s.hoverNow(positionOf(t, uri, navigationMain, marker, 0, 1)); h != nil {
			t.Errorf("%q: %+v", marker, h)
		}
	}
	var closed positionParams
	closed.TextDocument.URI = "file:///nowhere.php"
	if s.hoverNow(closed) != nil || s.definitionNow(closed) != nil {
		t.Fatal("a document not open has a hover or a definition")
	}

	// A declaration whose file changed or went away since it was indexed
	// has no location.
	s.mu.Lock()
	delete(s.docs, libURI)
	s.mu.Unlock()
	writeTestFile(t, lib, "<?php\n")
	if got := s.definitionNow(positionOf(t, uri, navigationMain, "Repo()", 0, 0)); got != nil {
		t.Fatalf("shortened file: %+v", got)
	}
	if err := os.Remove(lib); err != nil {
		t.Fatal(err)
	}
	if got := s.definitionNow(positionOf(t, uri, navigationMain, "Repo()", 0, 0)); got != nil {
		t.Fatalf("removed file: %+v", got)
	}
}

// Without a workspace index (no rule reads one), the document's own
// declarations and the builtins still resolve, over the protocol.
func TestNavigationProtocol(t *testing.T) {
	cl := startServer(t)
	dir := t.TempDir()
	res := cl.call(1, "initialize", map[string]any{"rootUri": pathURI(dir), "capabilities": map[string]any{"textDocument": map[string]any{"hover": map[string]any{"contentFormat": []string{"markdown", "plaintext"}}}}})
	var init struct {
		Capabilities map[string]any `json:"capabilities"`
	}
	if err := json.Unmarshal(res.Result, &init); err != nil || init.Capabilities["hoverProvider"] != true || init.Capabilities["definitionProvider"] != true {
		t.Fatalf("capabilities: %s", res.Result)
	}
	text := "<?php\nclass A { function m(): int { return 1; } }\n(new A)->m();\n"
	uri := pathURI(filepath.Join(dir, "a.php"))
	_ = cl.c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "php", "version": 1, "text": text}})
	res = cl.call(2, "textDocument/definition", positionOf(t, uri, text, "m();", 0, 0))
	var loc location
	if err := json.Unmarshal(res.Result, &loc); err != nil || loc.URI != uri || loc.Range.Start.Line != 1 {
		t.Fatalf("definition: %s", res.Result)
	}
	res = cl.call(3, "textDocument/hover", positionOf(t, uri, text, "m();", 0, 0))
	var h hoverResult
	if err := json.Unmarshal(res.Result, &h); err != nil || h.Contents.Value != "```php\nint\n```" {
		t.Fatalf("hover: %s", res.Result)
	}
	for id, method := range map[int]string{4: "textDocument/hover", 5: "textDocument/definition"} {
		if res := cl.call(id, method, positionOf(t, uri, text, "\n", 0, 0)); res.Error != nil || string(res.Result) != "null" {
			t.Fatalf("%s on nothing: %s %+v", method, res.Result, res.Error)
		}
	}
	if res := cl.call(6, "textDocument/hover", "x"); res.Error == nil || res.Error.Code != codeInvalidParams {
		t.Fatalf("invalid params: %+v", res)
	}
	if res := cl.call(7, "workspace/symbol", map[string]any{"query": "a"}); res.Error != nil || string(res.Result) != "[]" {
		t.Fatalf("symbols without an index: %s %+v", res.Result, res.Error)
	}
	if res := cl.call(8, "workspace/symbol", "x"); res.Error == nil || res.Error.Code != codeInvalidParams {
		t.Fatalf("invalid symbol params: %+v", res)
	}
}

// Without a configuration, nothing is resolved.
func TestNavigationWithoutConfiguration(t *testing.T) {
	s := &Server{docs: map[string]*document{}}
	uri := openText(s, "/x.php", "<?php $a = 1;")
	if s.hoverNow(positionOf(t, uri, "<?php $a = 1;", "$a", 0, 0)) != nil {
		t.Fatal("hover without a configuration")
	}
}

func TestPathURI(t *testing.T) {
	for path, want := range map[string]string{"/srv/a b.php": "file:///srv/a%20b.php", "C:/dir/a.php": "file:///C:/dir/a.php"} {
		if got := pathURI(path); got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceSymbols(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib.php")
	writeTestFile(t, lib, navigationLib)
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if got := s.workspaceSymbols("repo"); len(got) != 0 {
		t.Fatalf("before the index: %+v", got)
	}
	if !s.beginIndexing() {
		t.Fatal("no index wanted")
	}
	s.buildIndex()
	line := func(marker string) int {
		before, _, found := strings.Cut(navigationLib, marker)
		if !found {
			t.Fatalf("no %q in the library", marker)
		}
		return strings.Count(before, "\n")
	}
	type want struct {
		name, container string
		kind, line      int
	}
	for query, wants := range map[string][]want{
		`\App\Repo`:  {{"App\\Repo", "", symbolClass, line("class Repo\n")}, {"App\\Repo::find", "App\\Repo", symbolMethod, line("public function find")}},
		"FIND":       {{"App\\Repo::find", "App\\Repo", symbolMethod, line("public function find")}},
		"magic":      {{"App\\Repo::magic", "App\\Repo", symbolMethod, line("class Repo\n")}},
		"repo::find": {{"App\\Repo::find", "App\\Repo", symbolMethod, line("public function find")}},
		"helper":     {{"App\\helper", "", symbolFunction, line("function helper")}},
		"answer":     {{"App\\ANSWER", "", symbolConstant, line("const ANSWER")}},
		"shape":      {{"App\\Shape", "", symbolInterface, line("interface Shape")}},
		"suit":       {{"App\\Suit", "", symbolEnum, line("enum Suit")}},
		"nothing":    nil,
	} {
		// The best matches first; a class's methods match its name too.
		got := s.workspaceSymbols(query)
		if len(got) < len(wants) || len(wants) == 0 && len(got) != 0 {
			t.Errorf("%s: %+v", query, got)
			continue
		}
		for i, w := range wants {
			g := got[i]
			if g.Name != w.name || g.ContainerName != w.container || g.Kind != w.kind || g.Location.URI != pathURI(lib) || g.Location.Range.Start.Line != w.line {
				t.Errorf("%s #%d: %+v, want %+v", query, i, g, w)
			}
		}
	}
	// Exact names first, and no more than the bound.
	defer func(n, p int) { maxWorkspaceSymbols, maxProjectSymbols = n, p }(maxWorkspaceSymbols, maxProjectSymbols)
	maxWorkspaceSymbols, maxProjectSymbols = 2, 3
	if got := s.workspaceSymbols("app\\user"); len(got) != 1 || got[0].Name != "App\\User" {
		t.Fatalf("exact: %+v", got)
	}
	if got := s.workspaceSymbols("a"); len(got) != 2 {
		t.Fatalf("bound: %+v", got)
	}
	if got := s.workspaceSymbols(""); len(got) != 3 {
		t.Fatalf("empty query bound: %+v", got)
	}
	// A file changed or gone since it was indexed lists nothing.
	writeTestFile(t, lib, "<?php\n")
	if got := s.workspaceSymbols("repo"); len(got) != 0 {
		t.Fatalf("shortened: %+v", got)
	}
	if err := os.Remove(lib); err != nil {
		t.Fatal(err)
	}
	if got := s.workspaceSymbols("repo"); len(got) != 0 {
		t.Fatalf("removed: %+v", got)
	}
}

func TestWorkspaceSymbolsVendor(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "composer.json"), "{}")
	writeTestFile(t, filepath.Join(dir, "src", "Shop.php"), "<?php\nnamespace Shop;\nclass Cart { public function get() {} }\n")
	writeTestFile(t, filepath.Join(dir, "vendor", "acme", "A.php"), "<?php\nnamespace Acme;\nclass Box { public function get() {} }\n")
	s := whiteBox(t, dir, io.Discard, unknownFuncRule{})
	if !s.beginIndexing() {
		t.Fatal("no index wanted")
	}
	s.buildIndex()
	// The project's own declarations come first, however they sort.
	got := s.workspaceSymbols("get")
	if len(got) != 2 || got[0].Name != "Shop\\Cart::get" || got[1].Name != "Acme\\Box::get" {
		t.Fatalf("ranked: %+v", got)
	}
	defer func(n int) { maxWorkspaceSymbols = n }(maxWorkspaceSymbols)
	maxWorkspaceSymbols = 1
	if got := s.workspaceSymbols("get"); len(got) != 1 || got[0].Name != "Shop\\Cart::get" {
		t.Fatalf("bounded: %+v", got)
	}
	// An empty query lists the project's own only.
	for _, sym := range s.workspaceSymbols("") {
		if strings.HasPrefix(sym.Name, "Acme") {
			t.Fatalf("vendor in empty query: %+v", sym)
		}
	}
	// The list is reused while the index keeps its revision, rebuilt after.
	first := s.symbols
	s.workspaceSymbols("box")
	if s.symbols != first {
		t.Fatal("rebuilt on the same revision")
	}
	s.index.Add(&index.FileSymbols{Path: "untitled:Untitled-1", Classes: []*index.Class{{FQN: "Draft"}}})
	if got := s.workspaceSymbols("draft"); len(got) != 0 || s.symbols == first {
		t.Fatalf("unsaved buffer listed, or list kept: %+v", got)
	}
	// A list built from an index no longer in use is not kept.
	old := s.index
	s.symbolEntries(index.New(nil))
	if s.symbols != nil && s.symbols.ix != old {
		t.Fatal("list of another index kept")
	}
	// A new index lets the list of the old one go.
	if !s.beginIndexing() {
		t.Fatal("no index wanted")
	}
	s.buildIndex()
	if s.symbols != nil {
		t.Fatal("list of the replaced index kept")
	}
}
