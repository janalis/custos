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
