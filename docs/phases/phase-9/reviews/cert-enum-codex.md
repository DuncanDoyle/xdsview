# Review — certainty enum check and wrapper docs, patch v0.7.3 (Codex)

**Scope:** `e77a1e1..34ee88c` (branch `duncandoyle/certEnum`)
**Reviewer:** codex (default model), read-only
**Date:** 2026-11-29
**Cross-model:** yes (author anthropic)

Local file links made relative; reviewer text otherwise unchanged.

**Safe for v0.7.3, including kgwctl's default module path.** I found no runtime bug or valid claim newly dropped.

- **P2 · correctness** — [design.md:311](../design.md) still lists only the certainty cap. Its rule 3 description omits enum validation for both fields, so the design no longer fully describes which claims Compose drops.
- **P2 · correctness** — [compose.go:21](../../../../pkg/envoy/provenance/compose.go) says *every* wrapped claim would appear twice. D-023 allows a wrapper to drop claims, so only claims retained by the wrapper and accepted in both runs can appear twice. Both comments state the replacement rule correctly.
- **P3 · correctness** — [compose_test.go:117](../../../../pkg/envoy/provenance/compose_test.go) tests a negative claim certainty, an oversized index certainty, and a valid enum value over the link cap. All three would still pass if the cap check moved first. A claim certainty above `Exact` would pin the intended diagnostic precedence.

The check is correctly placed after pointer normalization and the existing subject and evidence checks, and before the cap and Ref registration. `RouteSource.IndexCertainty` is the only assertion field of this type. Zero remains valid for an unset index certainty, and the index marker can still be `Exact` on an `Inferred` claim.

The kgateway emitter uses declared constants, and I found no invalid certainty values in existing fixtures or goldens. The Go API and JSON shape stay the same. A custom kgwctl module emitting a previously accepted out-of-range value will now lose that claim and receive a `claim-dropped` warning.

I read the architecture guidelines from the local `origin/main` checkout after the GitHub fetch failed. Test results are the author's.

## Triage

| # | Finding | Dimension | Decision |
|---|---|---|---|
| 1 | Design rule 3 omits the enum check | correctness | accept: design §rule 3 lists it, marked as added in `v0.7.3` |
| 2 | "every wrapped claim" overstates: only claims the wrapper keeps repeat | correctness | accept: comment says "each claim the wrapper keeps" |
| 3 | Test doesn't pin check order against the cap check | correctness | accept: a link at `Certainty(9)`, also over its cap, must report "not a known certainty" |
