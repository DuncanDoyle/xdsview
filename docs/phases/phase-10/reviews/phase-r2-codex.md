Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh, status ok)
Scope: phase 10, round 2 (fix round)
Dimensions: correctness
Diff: 6eb3e12..a5a14fe
Timing: on time
Note: local file links in the report were rewritten to repo-relative paths (hygiene test); line numbers dropped.

Phase 10 round 2 has one P1 regression and three P2 findings.

1. **P1 · correctness · An unrelated ECDS filter masks a known inline HCM.** In listeners-only mode, a chain with an ECDS network filter followed by an inline filter whose `typed_config.@type` identifies an HCM now prints `HTTP filters unknown`. The new branch checks for unresolved discovery anywhere in the chain before checking the inline HCM. Before this fix, the same chain printed `HTTP connection manager not read`, as §3.6 specifies. The discovery-only case from round 1 is fixed. Keep the unknown verdict for discovery-only evidence and give an explicitly typed inline HCM precedence. The two renderer tests exercise these cases in separate chains, so both pass with the regression. [render.go:312](../../../../pkg/envoy/render/render.go) · [render_test.go:435](../../../../pkg/envoy/render/render_test.go) · [design.md:116](../../../../docs/phases/phase-10/design.md)

2. **P2 · correctness · A legacy snapshot can still get a gap from a superseded listener section.** The type check fixes the round-1 route-section case. A pre-v0.8 snapshot can also have a partial listener section at position zero followed by a fully parsed listener section that supplied the listeners. With no serialized `Coverage.Listeners`, the index defaults to zero and the partial section still passes the new guard. Every route source then gets a `listenersSkipped` gap based on a section that supplied no listeners. [index.go:585](../../../../pkg/envoy/provenance/index.go) · [design.md:30](../../../../docs/phases/phase-10/design.md)

3. **P2 · correctness · The `Dependencies` API comment contradicts the bootstrap fix.** The comment says a bootstrap subject is “never a gap,” while `merge` now correctly preserves `listenersSkipped` for bootstrap route source blocks. Callers relying on the exported contract can incorrectly discard the gap this fix restores. [index.go:292](../../../../pkg/envoy/provenance/index.go) · [index.go:674](../../../../pkg/envoy/provenance/index.go)

4. **P2 · correctness · The design still understates the full-mode changes.** R9 and D-024 now document the compatibility scope, but the design’s risk table still limits output changes to broken or null listener entries and multiple listener sections. A dropped list can make ECDS mapping unknown, and a skipped HCM or inline route config can add provenance gaps even when every listener entry decodes. The risk table should agree with D-024. [design.md:132](../../../../docs/phases/phase-10/design.md) · [decisions.md:221](../../../../docs/decisions.md)

The exact round-1 cases are addressed. By inspection, reverting the corresponding fixes would break each of the four tests reported by the author. The expanded tests also cover both provenance APIs, no decoded users, HCM-only skips, surviving listener states, last-section selection, the static missing-RDS verdict, and ECDS defaults after a skip. The author reported clean vet and passing tests. I ran `git diff --check` and made no file edits.
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 (P1) | An unrelated ECDS filter masks a known inline HCM | correctness | reviewer | accept | Verified. An inline HCM (no discovery, by name or type) now wins in listeners-only mode; ECDS evidence alone stays unknown. `TestText_ListenersOnly_Mixed`, failed before |
| 2 | An old snapshot can get the gap from a replaced listener section | correctness | reviewer | accept | The rule reads the last listener section in `Coverage.Sections`, as the parser picks it, not `Coverage.Listeners`. `TestListenersSkipped_Superseded`, failed before |
| 3 | `Dependencies` doc says a bootstrap subject is never a gap | correctness | reviewer | accept | Doc names the exception |
| 4 | Design risk table understates full-mode changes | correctness | reviewer | accept | Risk row and §3.3 provenance row now match D-024 |
