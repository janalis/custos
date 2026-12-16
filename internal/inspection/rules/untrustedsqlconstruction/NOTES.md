# UntrustedSqlConstruction implementation notes

## Budgets and limits

- The structural walk through definitions and operands of the query stops at
  depth 16 (`maxDepth`). A part still tainted at that depth counts as
  tainted, so the call is reported: at the limit the rule leans toward
  reporting.
- Taint comes from the shared flow summary (`flow.SQL`); a part the summary
  does not taint is never walked.
