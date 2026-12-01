# Phase 12 — Remaining kgateway Policy Fields (Complete)

**Completed:** 2026-12-01, branch `duncandoyle/policyFields`. Release: owner said go; the coordinating session merges to `main` and tags `v0.9.0`.
**Range:** 066266e..HEAD of `duncandoyle/policyFields` (base `ceaba59`, rebased onto `066266e`, `v0.8.1`)

## Summary
For #30:
- Scenario 11 records the eleven TrafficPolicy merge fields the kgateway module didn't map, on kgateway v2.5.2 (Envoy 1.39.6) in a kind cluster.
- The kgateway module now links each one to its filter. Nine fields map by filter kind: `compression`, `decompression`, `oidc`, `csrf`, `buffer`, `rbac`, `apiKeyAuth`, `basicAuth` and `faultInjection`.
- `jwt` links to a `jwt_authn` filter only under kgateway's JWT slot names, or to the `global_disable/jwt` helper.
- `httpACL` links only to the installed `dynamic_modules/http-acl` slot running kgateway's module.
- The oauth2 slot names its GatewayExtension.
- A two-codec `compression` record stays unplaced, as E15 rule 4 requires. Linking it is #34.
- The policy table names kgateway v2.5.2. The exclusion list in `TestPolicyTable_CoversCorpus` is gone.

## Sub-phases (phase record only)
| Sub-phase | Kind | Issues | Description |
|---|---|---|---|
| none | — | #30 | one change, five plan steps, no sub-phases |

## Reviews
- `reviews/design-codex.md` — 7 findings (2 P1, 3 P2, 2 P3): 7 accepted; design r2
- `reviews/phase-codex.md` — round 1, 7 findings (2 P1, 3 P2, 2 P3): 7 accepted and fixed
- `reviews/phase-r2-codex.md` — round 2, 4 findings (1 P1, 1 P2, 2 P3): 4 accepted and fixed
- `reviews/phase-r3-codex.md` — round 3, 2 findings (1 P1, 1 P2): 2 accepted and fixed
- `reviews/phase-r4-codex.md` — round 4 (the round 3 fix and the rebase): 2 P2 on record consistency, both fixed; no code regression; rebase kept Phase 11 intact
- `reviews/phase-r5-codex.md` — round 5 (the round 4 doc fixes): 1 P2, 2 P3 on wording, all fixed; no P1; loop stopped

## Waivers
none

## Deliverables
- `pkg/adapter/kgateway/tables.go`:
  - nine kind entries, plus the `jwt` and `httpACL` name checks
  - `isDisableHelper` (kgateway's helper shape, for all three helpers)
  - `runsKgatewayModule`: a module file decides over the name, as in Envoy
  - the oauth2 extension prefix
  - `PolicyTableVersion` `v2.5.2`, every entry cited at v2.5.2
- `pkg/envoy/chain/sides.go`: the decompressor (both sides).
- Tests: `pkg/adapter/kgateway/fields_test.go` (scenario-11 link table, RBAC gap, JWT, ACL, transformation module file, oauth2 extension); the krp helper fixture gains kgateway's metadata.
- `testdata/scenarios/11-policy-fields/` with its goldens. Outside scenario 11, 17 JSON goldens change only in `policy field table v2.5.1` → `v2.5.2` (checked byte for byte after normalising).
- No new dependencies; `module.go` unchanged.

## Deviations from the design
- R2 and R3 were amended in the fix rounds. A disable helper must have kgateway's shape: `set_metadata` with one entry writing `{"disable": true}` to `dev.kgateway.disable_<name>`. A module file decides over the module name, for `transformation` too.

## Notes for later phases
- The code findings of rounds 2 and 3 were hand-built helper shapes that kgateway never emits; the rest were a transformation test gap and doc mismatches. The round 3 fix makes the matcher require kgateway's exact helper shape; round 4 confirmed it.
- Rebased onto `066266e` (`v0.8.1`). The only conflict was `decisions.md`: D-025 stays Phase 11's, this phase's is D-026. No golden changed in the rebase.
- The owner accepted the ECDS filter-chain drain gap (11.1 review #2b) as a documented limit (D-025); it left the carry-over.

## Deferred / open
- #34: link one policy field to several filters (two-codec compression), with the consumer passing the policy spec in.
- #30 stays open (owner, 2026-12-01) for the cases no recording shows yet: oauth2's JWT slot, the `*_enabled` auth-metadata helpers, the `basicAuth`/`apiKeyAuth` disable entries.
- After `v0.9.0`: program file and notices to kgwctl and Snellius (more `FilterLink` claims; link evidence names v2.5.2).
