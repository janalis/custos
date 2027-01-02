# Editors (LSP)

`custos lsp` is a language server that speaks LSP over stdio. Run it
**alongside** your main PHP language server (Intelephense, Phpactor…): custos
adds diagnostics and code actions, and answers hover, go-to-definition and
workspace symbol requests from the types and declarations its rules use.

What it offers:

- diagnostics as you type, for the open files;
- quick-fixes (`quickfix` code actions), resolved lazily when the client
  supports it. A risky quick-fix, which rests on a documented assumption
  about the code, ends in *(risky)* and is never the preferred one;
- *Suppress … for this statement*: inserts `// @custos-ignore <Rule>`
  above the statement. It is only offered when it silences exactly that
  finding;
- `source.fixAll.custos`: apply every quick-fix in the file, for example on
  save. Like `custos fix`, it leaves risky quick-fixes out unless the
  `allowRisky` setting is `true`, and it is not offered when nothing else
  is left. An editor asking for this kind by name gets the fixes of the
  text as it is, even before its diagnostics are updated;
- document and range formatting (`textDocument/formatting`,
  `textDocument/rangeFormatting`), as [`custos format`](./formatting) lays out the
  file;
- the commands `custos.fixFile` (argument: the document URI) and
  `custos.fixRule` (arguments: the document URI and a rule ID), which apply
  the quick-fixes of an open document;
- hover (`textDocument/hover`): the type inferred for the expression under
  the cursor, reading PHPDoc, and its native type when that differs;
- go to definition (`textDocument/definition`): the declaration of the
  class, function, constant, method or class constant under the cursor, in
  the project or its vendor directory. Builtin declarations have none;
- workspace symbols (`workspace/symbol`): the classes, interfaces, enums,
  methods (named `Class::method`), functions and constants of the project
  and its vendor directory whose name contains the query, exact and
  short-name matches first and the project's own before its
  dependencies', at most 200. An empty query lists the project's own
  declarations only, at most 2000.

Hover and definition read the workspace index once it is built; before
that, or when no enabled rule reads it, they know the builtins and the
document's own declarations only, and workspace symbols lists nothing.

