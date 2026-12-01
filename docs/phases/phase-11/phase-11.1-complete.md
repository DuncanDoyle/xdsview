# Phase 11.1 — ECDS network category and ambiguous-row text (Complete)

**Completed:** 2026-12-01
**Range:** d689f78..920b3d6, plus the close commit

## Summary

- **F1:** a listener with a network filter from ECDS no longer leaves every HTTP filter from ECDS unresolved. The parser counts network filters from ECDS as `ecds_filter_network` subscriptions, so the ECDS sections map to their categories (Envoy writes them in key order: HTTP, network, upstream HTTP). On `ecds-mixed` (both Envoy versions) `ecds.found` now runs its ECDS config.
- The map stays unknown, and the filters unresolved with a warning, whenever a subscription may be out of sight:
  - a network filter from ECDS whose allowed types include any `HttpConnectionManager` type (plain or drain-aware) or a matcher wrapper;
  - an ECDS entry that itself subscribes (a Composite's dynamic action).
- A `config_discovery` object counts as a subscription only with a `config_source`. Metadata shaped exactly like one also keeps the map unknown (fail-closed): the raw walk cannot tell metadata from a user-named map key.
- **F2:** an unresolved filter with an `ecds-ambiguous` warning reads "unresolved: an ECDS config with its name is in the dump, but not known to be its", not "no ECDS config in this dump".

Goldens: only `testdata/golden/standalone/ecds-mixed` changed (`ecds.found` on, its warning gone). No kgateway scenario output changed.

## Reviews
- `reviews/11.1-codex.md`: 2 P1, 1 P3. #1 (drain-aware HCM) and #2a (Composite) fixed; #2b (filter-chain drain) deferred to the owner; #3 partly done.
- `reviews/11.1-r2-codex.md`: 1 P1 (metadata key) fixed; 2 P3 deferred.
- `reviews/11.1-r3-codex.md`: 1 P1 (metadata with a config source), 1 P3; fixed, then the P1 fix reverted in round 4 (kept as a fail-closed limit).
- `reviews/11.1-r4-codex.md`: 1 P1 (the round 3 metadata skip could hide a subscription in a user-named Composite chain) fixed by reverting that skip; metadata shaped exactly like a subscription now keeps the map unknown (fail-closed, tested); 1 P3 fixed. Loop stopped.

## Waivers
none

## Deliverables
- `pkg/envoy/parser/parser.go`: `ecdsNetwork` category; `bodySubscriptions` counts network subscriptions and keeps the map unknown for HCM-capable types; `ecdsSubscriptions` keeps it unknown for self-subscribing entries; `countDiscovery` needs a `config_source`.
- `pkg/envoy/render/render.go`: the ambiguous row text.
- Tests: `TestECDS_MixedCategories` (recordings), nine new `TestECDS_SubscriptionKey` cases, `TestText_ECDSAmbiguous`.

## Notes for later phases
- The section map trusts the dumped subscription inventory. A filter chain draining after an in-place update isn't in the dump (11.1 review #2b): carry-over, the owner decides.

## Deferred / open
- 11.1 review #2b: ECDS join during a filter-chain drain; owner.
- Review P3s: a default-chain variant of the network cases; the Composite test asserts the dump-wide effect; the drain-aware test has no accepted HCM entry.
