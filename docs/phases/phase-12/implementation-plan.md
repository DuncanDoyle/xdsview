# Phase 12 — Remaining kgateway Policy Fields: implementation plan

**Design:** [design.md](design.md) (r1)
**Base:** `ceaba59`
**Branch:** `duncandoyle/policyFields`

Already on the branch, before the design gate: scenario 11 (manifest, README, dump, server info), its goldens as the current code renders them, the sides entry for the decompressor, and temporary `policyFieldExclusions` for the eleven fields so the corpus test stays green. Step 1 removes the exclusions.

## Steps

Tests first in each step; each new test fails before its code change.

1. **Table and links (R1, R2, R7, R8).** Add the nine kind entries and `globalDisable["jwt"]` to `tables.go`; set `PolicyTableVersion` to `v2.5.2`; re-cite every entry at v2.5.2, including the two rate-limit file names. Remove the scenario-11 exclusions. Test: the scenario-11 link table (design §4.5), minus the two multi-slot and the name-checked cases.
2. **Name-checked fields (R3, R4).** Generalise `runsRustformation` to a dynamic-module check taking instance name and `filter_name`; add the `httpACL` and `jwt` cases to `configures`. Tests: scenario-11 links for `route-acl` and `route-jwt`; the hand-built negatives.
3. **Multi-slot fields (R6).** `multiSlot` set; `link` emits one claim per match for those fields. Tests: `route-compression-multi` gives two links; two ext_authz slots still give none.
4. **Extension claim (R5).** Add `envoy.filters.http.oauth2` to `extensionFilters`. Test: the oauth2 slot claims `GatewayExtension demo/oauth2-test`.
5. **Goldens and docs (R9).** `go test ./cmd/krp -update`; check the diff touches only `testdata/golden/scenarios/11-policy-fields/`. `decisions.md` entry (D-025) for R6 and the name checks. `phase-status.md`, `roadmap.md` merged with Phase 11's state.
6. **Gates.** `go test ./...`, `go vet ./...`, hygiene test. Codex phase review of `ceaba59..HEAD`, triage, fixes.

## Files

| File | Change |
|---|---|
| `pkg/adapter/kgateway/tables.go` | table entries, `multiSlot`, name checks, version, citations |
| `pkg/adapter/kgateway/module.go` | `link` multi-slot branch; `extensionFilters` (in `tables.go`) |
| `pkg/adapter/kgateway/kgateway_test.go` | exclusions removed; scenario-11 link table; negatives |
| `testdata/golden/scenarios/11-policy-fields/*` | regenerated |
| `docs/decisions.md`, `docs/phase-status.md`, `docs/roadmap.md`, `docs/phases/phase-12/*` | records |

About 120 lines of code and 150 of tests across three Go files.
