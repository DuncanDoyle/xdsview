# Phase 10 — Listeners-Only Parse (Complete)

**Completed:** 2026-11-30 (merge and tag `v0.8.0` wait on the owner)
**Range:** 1b88377..<head at merge>

## Summary
For kgwctl's offline bundle analysis (E16, #33):
- One listener entry that doesn't decode costs only itself, in both modes. A `null` or empty entry is skipped too. The other listeners keep their IDs at their dump position, and each skip gives a dump-wide `listener-skipped` warning that names the would-be ID.
- `parser.Options.ListenersOnly` reads listeners and filter chains only: no HCM, route config or ECDS. The snapshot says so (`Snapshot.ListenersOnly`), and text output says `HTTP connection manager not read`.
- The last listener section is used; `Coverage.Listeners` is its position.
- Full mode fails closed after a skip: the ECDS section map is unknown, and route config sources get a `listenersSkipped` provenance gap.

## Sub-phases (phase record only)
| Sub-phase | Kind | Issues | Description |
|---|---|---|---|
| none | — | #33 | one change, no sub-phases |

## Reviews
- `reviews/design-codex.md` — 7 findings: 7 accepted, 0 rejected, 0 deferred
- `reviews/phase-codex.md` — 8 findings: 8 accepted
- `reviews/phase-r2-codex.md` — 4 findings: 4 accepted
- `reviews/phase-r3-codex.md` — 2 findings (P3): 2 accepted; no P1 or P2

## Waivers
none

## Deliverables
- `pkg/envoy/model`: `Snapshot.ListenersOnly`, `Coverage.Listeners`, `WarnListenerSkipped`.
- `pkg/envoy/parser`: `Options.ListenersOnly`, per-entry listener decode, last-section rule.
- `pkg/envoy/provenance`: `ReasonListenersSkipped`.
- `pkg/envoy/render`: the not-read text.
- krp JSON goldens: each gains `coverage.listeners`.
- Benchmark, largest corpus dump (170 KB): full 0.82 ms/op, 1.06 MB, 2440 allocs; listeners-only 0.51 ms/op, 0.85 MB, 126 allocs.
- No new dependencies.

## Deviations from the design
- The provenance gap keys on the last listener section in `Coverage.Sections` being `partial`, so a skipped HCM or inline route config also counts (design §3.3, as built).
- The gap also stays on bootstrap sources (round 1, finding 1).

## Notes for later phases
- Source compatibility holds for keyed struct literals only (D-024). A consumer test that lists every model field needs the two new ones.
- Listener warnings now follow the warnings of later route and ECDS sections.
- `Parse` still reads the whole dump into memory; streaming decode is out of scope.

## Deferred / open
- A krp flag for listeners-only mode — not needed by any consumer yet.
