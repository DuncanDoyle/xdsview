# Phase 12 — Remaining kgateway Policy Fields (Complete)

**Completed:** 2026-12-01, local branch `duncandoyle/policyFields`; not merged, pushed or tagged
**Range:** ceaba59..HEAD of `duncandoyle/policyFields`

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
- `reviews/phase-r3-codex.md` — round 3, 2 findings (1 P1, 1 P2): 2 accepted and fixed; the fix was not reviewed again (see Notes)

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
- Rounds 2 and 3 found only hand-built helper shapes that kgateway never emits. The round 3 fix makes the matcher require kgateway's exact helper shape. It was not reviewed again; the drift was reported to the coordinator instead of running a round 4.
- The decision is D-026 because Phase 11's branch adds D-025. `phase-status.md` and `roadmap.md` need Phase 12 when both branches land.

## Deferred / open
- #34: link one policy field to several filters (two-codec compression), with the consumer passing the policy spec in.
- Not recorded, so not mapped: oauth2's JWT slot, the `*_enabled` auth-metadata helpers, the `basicAuth`/`apiKeyAuth` disable entries.
- Release: proposed minor `v0.9.0`; notice to kgwctl and Snellius after release.
