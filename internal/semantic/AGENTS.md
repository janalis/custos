# Semantic ownership

`names`, `types`, `index`, `infer`, `flow` and embedded `stubs`: resolution,
declarations, inheritance, inference, narrowing, and bounded value/state
analysis with project-local callable summaries (`flow`); `wire`: the binary
form of semantic values in caches kept between runs (each package encodes
its own types, and a field added to an encoded type needs its codec);
`readmap`: the typed concurrent map for caches stored once per key and read
by every worker; `complexity`: bounded, model-based callable cost estimates
and the algorithm facts the Complexity rules filter (`wire/wiretest` helps
codec round-trip tests). Production code may import this root and `internal/php`;
never import inspections or adapters.
Keep inference environment caches, flow snapshots and symbol-index
synchronization within their owning packages.

Inference is split by environment, expressions, operators, members, calls,
variables, conditions, guards and invalidation. Extend the appropriate file
with focused coverage and hot-path benchmarks. Move embedded assets together
with their package and update generator defaults when paths change.
