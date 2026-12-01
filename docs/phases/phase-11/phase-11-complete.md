# Phase 11 — Recorded Standalone-Envoy Dumps (Complete)

**Completed:** 2026-12-01. Release: owner said go; the coordinating session merges to `main` and tags `v0.8.1`.
**Range:** ceaba59..920b3d6, plus the close commit

## Summary
For A8 (the neutral core was tested only on hand-built dumps):
- `hack/record-envoy.sh` records dumps from a stock Envoy container with no control plane, xDS from files, on Envoy 1.38.7 and 1.39.6 (the versions the kgateway recordings run). Seven cases in `testdata/standalone/`: static bootstrap, TCP proxy, default chain, ECDS (HTTP, network, mixed categories, warming) and router upstream filters.
- Every test that read a recordable hand-built dump runs on both recordings; those six hand-built dumps are removed (owner decision). Four stay, each with its reason in `testdata/fixtures/README.md`.
- The recordings showed two ECDS defects no hand-built dump could. Sub-phase 11.1 fixed them: HTTP filters from ECDS resolve next to network filters from ECDS (F1), and an ambiguous row no longer says the dump has no config (F2).

## Sub-phases (phase record only)
| Sub-phase | Kind | Issues | Description |
|---|---|---|---|
| 11.1 | stabilization | Q5 (F1), Q6 (F2) | ECDS network category and ambiguous-row text; `phase-11.1-complete.md` |

## Reviews
- `reviews/design-codex.md` — 6 findings: 6 accepted
- `reviews/phase-codex.md` — 9 findings: 9 accepted
- `reviews/phase-r2-codex.md` — 6 findings: 6 accepted
- `reviews/phase-r3-codex.md` — 5 findings: 4 accepted, 1 rejected (publish window; owner agreed)
- `reviews/phase-r4-codex.md` — 3 findings: 3 accepted
- `reviews/phase-r5-codex.md` — 2 findings: 2 accepted
- `reviews/phase-r6-codex.md` — 3 findings: 2 accepted, 1 rejected (token collision; owner agreed)
- `reviews/phase-r7-codex.md` — 2 findings: 1 accepted, 1 deferred (P3); no P1
- 11.1: `reviews/11.1-codex.md` (3), `11.1-r2-codex.md` (3), `11.1-r3-codex.md` (2), `11.1-r4-codex.md` (2): see `phase-11.1-complete.md`; 1 deferred to the owner (filter-chain drain)

## Waivers
none

## Deliverables
- `hack/record-envoy.sh` (needs Docker, curl, jq).
- `testdata/standalone/` (14 recordings with config and READMEs), `testdata/golden/standalone/`, `testdata/fixtures/README.md`.
- `pkg/envoy/parser`, `pkg/envoy/render`: the 11.1 fixes. No API change, no new dependencies.
- D-025.

## Deviations from the design
- `ecds-mixed` is its own case (design §3.2): next to the discovered HCM, its HTTP filter could never resolve.
- `wrong_type` turned out recordable, so the whole hand-built `ecds` dump is replaced (design §9).
- The recorder copies config into the container instead of mounting a temp dir, and writes dumps with sorted keys (Envoy reorders some maps on every read).

## Notes for later phases
- Re-recording can reorder ECDS entries and `static_route_configs`; behaviour tests match by name, goldens follow the committed recording (R3).
- The "Support a new kgateway minor or Envoy release" standing item now includes re-recording `testdata/standalone` on the new Envoy version.

## Deferred / open
- ECDS join during a filter-chain drain (11.1 review #2b): owner decides.
- Review P3s: forced failure paths of the recorder (phase r7 #2); test-shape P3s from 11.1 reviews.
