# UntrustedShellCommand implementation notes

## Budgets and limits

- The walk through nested expressions and reaching values that looks for an
  injectable part stops at depth 16 (`maxDepth`). A tainted part still
  unresolved at that depth counts as injectable, so the call is reported: at
  the limit the rule leans toward reporting.
- Taint comes from the shared flow summary (`flow.Shell`); a part the summary
  does not taint is never walked.
