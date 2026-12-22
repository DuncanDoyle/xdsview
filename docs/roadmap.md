# xdsview — Roadmap

**Last updated:** 2026-12-01
Program: [kgateway-tooling `program.md`](https://github.com/DuncanDoyle/kgateway-tooling/blob/main/program.md)

## Goal

xdsview is a Go library that reads an Envoy config dump and shows what Envoy runs: listeners, filter chains, route configs, virtual hosts, routes, and the effective HTTP filter chain per route. Its core works for any control plane (program P-010). Knowledge of one control plane lives in a module: `pkg/adapter/kgateway` maps Envoy config back to kgateway and Gateway API objects, with a certainty on every claim.

It is the Envoy data-plane library of the kgateway tooling program. Its consumers:
- kgwctl (`proxy routes`, and its Phase 6 via E7);
- Snellius Phase 12 "Runtime Filter Chain".

The `krp` CLI in `cmd/krp` is the library's reference CLI and TUI, and its test bed. The Gateway API resource graph, policy attachment, status errors and who may see what belong to Snellius and kgwctl, not to xdsview (program P-001 to P-005).

The project follows the agentic-engineering-sdlc workflow (`docs/phase-status.md`, `docs/phases/phase-<N>/`, `docs/decisions.md`).

---

## Phases

### Phase 1 — Envoy Config Viewer
**Status:** Complete (patch cycles 1.1–1.4 applied)
**Docs:** `docs/phases/phase-1/`

CLI that parses a raw Envoy config dump (from file or live port-forward) and renders the complete structure: listeners, network-level filter chains, HCM, RDS route configs, virtual hosts, routes, HTTP filter pipeline, and backend clusters. No K8S awareness. Static TUI output.

### Phase 2 — HTTPRoute Selector
**Status:** Complete
**Docs:** `docs/phases/phase-2/`

Add K8S awareness to select a specific HTTPRoute and optionally a rule index. Uses the deterministic route naming convention (`httproute-<name>-<ns>`) embedded in Envoy route names to filter the view down to only the relevant listeners/routes/filters for that HTTPRoute.

### Phase 3 — Filter Config Detail
**Status:** Complete (sub-phases 3.1–3.5 applied)
**Docs:** `docs/phases/phase-3/`

Interactive mode (`--interactive`/`-i`): navigate filters, expand/collapse typed config per filter or all at once. Typed config sources: `typed_per_filter_config` on route entries and filter-level config in the HCM `http_filters` array.

---

### Phase 4 — Library Extraction
**Status:** Complete (2026-11-04, `v0.1.0`) — `docs/phases/phase-4/phase-4-complete.md`
**Docs:** `docs/phases/phase-4/`
**Unblocks:** program edges E1 (CLI), E4 (Snellius Phase 12), E6 (move into kgateway)

Turn krp's core into an importable, stable Go library without changing CLI behaviour.

- Move `model`, `parser` and `filter` from `internal/` to `pkg/envoy/`. They must not import client-go, lipgloss or bubbletea.
- Parser accepts an `io.Reader`; consumers supply the transport.
- `pkg/envoy/source`: how to get a dump — file and port-forward (client-go) — behind one interface, so an admin-endpoint source can be added later.
- `-o json` output of the (filtered) model, which doubles as the contract consumers test against.
- Add an Apache-2.0 `LICENSE`.
- Bump client-go to the version kgateway-ui uses (v0.36).
- Re-record test config dumps on kgateway 2.4 and 2.5; verify the route naming convention still holds.
- Tag `v0.1.0` and update the program file.

**Packages (after):** `pkg/envoy/{model,parser,filter,source}`; `internal/{renderer,tui}` stay internal.

### Phase 5 — Data-Plane Accuracy and Mapping
**Status:** Complete (2026-11-05, `v0.2.0`) — `docs/phases/phase-5/phase-5-complete.md`
**Docs:** `docs/phases/phase-5/`
**Unblocks:** program edge E5

Make the model faithful to what Envoy runs, and own the mapping back to Gateway API (program decision P-001).

- Fix the kube source leaving a port-forward connection open when a call is cancelled mid-connect (#25). Needed before kgateway-ui uses the kube source in its long-running backend.
- Close #11 (`prefix_rewrite`), #13 (`weighted_clusters`), #15 (HTTPRoute filters), #17 (multi-route test dumps); consider #16.
- Multi-listener and TLS scenarios (`03-multi-policy`, `04-multi-rule`, `05-multi-listener`).
- Envoy name → Gateway API ref mapping (Gateway, listener, HTTPRoute, rule) as a library function, behind an interface so a consumer inside kgateway can use kgateway's own naming code. kgateway-ui's `computed.EnvoyNamer` delegates to it.
- Policy provenance from Envoy metadata (e.g. `filter_metadata` merge keys) where present, through a plugin seam. Vendor-specific policy kinds live outside the core (program decision P-002).

### Phase 6 — Route View for Consumers
**Status:** Complete (2026-11-21, `v0.4.0`) — `docs/phases/phase-6/phase-6-complete.md`
**Docs:** `docs/phases/phase-6/`
**Unblocks:** program edge E11 (kgwctl Phase 3.2 `proxy routes`, #27), and the same model for E4 (Snellius Phase 12)

The runtime filter chain (`EffectiveChain`) per route (request and response order, and what turned each filter on or off), listener state (warming, draining, rejected), and an exported stdlib-only text renderer that the `krp` CLI and TUI style. See D-008.

### Phase 7 — Intended vs Accepted Configuration
**Status:** Deferred (D-011, 2026-11-22). Not designed. Assessment: `docs/phases/phase-7/assessment.md`.
**Docs:** `docs/phases/phase-7/`
**Was to unblock:** program edge E4 (Snellius Phase 12, second half); the program decides its replacement.

Resumes only when the program's convergence investigation names a question that needs Envoy-config evidence, with an operator scenario. No generic diff. The notes below stay as constraints for any such phase.

Original scope: compare the controller's intended xDS (kgateway admin `/snapshots/xds`) with what Envoy accepted (`/config_dump`), and report differences per route and filter. Covers the "Config Mismatches" TODO: a filter the controller produced that Envoy does not run, or the reverse.

- New source for the controller snapshot.
- Lifecycle matters for comparison: the parser shows a warming-only or draining-only listener's config like an active one, so compare on `Listener.State`, not without it (Phase 6 review #13).
- A filter chain whose HCM didn't decode has no HCM, like one without an HCM. The comparison must use the parser's warnings, or it reports that config as missing (6.7 review #5).
- Diff model (added / missing / changed) exposed by the library and rendered by the `krp` CLI.

### Phase 8 — Vendor-Neutral Core
**Status:** Complete (2026-11-23), `v0.5.0` and `v0.6.0`. Record: `docs/phases/phase-8/phase-8-complete.md`.
**Docs:** `docs/phases/phase-8/`
**Unblocks:** program edges E13 (certainty on kgwctl `proxy routes`, 8.1) and E6 (CLI move into kgateway)
**Issue:** #32

Make the module license-clean and vendor-neutral (program P-002, D-013), and make attribution state its certainty (D-012).

- Remove the former downstream corpus directory; move the tests that read it onto OSS dumps.
- Move the downstream transformation type out of the core kgateway mapper, behind the `origin.Chain` seam.
- Contributions carry a certainty; policy attribution is at most inferred and only for kgateway's own policy Kind; text output marks inferred.
- Order (D-015): 8.1 certainty and the filter link, 8.2 corpus, 8.3 mapper. Releases (D-016): `v0.5.0` after 8.1, `v0.6.0` after 8.3.

### Investigation — xDS convergence (program P-009)
**Status:** Done (2026-11-24, `263055d`). Owner decisions: the missing-RDS finding goes into Phase 9; kgwctl#13 and snellius#68 filed; E14 and U7–U9 recorded in the program (`0b71089`); key mirror M-3 not approved, stays a candidate until U9.
**Output:** `docs/investigations/xds-convergence.md`, cross-model reviewed. It names the operator scenarios, the provider of each piece (E14), and the upstream asks (U7–U9).

Scope, evidence rules and questions 1–6 are in the program file's "xDS convergence" section. Controller-side captures come from a kind cluster. Snellius is asked which questions its checks already answer. Using the key mirror (M-3) needs owner approval under the program's mirror rules.

### Phase 9 — Control-Plane-Agnostic Contract (program P-010, E15)
**Status:** Complete (2026-11-26, `v0.7.0`) — `docs/phases/phase-9/phase-9-complete.md`
**Docs:** `docs/phases/phase-9/`
**Unblocks:** program edge E15 (kgwctl `proxy routes` migration, kgwctl Phase 6 via E7, Snellius Phase 12)

One contract break, then core correctness (D-020).

- Pure execution: `chain.Effective` never calls a module.
- `provenance.Compose(snap, modules...)`: one claim per assertion, with its own certainty, evidence and module, keyed by occurrence ID.
- `Index.Dependencies` and `Index.Inputs`: every input a block depends on, failing closed, with a reason per gap.
- The kgateway knowledge from `origin` and `filter` is now the kgateway module. Listener, route config and vhost `merge.*` records sit beside route records.
- Core correctness: static listeners and route configs, non-HCM chains, ECDS and wrapper state, route matchers and actions, default filter chains, missing RDS, coverage.
- krp JSON `v1alpha2`.

### Phase 10 — Listeners-Only Parse (program E16)
**Status:** Complete (2026-11-30, `v0.8.0`). Record: `docs/phases/phase-10/phase-10-complete.md`.
**Docs:** `docs/phases/phase-10/`
**Unblocks:** program edge E16 (kgwctl Phase 4c.3 `bundle analyze`)
**Issue:** #33

- One listener entry that doesn't decode costs only itself, in both modes; IDs keep their dump position.
- `Options.ListenersOnly`: listeners and filter chains only, no HCM, route or ECDS parsing; the snapshot says so.
- `Coverage.Listeners`: the listener section used.
- Minor `v0.8.0`.

### Phase 11 — Recorded Standalone-Envoy Dumps (A8)
**Status:** Complete (2026-12-01); release `v0.8.1` by the coordinating session. Record: `docs/phases/phase-11/phase-11-complete.md`.
**Docs:** `docs/phases/phase-11/`
**Item:** A8 (Phase 9 advisory): neutral core paths tested only on hand-built dumps

- Record static bootstrap, TCP proxy, default chain, ECDS (HTTP and network) and router upstream filter cases from a stock Envoy, no control plane, on the Envoy versions the kgateway recordings run.
- Tests run on the recordings; a hand-built dump stays only for input Envoy cannot produce.
- Sub-phase 11.1 fixed the two ECDS defects the recordings showed: HTTP filters from ECDS resolve next to network filters from ECDS, and an ambiguous row says so.

### Phase 12 — Remaining kgateway Policy Fields (#30)
**Status:** Complete (2026-12-01); release `v0.9.0` by the coordinating session. Record: `docs/phases/phase-12/phase-12-complete.md`.
**Docs:** `docs/phases/phase-12/`
**Issue:** #30 (stays open for the unrecorded cases)

- Scenario 11 records the unmapped TrafficPolicy fields on kgateway v2.5.2.
- The kgateway module links `compression`, `decompression`, `oidc`, `csrf`, `buffer`, `rbac`, `apiKeyAuth`, `basicAuth`, `faultInjection`, `jwt` and `httpACL` to their filters; the oauth2 slot names its GatewayExtension.
- A record that matches several filters on one route (two-codec compression) stays unplaced; #34 tracks linking it.

### Phase 13 — Skipped Listeners Unknown (#35, E16)
**Status:** Complete (2026-12-20); release `v0.10.0` through the release gate. Record: `docs/phases/phase-13/phase-13-complete.md`.
**Docs:** `docs/phases/phase-13/`
**Issue:** #35

- `Coverage.SkippedListenersUnknown` says a listener list could not be read, so the number of skipped listeners is unknown. kgwctl `bundle analyze` then reports its skipped count as unknown without reading warning text.

### Standing — Support a new kgateway minor or Envoy release
**Starts:** when the program or a consumer moves to a new kgateway minor or Envoy release (program P-012).

1. Re-record the scenario dumps on the new version (`hack/record-dumps.sh`). For a new Envoy release, also record `testdata/standalone` on it (`hack/record-envoy.sh <envoy-version>`) and add it to the recording test's version list.
2. Re-read the sides table (`pkg/envoy/chain/sides.go`) and the policy field table (`pkg/adapter/kgateway`) against their cited sources; update their versions and `CheckedMinors()`.
3. Re-read the HTTPRoute API version `source/kube` lists.
4. Run the version test (`TestVersionTables_MatchCorpus`) and the table coverage tests.

---

## Ideas not on the roadmap

| Idea | Status |
|---|---|
| Envoy ↔ Kubernetes correlation | Done for what the dump says: Phases 5 and 9 (kgateway module). Correlation that needs cluster objects belongs to the consumers (P-001). |
| Side-by-side Envoy config and Kubernetes manifest | Consumer work (Snellius, kgwctl). |
| Gateway API graph, policy attachment, status errors (former Phases 4–7) | Superseded on 2026-11-04: Snellius and kgwctl own them. |
| Global policy namespace attachment | Consumer work: it needs cluster objects. xdsview reports the `merge.*` records kgateway writes, wherever the policy lives. |
| Config mismatch (intended vs accepted) | Phase 7, deferred (D-011). |
| REST or server mode | Rejected: consumers embed the library (D-002, P-008). |
| Vendor policy kinds | Outside this repo (P-002): a downstream module plugs in through `provenance.Compose`. |

---

## Architecture

```
pkg/envoy/source ──► pkg/envoy/parser ──► pkg/envoy/model (read-only snapshot, occurrence IDs)
 (file, port-forward)  (io.Reader → snapshot)        │
                                                     ├──► pkg/envoy/chain   (effective filter chain per route)
                                                     ├──► pkg/envoy/render  (stdlib text renderer)
                                                     └──► pkg/envoy/provenance.Compose(snap, modules...)
                                                                  ▲            (claims, Dependencies, Inputs)
                                                     pkg/adapter/kgateway (module, Select, Names)

consumers: krp CLI/TUI (cmd/krp, internal/) · kgwctl · Snellius
```

Core packages import only the standard library; `provenance` and `adapter/kgateway` too (`boundary_test.go`).

---

## Test Scenarios

The recordings in `testdata/scenarios/` come from `hack/record-dumps.sh <version>` on OSS kgateway v2.4.7 and v2.5.0, into `envoy/kgateway-<version>/`. Scenarios 09 and 10 have one recording each (see the table). Config that no kgateway recording has is recorded from a stock Envoy with no control plane, under `testdata/standalone/` (`hack/record-envoy.sh <envoy-version>`, Envoy 1.38.7 and 1.39.6, D-025): static bootstrap, TCP proxy, default chain, ECDS (HTTP, network, mixed categories, warming) and router upstream filters. Input Envoy cannot produce stays in hand-built dumps under `testdata/fixtures/`: matchers, route actions, cluster selectors and coverage (see its README).

| Scenario | Description | OSS v2.4.7 / v2.5.0 |
|----------|-------------|:---:|
| 00-simple | HTTP Gateway, 1 route, no policies | Yes |
| 01_1–01_9-matchers | Path (prefix, exact, regex), header, method and other matchers | Yes |
| 02_1-single-policy | HTTPS Gateway (2 hostnames), transformation policy | Yes |
| 02_2-single-policy | HTTP, RequestHeaderModifier (native K8S filter) | Yes |
| 02_3-single-policy | HTTP, ResponseHeaderModifier (native K8S filter) | Yes |
| 02_4-single-policy | HTTP, RequestMirror (native K8S filter) | Yes |
| 02_5-single-policy | HTTP, URLRewrite (native K8S filter) | Yes |
| 02_6-single-policy | HTTP, CORS | Yes |
| 02_7-single-policy | HTTP, ExtAuth | Yes |
| 02_8-single-policy | HTTP, RateLimit (global) | Yes |
| 03-multi-policy | CORS, ext auth and rate limit TrafficPolicies on one route | Yes |
| 04-multi-rule | One route, 3 rules (one with 2 matches), 2 backends; also with route-source metadata | Yes |
| 05-multi-listener | HTTP + HTTPS listeners, one HTTPRoute on both | Yes |
| 06-multi-extproc | Two HTTPRoutes, one ext_proc extension each | Yes |
| 07-traffic-split | One rule, two weighted backends (80/20) | Yes |
| 08-named-rules | Rules named `a`, `a-b`, `a-matcher-b` | Yes |
| 09-kgwctl-policies | kgwctl's proxy fixtures: transformation, ext auth, local rate limit; ext auth disabled per route | v2.5.1 only |
| 10-policy-levels | TrafficPolicies on a Gateway, a listener and an HTTPRoute; route-source metadata on | v2.5.2 only |
| 11-policy-fields | One TrafficPolicy per filter-backed field (jwt, compression, oauth2, csrf, buffer, rbac, API key, basic auth, fault, ACL); route-source metadata on | v2.5.2 only |
