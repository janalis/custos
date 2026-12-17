# Test support

`conformance` runs the rules against their own fixtures (`make fixtures`) and,
from a local upstream checkout, against upstream cases (`make conformance`):
findings are matched on severity and range, fixes are applied in one pass and
compared ignoring whitespace. Never store or print upstream messages or
expected fixed source (see `docs/contributing/clean-room.md`). Fixture format:
`docs/contributing/fixtures.md`.

`specmd` reads the sections, front matter and example blocks of
`specs/<ID>.md` for the documentation generators and the spec example test,
so both find the same examples.

`ruletest` builds one-rule engines (`ruletest.Engine`) and checks snippet
cases for rule tests; use it rather than a local engine helper.

`testbudget.Of(d)` scales timing limits with machine load; hard performance
budgets belong in `make bench`.

`phpcache.Do` keeps the result of running a PHP binary on a test input in
`.cache/php-results`, keyed by the binary's exact version and the input:
tests that check behavior against real PHP go through it instead of
starting a process per case on every run. `phpcache.Run` is
`exec.Command(php, args...).CombinedOutput()` for scripts whose output
depends only on PHP and the arguments (seed `mt_rand`; no time): it keeps
successful runs, keyed also by `php.ini` and the loaded extensions unless
`-n` is given.
