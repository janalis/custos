# UntrustedHeaderValue implementation notes

## Budgets and limits

- The proof that a tainted header value is inert (it cannot carry a line
  break) walks its operands and reaching definitions to depth 32
  (`maxDepth`, proofs.go). Past that depth the value is not proven inert, so
  the call is reported: at the limit the rule leans toward reporting.
- Taint itself comes from the shared flow summary (`flow.Header`); this rule
  only removes the reports it can prove harmless.
