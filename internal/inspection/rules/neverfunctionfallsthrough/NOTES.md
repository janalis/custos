# NeverFunctionFallsThrough implementation notes

## Budgets and limits

- The scan for an explicit exit visits at most 256 nodes. When it runs out,
  the result is unknown and the function is not reported: at the limit the
  rule leans toward silence. It runs before the proof that every path
  terminates, so it bounds that proof too.
