# Phase 13 — Skipped Listeners Unknown (Complete)

**Completed:** 2026-12-20, branch `duncandoyle/listenersUncounted` (PR #38, merged in `bdeb8b0`). Released as `v0.10.0` (2026-12-22).
**Range:** bcb32b7..HEAD of `duncandoyle/listenersUncounted`

## Summary
For #35 (kgwctl, E16): `Coverage.SkippedListenersUnknown` (JSON `coverage.skippedListenersUnknown`) is true when `dynamic_listeners` or `static_listeners` of the listener section at `Coverage.Listeners` is present but not a list. The `listener-skipped` warnings are then a lower bound, and kgwctl `bundle analyze` can report the skipped count as unknown without matching warning text. Omitted, `null` and empty lists never set it, and neither do single skipped entries, which each have their own warning.

## Sub-phases (phase record only)
| Sub-phase | Kind | Issues | Description |
|---|---|---|---|
| none | | | |

## Reviews
- `reviews/design-codex.md`: 4 findings (3 P2, 1 P3), 4 accepted; they led to design r2 (scope to the section the parser used, name `SkippedListenersUnknown`)
- `reviews/phase-codex.md`: 5 findings (3 P2, 2 P3), 5 accepted
- `reviews/phase-r2-codex.md`: 2 findings (2 P2, docs), 2 accepted
- `reviews/phase-r3-codex.md`: 2 findings (2 P2, docs wording), 2 accepted; the two one-phrase fixes were not reviewed again

## Waivers
none. The phase was implemented before the owner approved design r2, while the owner was away. The owner approved design r2 on 2026-12-20, after reading the design.

## Deliverables
- `pkg/envoy/model/envoy.go`: `Coverage.SkippedListenersUnknown`
- `pkg/envoy/parser/parser.go`: sets it for the section at `Coverage.Listeners`
- `pkg/envoy/parser/skipped_unknown_test.go`; fixture `testdata/fixtures/listener-list-unreadable` with text and JSON goldens
- README JSON table; D-027
- No new dependencies. JSON additive (`omitempty`, `schemaVersion` stays `v1alpha2`); an unkeyed `model.Coverage` literal no longer compiles

## Notes for later phases
- The flag covers only the section the parser used (D-024). Choosing between sections stays the consumer's call from `Coverage.Sections`.

## Deferred / open
- Done: program update (E16 edge status and the xdsview contract row) through the program session; after the tag it was told the release and notice kgwctl#27.
- Done: #35 closed on merge, with a comment naming the root cause and commit.