Diagnostics follow your typing with a short delay (150 ms). Once you pause
for a second, the server updates the cross-file flow summaries of the edited
files in the background, with those of the files whose summaries read a
declaration the edit changed (a class, its subclasses, a function or a
constant), and re-checks the other open files when the summaries changed or
the edit changed a declaration other files see. With complexity rules enabled, it updates the project view they read
at that pause too, analyzing again only the edited functions, the functions
whose calls the edit resolves differently (a method added, renamed or
overridden, a parent class changed), and their callers: until then, an edited file's complexity findings come from its own
text, and a finding that depends on a helper in another file may appear or
go away once the view is updated. Saving a file updates the project index and re-checks the other open
files. When the client supports dynamic file watchers, the server also
watches `**/*.php` and folders as they come and go, so changes made outside
the editor (a `git checkout`, generated code, a folder renamed) reach the
index, leaving out what `paths` and `exclude` leave out, and the [baseline](./suppressing#baseline)
file, so regenerating it takes effect at once. The server starts from the
declarations the command line [keeps between runs](./cli#paths) and parses
only the files that changed since. With `flow.order` set, it also summarizes
the cross-file flow in the order the last run saved, and saves its own.

## Settings

The server uses the first workspace folder and finds the
[project root](./configuration#project-root) from it, like the CLI does from
its start directory. It reads `custos.json` there and applies the project
baseline, so the editor shows the same findings as `custos analyse`. A
baseline it cannot read is ignored with a warning, and every finding shows.

Editors may override settings with `initializationOptions`, or later with
the `settings` of `workspace/didChangeConfiguration`, which replace them.
Both take the shape of [`custos.json`](./configuration) with these limits:

- `php`, `comparisonStyle`, `typeCheck`, `shortOpenTag` and `flow` replace the project
  values;
- a `rules` entry overrides the project's entry for that rule field by
  field: `{"severity": "error"}` keeps the project's `enabled` and options;
- `paths`, `exclude`, `baseline`, `format` and the custom rules are
  ignored: they stay the project's choice;
- `allowRisky` (editor only, default `false`): `true` lets fix-all and the
  fix commands apply risky quick-fixes, like `custos fix --allow-risky`.

When the configuration cannot be loaded as the server starts (an invalid
`custos.json` or custom rule file, an unsupported setting), the server
starts all the same, shows the error, and neither analyzes nor formats
until the configuration is fixed: a file fixed takes effect when the client
watches files for the server (otherwise, or for a custom rule file not
named `*.json`, restart it; a `custos.json` above the workspace, on the
next change in it), settings when the client sends them again.

When the client watches files for the server, editing `custos.json`, a
custom rule file, or the PHP or PHPUnit version that `composer.json`,
`.php-version` or PHPUnit's configuration (`phpunit.xml`,
`phpunit.dist.xml`, `phpunit.xml.dist`) sets takes effect without a
restart. So does a `custos.json` or `composer.json` created in the
workspace folder when the project root was found in a folder above it: the
root moves to the workspace (one created in a folder between them, outside
the workspace, is not reported to the server and takes a restart).

Formatting follows the project's format configuration (`custos.json`,
`.editorconfig` files and the other tools' configuration), as `custos format`
does, and ignores the editor's tab size and indentation options, so that
the editor and the command line write the same layout. Range formatting
applies the changes within the selected lines, the indentation of the first
one included; a change that reaches outside them, such as an array rewritten
as a whole, is left out. A file `format.exclude`
lists, or one the formatter leaves as written (syntax errors, a
format-ignore comment), gets no edit; the reason is logged.

When a document's [analysis status](./cli#analysis-status) changes (complete,
or incomplete with other reasons), the server sends an informational
`window/logMessage` naming the reasons. It adds no diagnostic.

## Neovim (0.11+)

```lua
vim.lsp.config('custos', {
  cmd = { 'custos', 'lsp' },
  filetypes = { 'php' },
  root_markers = { 'custos.json', 'composer.json', '.git' },
})
vim.lsp.enable('custos')
```

To apply all fixes on save, ask for them and wait for the answer before the
file is written (`vim.lsp.buf.code_action` with `apply` does not wait: its
edit would reach the buffer after the write):

```lua
vim.api.nvim_create_autocmd('BufWritePre', {
  pattern = '*.php',
  callback = function(ev)
    local client = vim.lsp.get_clients({ bufnr = ev.buf, name = 'custos' })[1]
    if not client then return end
    local params = vim.lsp.util.make_range_params(0, client.offset_encoding)
    params.context = { only = { 'source.fixAll.custos' }, diagnostics = {} }
    local res = client:request_sync('textDocument/codeAction', params, 2000, ev.buf)
    for _, action in ipairs(res and res.result or {}) do
      vim.lsp.util.apply_workspace_edit(action.edit, client.offset_encoding)
    end
  end,
})
```

## Helix

In `languages.toml`:

```toml
[language-server.custos]
command = "custos"
args = ["lsp"]

[[language]]
name = "php"
language-servers = ["intelephense", "custos"]   # keep your main server first
```

## VS Code

Use a generic LSP client extension and point it at `custos lsp` for the
`php` language. Or wrap it in a minimal extension built on
`vscode-languageclient`:

```ts
const client = new LanguageClient('custos', 'custos', {
  command: 'custos', args: ['lsp'], transport: TransportKind.stdio,
}, { documentSelector: [{ scheme: 'file', language: 'php' }] });
await client.start();
```

With `TransportKind.stdio`, the client appends `--stdio` to the arguments;
`custos lsp` accepts it.

## PhpStorm and other JetBrains IDEs

Install the [LSP4IJ](https://plugins.jetbrains.com/plugin/23257-lsp4ij)
plugin, then add a language server with the command `custos lsp`, mapped to
PHP files.

## Sublime Text

With the [LSP](https://packagecontrol.io/packages/LSP) package, in
*Preferences › Package Settings › LSP › Settings*:

```json
{
  "clients": {
    "custos": {
      "enabled": true,
      "command": ["custos", "lsp"],
      "selector": "source.php"
    }
  }
}
```

## Emacs (lsp-mode)

`lsp-mode` can run custos as an add-on next to your main PHP server:

```elisp
(with-eval-after-load 'lsp-mode
  (lsp-register-client
   (make-lsp-client :new-connection (lsp-stdio-connection '("custos" "lsp"))
                    :activation-fn (lsp-activate-on "php")
                    :add-on? t
                    :server-id 'custos)))
```

## Claude Code

The custos plugin for Claude Code declares the language server, and
reports findings after each edit even when another PHP language server
handles `.php`; see [AI agents](./mcp#claude-code).

## Composer installs

If custos is installed with Composer, use `vendor/bin/custos` (or its
absolute path) as the command instead of `custos`.
