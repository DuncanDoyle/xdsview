# Sub-phase 11.1 — ECDS network category and ambiguous-row text

Kind: stabilization
Base: d689f789e5165337e4373d6817d2a214a53ad570
Issues: phase queue Q5 (F1), Q6 (F2); design §5, §6

## Problem / goal

**F1.** Envoy writes one `EcdsConfigDump` section per filter category, in key order: `ecds_filter_http`, `ecds_filter_network`, `ecds_filter_upstream_http`. When a listener has a network filter from ECDS, the parser can't tell which section is which, so every HTTP filter from ECDS whose entry is in the dump stays unresolved, with an `ecds-ambiguous` warning. Reproduction: `krp dump --file testdata/standalone/ecds-mixed/envoy/envoy-1.39.6/config_dump.json` shows `ecds.found` as unresolved, although Envoy runs its Lua config.

**F2.** For such a filter, the text row says `unresolved: no ECDS config in this dump`, while the warning under it says the dump has a config with its name. The row contradicts the warning.

## Expected behaviour

| Input | Expected |
|---|---|
| `ecds-mixed` (both versions), complete capture: a network RBAC filter from ECDS, then an HCM whose Lua filter `ecds.found` comes from ECDS with an entry | `ecds.found` runs its ECDS config (`ConfigECDS`, Lua type); no `ecds-ambiguous` warning |
| `ecds-network` (both versions): listener `discovered` gets its HCM from network ECDS | unchanged: the HCM's HTTP filters are not visible, so no HTTP ECDS filter in the dump may be mapped by section; `ecds.router` still runs its default in a complete capture |
| A dump built in the test: like `ecds-mixed`, but the network ECDS filter may deliver an HCM (its `type_urls` include the HCM type), and an HTTP filter's entry is in the dump | the HTTP filter stays unresolved, with an `ecds-ambiguous` warning |
| A listener filter or any other ECDS subscription the parser doesn't count | unchanged: the map stays unknown |
| Text row for a filter with an `ecds-ambiguous` warning | says the config can't be told apart, consistent with the warning; never "no ECDS config in this dump" |
| Text row for a filter with no entry and no default in use | unchanged: `unresolved: no ECDS config in this dump` |

## Root cause (if known)

F1: the subscription pass in `pkg/envoy/parser/parser.go` (`bodySubscriptions`) counts HTTP and upstream HTTP subscriptions only. A network filter's `config_discovery` is counted in the listener's total but not recorded, so the count check fails and the section map stays unknown. F2: `render.state` prints one fixed text for every `FilterUnresolved` entry.

## Acceptance tests

At the `parser.Parse` and `render.Text` boundaries, on the recordings where one shows the case (design §6), else on a dump built in the test:

1. `TestECDS_MixedCategories` (both `ecds-mixed` recordings): `ecds.found` resolves to its ECDS config, no ambiguity warning. Fails before the fix.
2. A test-built dump with a network ECDS filter that allows the HCM type: the HTTP filter stays unresolved, with the warning. Passes before and after (keeps fail-closed).
3. `TestECDS_NetworkAndRouter` on `ecds-network`: unchanged.
4. Render: a filter with an `ecds-ambiguous` warning prints the new row text, and never "no ECDS config in this dump"; a filter without that warning keeps the old text. The first fails before the fix.
5. krp goldens: only `ecds-mixed` changes, in the expected way.

## Scope
In: `pkg/envoy/parser/parser.go`, `pkg/envoy/render/render.go`, their tests, `cmd/krp` goldens for `ecds-mixed`, docs.
Out: network filter configs from ECDS themselves (the parser still doesn't resolve a network filter's config); listener filter ECDS; cluster ECDS; any change to `model`.

## Plan / design impact
Design §6 as approved. `docs/decisions.md`: none expected (bug fix within the design).

## Definition of done
- [x] acceptance tests fail before, pass after (report both)
- [x] full test suite passes
- [x] cross-model review of `git diff d689f78..HEAD` + triage (stabilization)
- [x] phase-11.1-complete.md written; phase-status.md updated; queue items closed with root cause + commit
