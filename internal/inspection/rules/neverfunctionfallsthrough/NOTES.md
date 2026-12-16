# NeverFunctionFallsThrough implementation notes

## Budgets and limits

- Two walks over the body each visit at most 256 nodes: the scan for an
  explicit exit and the proof that every path terminates (`terminates`).
  When either runs out, the result is unknown and the function is not
  reported: at the limit the rule leans toward silence.
