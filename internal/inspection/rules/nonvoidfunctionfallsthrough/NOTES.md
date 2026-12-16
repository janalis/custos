# NonVoidFunctionFallsThrough implementation notes

## Budgets and limits

- Deciding whether the body can reach its end visits at most 512 statements
  (`budget` in `fallsThrough`). Past that, the body is treated as not falling
  through, so a very large function is not reported: at the limit the rule
  leans toward silence.
