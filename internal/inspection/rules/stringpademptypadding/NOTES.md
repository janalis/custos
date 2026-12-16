# StringPadEmptyPadding implementation notes

## Budgets and limits

- Behind each argument, at most 8 plain variable-to-variable copies are
  followed (`maxCopies`). An argument whose literal value is still behind a
  copy at that point is treated as possibly changed, so the call is not
  reported: at the limit the rule leans toward silence.
