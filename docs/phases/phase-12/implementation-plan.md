# Phase 12 — Remaining kgateway Policy Fields: implementation plan

**Design:** [design.md](design.md) (r2)
**Base:** `ceaba59`; rebased onto `066266e` (`v0.8.1`), so Phase 12's commits are `066266e..HEAD`
**Branch:** `duncandoyle/policyFields`

Already on the branch before the design gate (`e0db1fd`): scenario 11 (manifest, README, dump, server info), its goldens as the current code renders them, the sides entry for the decompressor, and temporary `policyFieldExclusions` for the eleven fields, so the corpus test stays green.

## Steps

Tests first in each step; each new test fails before its code change. Each step removes the exclusions of the fields it maps.

1. **Kind-only fields (R1, R7).** Add the nine kind entries to `tables.go`; set `PolicyTableVersion` to `v2.5.2`; re-cite every entry at v2.5.2, including the two rate-limit file names. Remove the exclusions for `compression`, `decompression`, `oidc`, `csrf`, `buffer`, `rbac`, `apiKeyAuth`, `basicAuth`, `faultInjection`. Test: the scenario-11 link table for those routes, `route-compression-multi` with no link and no warning (R6), `route-rbac`'s listener gap kept.
2. **JWT (R2, R4).** `globalDisable["jwt"]`; the helper identity check (`set_metadata` with one entry writing `{"disable": true}` to `dev.kgateway.disable_<name>`, for all three helpers); the outer-slot name check in `configures`. Remove the `jwt` exclusion. Tests: `route-jwt`, `route-jwt-off`; the oauth2-JWT negative; helper negatives (other type, other namespace, no value, `false`, not installed); the mixed-scope fail-closed case.
3. **ACL (R3).** Generalise `runsRustformation` to `runsKgatewayModule`, taking the `filter_name`; a module file, when set, decides over the name (as Envoy does), for ACL and `transformation`. `httpACL` case requiring the installed slot name. Remove the `httpACL` exclusion. Tests: `route-acl`; the R3 negatives, including a Composite under the ACL name; file-only positives for ACL and `transformation`.
4. **Extension claim (R5).** Add `envoy.filters.http.oauth2` to `extensionFilters`. Test: the oauth2 slot claims `GatewayExtension demo/oauth2-test`.
5. **Goldens and docs (R8, R9).** Remove the exclusion map and its check. `go test ./cmd/krp -update`; diff outside scenario 11 with `v2.5.1` → `v2.5.2` normalised must be empty. `decisions.md` entry (D-026; D-025 is Phase 11's) for the name checks and the R6 deferral. After the rebase onto `066266e`, `phase-status.md` and `roadmap.md` gain Phase 12 on this branch.
6. **Gates.** `go test ./...`, `go vet ./...`, hygiene test. Codex phase review of Phase 12's commits (`ceaba59..HEAD` before the rebase, `066266e..HEAD` after it), triage, fixes.

## Files

| File | Change |
|---|---|
| `pkg/adapter/kgateway/tables.go` | table entries, name checks, `extensionFilters`, version, citations |
| `pkg/adapter/kgateway/kgateway_test.go` | exclusions removed; scenario-11 link table; negatives |
| `testdata/golden/scenarios/*` | scenario 11 regenerated; 17 JSON goldens change in the evidence version only |
| `docs/decisions.md`, `docs/phase-status.md`, `docs/roadmap.md`, `docs/phases/phase-12/*` | records |

About 80 lines of code and 180 of tests in two Go files. `module.go` does not change.
