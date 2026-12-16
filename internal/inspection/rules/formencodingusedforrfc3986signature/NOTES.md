# FormEncodingUsedForRfc3986Signature implementation notes

## Budgets and limits

- The walk through nested literal query data stops at depth 8 (`maxDepth`).
  Deeper data proves neither an encoded space nor an emitted pair, so it
  cannot lead to a report: at the limit the rule leans toward silence.
