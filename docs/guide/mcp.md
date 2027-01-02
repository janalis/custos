# AI agents (MCP)

Run `custos mcp` to expose PHP analysis and navigation to an MCP client.
The default transport is stdio. custos reads PHP as data; it never executes
PHP, Composer scripts or shell commands requested by source or PHPDoc.
Conversation history belongs to the agent host; checkpoints keep analysis
evidence across server restarts.

## Claude Code

The repository is a Claude Code plugin marketplace. Its `custos` plugin,
developed in [janalis/custos-claude-plugin](https://github.com/janalis/custos-claude-plugin),
gives Claude the MCP tools below and reports custos findings for each PHP
file Claude edits:

```sh
claude plugin marketplace add janalis/custos
claude plugin install custos@custos
```

The plugin runs `custos` from your `PATH`, from the directory Claude Code
starts in; the workspace root is then chosen as described below. To use a
Composer installation instead, set `CUSTOS_PROJECT_LAUNCHER=1` in Claude
Code's environment, for example in the `env` of `~/.claude/settings.json`:
the plugin then runs `vendor/bin/custos` next to the nearest
`composer.json` above that directory, searched no higher than the git root
or your home directory; outside your home directory, only that directory
itself is searched. The edit hook starts this search from the edited
file's directory when it is inside Claude Code's current working directory,
and may go up to that one, so each package of a monorepo uses its own
launcher; files under a `vendor` directory or in a git submodule use the
launcher of the current working directory. That runs code from the
repository as soon as Claude Code starts in it, so turn it on only for
repositories you trust.

After each `Edit`, `MultiEdit` or `Write` of a `.php` file, a hook runs
`custos analyse` on that file and passes its findings to Claude: all of
them the first time Claude edits the file in a session, then only the
findings that were not there before, at most 40 lines at a time. Findings
are matched by rule and message, since edits move lines; when a finding
repeats and its count rose, every occurrence is listed after a line saying
how many are new. The hook needs `jq`, and stays silent when there is
nothing new. What it reported is kept in a private directory under
`TMPDIR`, removed when the session ends, or after 7 days without use for a
session that did not end cleanly.

With `CUSTOS_CROSS_FILE=1`, the hook also analyzes the whole project, as
`custos.json` configures it, and reports the findings that appeared in
other files since the previous edit, such as callers of a function whose
signature changed. Anything that changed those files in between counts
too: a command Claude ran, a `git checkout`, or your own editor. A hook
records the project's findings in the background when the session starts;
until that is done, or after Claude changes directory, an edit only
records the project's findings for the next one. On a project of 2,000
files, this adds about 3 seconds to each edit of a PHP file.

The plugin also declares the [language server](./editors), but Claude Code
runs a single language server per file extension: while another plugin,
such as `php-lsp`, handles `.php`, the custos one does not start, and the
hook still reports findings. Restart Claude Code after installing.

## Local client setup

Configure your client's MCP process entry, adapting its configuration format:

```json
{
  "mcpServers": {
    "custos": {
      "command": "/absolute/path/to/custos",
      "args": ["mcp", "--root", "/absolute/path/to/project"]
    }
  }
}
```

With Composer, use the consuming project's launcher:

```json
{
  "mcpServers": {
    "custos": {
      "command": "/absolute/path/to/project/vendor/bin/custos",
      "args": ["mcp"]
    }
  }
}
```

The workspace root is chosen by the first of these that applies:

1. an explicit `--workspaces` file or `--root` flag;
2. the Composer launcher: its own path and the project's manifest identify
   the consuming project, even when the client starts it from a nested or
   unrelated working directory. Custom `vendor/bin` paths and symlinked
   package installations work, and a `CUSTOS_BINARY` override does not
   change this;
3. the [project root](./configuration#project-root) found from the working
   directory, as for a global installation.

The launcher preserves the working directory. A root found automatically is
registered as the workspace `default`. A `--workspaces` file may omit a
default; callers must then pass `workspaceId`.

custos tests SDK client connections over stdio and Streamable HTTP for the
SDK-supported protocol revisions. These are protocol tests, not
certification of a particular agent application's integration.

## UTCP clients

A client of the [Universal Tool Calling Protocol](https://www.utcp.io) can use
the same server through its MCP plugin, such as `@utcp/mcp` for the TypeScript
client. There is no separate UTCP server: add an `mcp` call template to the
client's configuration.

```json
{
  "manual_call_templates": [{
    "name": "php",
    "call_template_type": "mcp",
    "config": {
      "mcpServers": {
        "custos": {
          "transport": "stdio",
          "command": "/absolute/path/to/custos",
          "args": ["mcp", "--root", "/absolute/path/to/project"],
          "timeout": 120
        }
      }
    }
  }]
}
```

Tools are named after the manual and the server, as in
`php.custos.custos_analyze`. The `timeout`, in seconds, matches the longest
call custos allows; the TypeScript client gives up after 30 by default. Keep
the client open between calls: a prepared fix plan is lost when it closes the
stdio server.

For a [remote server](#remote-deployment), replace the `custos` entry:

```json
{
  "transport": "http",
  "url": "http://127.0.0.1:8765/mcp",
  "headers": { "Authorization": "Bearer ${CUSTOS_TOKEN}" },
  "timeout": 120
}
```

The client prefixes variables with the manual's name, so this one reads the
token from the environment variable `php_CUSTOS_TOKEN`.

A failed call, such as one with an unknown checkpoint, returns the error
message as text instead of an object; the client does not raise an error.

This setup was tested with `@utcp/sdk` and `@utcp/mcp` 1.2.0. The Python
plugin `utcp-mcp` 1.2.0 cannot load the custos tools: it rejects MCP tools
that declare no output schema, although MCP makes that schema optional.

## Tools

| Tool | Use |
|---|---|
| `custos_workspace` | Authorized workspaces, effective settings (PHP version and its source, `typeCheck`, flow settings, the format preset `auto` resolves to and its source, rule overrides), provenance and checkpoints; `workspaceId` lists one. A workspace whose configuration does not load has an `error` instead of settings. |
| `custos_analyze` | Relative paths or a PHP buffer, optionally in complexity mode; returns a checkpoint ID and counts by severity, rule and file. |
| `custos_findings` | Filter by rule, severity and file or directory; page findings, excerpts, byte ranges and fix choices. |
| `custos_rules` | Rule explanations, options, PHP thresholds and suppressions, searched by words or rule ID. |
| `custos_symbols` | Project and vendor declarations with PHP-style signatures, filtered by kind and scope. |
| `custos_type` | Native and PHPDoc-aware expression types at a line and column, or a byte offset. |
| `custos_prepare_fixes` | Selected fixes or bounded iterative fixes; previews and a plan ID. |
| `custos_apply_fixes` | Apply a disk plan once and return file outcomes and fresh analysis. |
| `custos_checkpoints` | List, resume or delete the caller's checkpoints. |
| `custos_format` | Run the formatter: list its changes, preview them as diffs or write them. |

Analyze first, then pass `checkpointId` to the findings and navigation
tools. Positions use zero-based byte offsets and one-based lines and rune
columns; `custos_type` accepts either a `line` and `column` or an `offset`.
Each result is one JSON text block. Keep filters unchanged when passing
`nextCursor` as the next call's `cursor`.

Rule IDs match in any case, as on the command line and in `custos.json`. A
findings `path` selects one file or everything
below a directory. Symbol search ranks an exact name first, then a whole
trailing segment such as a short class or method name, then other matches,
with project declarations before vendor ones; `scope` is `project`,
`vendor` or `all`, and defaults to `project` when no query is given.

### What is analyzed

Project configuration, excludes, suppression comments, the baseline and PHP
version gates apply, as on the command line. Symlinks are never followed. A
requested path that is one, or a PHP file under an analyzed path that is one,
is rejected. A requested file is read as PHP whatever its extension
(`bin/console`). Other symlinks that may lead to PHP code are skipped, under the
vendor directory too, like vendor files too large or impossible to parse:
`custos_analyze` lists them under `limitations` because types declared there
stay unknown. The Composer-installed `janalis/custos` package is left out of
the index.

A checkpoint is `complete: false` when a file could not be read or parsed,
or where a check could not finish its proof, as in the
[analysis status](./cli#analysis-status) of `custos analyse`. Its
`incomplete` list gives the first 20 such places, with their reason, and
`incompleteTotal` counts them all. No finding there does not mean no
problem.

With `complexity: true`, `custos_analyze` works like
[`custos analyse --complexity`](./cli#complexity-analysis): it checks only
the Complexity rules the configuration leaves enabled, and adds one
`ComplexityEstimate` finding per function, method, closure or arrow
function, with its modeled time and auxiliary space. The baseline does not
hide those estimates, and a project scope too large or impossible to parse
marks the checkpoint incomplete. Checkpoints, including the one
`custos_apply_fixes` returns, keep the mode.

A supplied buffer is analyzed instead of the disk file of the same path: its
declarations replace that file's, and the rest of the semantic context comes
from the captured disk snapshot. Runtime declarations and ambiguous symbols
can limit type precision.

### Fixes

Select findings by their `id` and fixes by their zero-based index:

```json
{
  "checkpointId": "returned-checkpoint-id",
  "choices": [{ "findingId": "0", "fix": 0 }]
}
```

A finding's `riskyFixes` lists the indexes of its risky fixes: they rest on
a documented assumption about the code. Choosing one by index applies it.

Alternatively, set `iterative` to true, optionally restricting `path` or
`rule`. Like `custos fix`, iterative fixing leaves risky fixes out unless
`allowRisky` is true. Pass the returned `planId` to `custos_apply_fixes`. A plan built
from a supplied buffer can be previewed but never written to disk.

Preview pages show a diff per file and its exact edits, as line replacements
for iterative plans; large replacements are split into text chunks with byte
offsets. `textBase64` is the authoritative chunk payload, including for
source bytes that are not valid UTF-8; `text` is a readable preview.

Applying a plan checks that the checkpoint inputs are unchanged, rejects
conflicts and unparsable output, serializes the server's writes, and
atomically replaces each file with its permissions preserved. Failures are
reported per file; an application is not a multi-file transaction. The
checkpoint of an applied plan is replaced by the analysis returned with the
outcomes.

### Formatting

`custos_format` lays out the configured paths, or the given `paths`, as
`custos format` does with the workspace's format configuration
(`custos.json`, `.editorconfig` files and the other tools' configuration),
leaving out the files `format.exclude` lists. `summary` counts the files that are or would be `changed`, those with only
lines too long for formatting to fix (`tooLong`, with `report_long_lines`),
and those `unchanged` and `skipped`. Its `mode` is:

- `check` (the default): one item per change, with its position, rule
  (`format.<setting>`), message, `severity` and `fixable`, as
  `custos format --report json` lists them, and one item per file left as
  written with the reason in `skipped` (syntax errors, a format-ignore
  comment) and the `format.skipped` rule, at `error` severity;
- `preview`: one unified diff per file that would change;
- `apply`: writes the formatted files. It needs write access, writes each
  file only while it still holds the bytes it formatted, as applying a fix
  plan does, and returns the counts, the files that failed or were skipped,
  and a fresh analysis.

External editors do not share the server's write lock, so coordinate edits
while applying a plan. custos rechecks each file right before replacing it,
but operating systems offer no portable compare-and-swap rename against an
editor writing at the same time.

## Limits

| Limit | Value |
|---|---|
| Page size | 20 items by default, up to 100, and under 32 KiB |
| Project snapshot | 10,000 files and 64 MiB, held in memory |
| Vendor files | 100,000 files and 1 GiB, read for their declarations and a hash, not kept |
| Concurrent calls | one operation at a time; 16 calls in all, running or waiting, then callers are told to retry |
| Call duration | 2 minutes; cancellation is checked between bounded file operations |
| Fix plans | 20 at a time, 100 files each, 64 MiB of captured source and output in all; a plan expires after ten minutes or after one application attempt |
| Checkpoints | 20 and 64 MiB of evidence per identity and workspace; 1,000 and 64 MiB in all; kept seven days |
| Source snapshots in memory | two, 64 MiB in all; the least recently used is evicted first |
| Workspaces | 64 configured workspaces, 256 bearer credentials |

## Checkpoints

Every tool call checks that its checkpoint still matches the workspace.
While the server holds the checkpoint's snapshot, a file whose size and
modification time are unchanged is trusted, unless it was modified within
two seconds of the analysis; any other file is hashed again. A changed,
added or removed input makes the checkpoint stale, and the error names the
first paths: analyze again. Unchanged vendor declarations are reused by
later analyses of the same workspace.

Checkpoints are stored under `custos/mcp` in the operating system's user
cache directory, or in the directory given by `--storage` or the workspaces
file. It must be private and outside every workspace root. The evidence
includes findings, fingerprints, input hashes and manifests; syntax trees,
supplied buffers, credentials and fixes are not stored. Checkpoints older
than seven days are removed at startup, including those of other workspace
roots sharing the directory.

An evicted disk snapshot is rebuilt when needed; an evicted buffer needs a
new analysis. Resuming after a restart hashes the configuration, the
discovered files and every semantic input, vendor declarations included.
Changed inputs make the evidence stale; rebuilt findings also reveal rules
that behave differently after a server update. Corrupt records are ignored.
Checkpoints do not restore an agent's conversation.

## Remote deployment

HTTP requires authentication: bearer credentials, OAuth, or both, set in a
private `--workspaces` file. Stdio callers use the identity `local`.

A bearer credential is stored as the SHA-256 digest of its token. Generate a
strong random token outside the repository, compute its digest, and give the
token to your client through its secret storage, never in a URL.

```json
{
  "default": "app",
  "storage": "/private/custos-checkpoints",
  "hosts": ["127.0.0.1:8765"],
  "origins": [],
  "workspaces": [{
    "id": "app",
    "root": "/srv/app",
    "readers": ["agent-a"],
    "writers": ["agent-a"]
  }],
  "credentials": [{
    "sha256": "replace-with-64-hex-character-token-digest",
    "identity": "agent-a",
    "expires": "YYYY-MM-DDT00:00:00Z",
    "scopes": ["custos:read", "custos:write"]
  }]
}
```

```sh
custos mcp --workspaces /private/mcp.json --http 127.0.0.1:8765
```

Send `Authorization: Bearer YOUR_TOKEN` to `/mcp`. There is no
unauthenticated HTTP mode. Host headers are checked against `hosts`, and a
nonempty Origin header must match `origins`. A page of one of these origins
can call the server from a browser: custos answers its preflight requests and
sends the CORS headers. HTTP sessions are stateless, so
a session ID cannot grant access. Checkpoints and plans are only available to
the identity and workspace that created them. Writes also require the
workspace's write permission and the `custos:write` scope.

The server warns at startup about credentials that have expired. On an
interrupt or SIGTERM it lets running calls finish for up to ten seconds.

### Workspaces file

Unknown keys are rejected.

| Key | Meaning |
|---|---|
| `workspaces` | List of `{id, root, readers, writers}`; `readers` and `writers` are identities. |
| `default` | ID of the workspace used when a call gives no `workspaceId`. |
| `storage` | Checkpoint directory, as `--storage`. |
| `hosts` | Allowed Host headers. |
| `origins` | Allowed Origin headers, for clients in a browser. |
| `publicUrl` | HTTPS URL of the server, ending in `/mcp`; required for public binding and OAuth. |
| `credentials` | Bearer credentials: `sha256` (64 hex characters), `identity`, `expires` (required, such as `2030-06-30T00:00:00Z`), `scopes` (must include `custos:read`). |
| `oauth` | External-provider OAuth; see below. |

For public binding, supply `--tls-cert` and `--tls-key`, a `publicUrl`, and
explicit `hosts` and `origins`. The example above binds loopback. TLS
termination, certificate management and network access policy belong to the
deployment operator.

### OAuth

custos can accept tokens from an external OAuth provider:

```json
{
  "publicUrl": "https://custos.example/mcp",
  "hosts": ["custos.example"],
  "origins": ["https://agent.example"],
  "oauth": {
    "issuer": "https://identity.example",
    "introspection": "https://identity.example/oauth/introspect",
    "audience": "https://custos.example/mcp",
    "clientIdEnv": "CUSTOS_INTROSPECTION_CLIENT",
    "clientSecretEnv": "CUSTOS_INTROSPECTION_SECRET"
  },
  "workspaces": [{
    "id": "app",
    "root": "/srv/app",
    "readers": ["https://identity.example#subject-123"],
    "writers": []
  }]
}
```

The provider owns login, consent, client registration and token issuance.
`issuer`, `introspection` and `publicUrl` must be HTTPS URLs, `audience` must
equal `publicUrl`, and the introspection client ID and secret are read from
the environment variables named by `clientIdEnv` and `clientSecretEnv`.
custos publishes protected-resource metadata at
`/.well-known/oauth-protected-resource` and its `/mcp` variant.
Introspection uses HTTPS, a bounded response and no redirects. Tokens must be
active, unexpired, issued for the audience and scoped for `custos:read`. The
identity is the issuer followed by `#` and the token's subject. The example
has no default workspace, so calls must name one.
