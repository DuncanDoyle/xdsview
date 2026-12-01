# Phase 11 — Recorded Standalone-Envoy Dumps: design

**Status:** r2, approved by the owner (2026-12-01); §3 and §9 updated as built. Codex design review: `reviews/design-codex.md`, six findings, all accepted.
**Item:** A8 (Phase 9 advisory, xdsview F2): "Neutral core paths tested only on hand-built dumps".
**Base:** `ceaba59`

## 1. Goal

The vendor-neutral core (`parser`, `provenance`, `chain`, `render`) has paths that no kgateway recording reaches: static bootstrap listeners, TCP proxy chains, default filter chains, ECDS (HTTP and network) and router upstream filters. Today only hand-built dumps in `testdata/fixtures/` test them. A hand-built dump shows what we think Envoy writes, not what it writes.

This phase records those cases from a stock Envoy, with no control plane, at the Envoy versions the kgateway recordings run. The tests then run on what Envoy really writes.

A feasibility spike (Envoy `v1.38.7` and `v1.39.6` containers, file-based xDS) already shows the gap is real. See §5.

## 2. Requirements

| # | Requirement |
|---|---|
| R1 | Each recordable case has its Envoy config in the repo and one recorded `config_dump.json` plus `server_info.json` per Envoy version. The versions are the ones the kgateway recordings run: `1.38.7` and `1.39.6`. |
| R2 | One script records a case on one Envoy version from a pinned stock image, with no cluster and no control plane. It touches nothing outside its own container and the case's output directory, and cleans up on success and on failure. |
| R3 | Re-recording is reproducible: two fresh runs give the same dump once `last_updated` is removed, or the difference is an order Envoy does not keep, which is documented and which no behaviour test pins. Goldens are a snapshot of the committed recording: a re-recording may change them, through a reviewed `-update`. `server_info.json` holds only stable fields. |
| R4 | The vendor-neutral corpus tests run on the recordings: parser corpus tests, provenance invariance, krp text and JSON goldens. kgateway-specific tests (policy table, version tables) don't. A test fails when a case × version recording is missing. |
| R5 | Every assertion a test makes on a hand-built dump of a recordable case runs on the recordings of both versions. A difference is a finding (§5) with a recorded decision, never an edited recording. |
| R6 | If the owner keeps the replacement (D-025): a hand-built dump stays only for input Envoy can't produce, shown by a failed recording attempt or by Envoy source, and each one says why in `testdata/fixtures/README.md`. Otherwise the recordable hand-built dumps stay next to their recordings, and their tests run on both. |
| R7 | No library change in the recording work itself. Defects the recordings show are tracked items; fixing them is a separate, owner-approved step (§6). |

## 3. Design

### 3.1 Layout

A new tree, next to the kgateway scenarios and with the same shape:

```
testdata/standalone/<case>/
  README.md                        # what the case covers, which hand-built cases it replaces
  config/envoy.yaml                # bootstrap: admin, static listeners, clusters, file-based LDS
  config/lds.yaml, rds.yaml, ...   # xDS resources served from files
  config/expect                    # listener states and LDS version the script waits for
  config/step2/                    # optional: files moved in after Envoy is LIVE
  envoy/envoy-<version>/config_dump.json
  envoy/envoy-<version>/server_info.json
testdata/golden/standalone/<case>/envoy-<version>.txt, .json
```

It is a separate tree because the scenario tree is kgateway-only: `TestVersionTables_MatchCorpus` and the kgateway policy-table test read `scenarios/*/envoy/kgateway-*`. The parser corpus walk, the CLI JSON goldens and the sides-table coverage walk pick the new tree up already; the text golden test and the provenance enumeration get a `standalone/*/envoy/*/config_dump.json` glob.

### 3.2 Cases

Each case is a translation of its hand-built dump, with the same listener, route and filter names wherever Envoy accepts them.

| Case | Covers (hand-built source) | How |
|---|---|---|
| `static-bootstrap` | static listener, inline route config, its static route config entry (`static-bootstrap`) | bootstrap only |
| `tcp-proxy` | TCP proxy chain; network RBAC before an HCM (`tcp-proxy`) | file LDS |
| `default-chain` | `default_filter_chain` with an HCM and route next to a matched chain; a populated `filter_chain_match` on the default chain, which the parser must ignore (`default-chain`) | file LDS, TLS inspector |
| `ecds-network` | HCM from network ECDS; router from HTTP ECDS with a default; the discovered HCM's inline route config in `static_route_configs` with no parsed user (`ecds-network`, and `spare_route` in `static-bootstrap`) | file LDS, file ECDS |
| `ecds-mixed` | new, for F1: a non-HCM network filter from ECDS next to an HTTP filter with an accepted entry. Its own case: next to the discovered HCM, the HTTP filter would stay unresolved whatever 11.1 does | file LDS, file ECDS |
| `ecds` | active listener: found, default, default without warming, `none` (no config, no default), `ExtensionWithMatcher` from ECDS; warming listener: a slot with a default whose source never answers (`ecds`) | file LDS, file ECDS, one unreachable gRPC source, two-step LDS |
| `upstream-extproc` | router `upstream_http_filters`, per-route ext_proc config (`upstream-extproc`) | file LDS and RDS |

Each case runs in its own Envoy. Mixing cases changes the result: a network ECDS subscription next to HTTP ones changes how the parser maps ECDS sections (§5, F1).

The spike recorded `ExtensionWithMatcher` from ECDS on `1.38.7`. Whether Envoy accepts a populated `filter_chain_match` on the default chain, and whether `wrong_type` is recordable (§3.5), is checked in plan step 2.

### 3.3 xDS without a control plane

- LDS, RDS and ECDS come from files (`path_config_source`). Envoy reports them as dynamic resources with the file's `version_info`, like a control plane would. The config source in the dump says `path_config_source` instead of `ads`; the parser doesn't read the source kind, only compares sources.
- **Default and `none` on the active listener:** the slot's file exists and has no resources. Envoy rejects that update ("Unexpected number of resources") and releases the listener from warming; a slot with a default runs it, a slot without one has no config. A missing file is not an option: Envoy then rejects the whole LDS update.
- **Warming listener:** its slot uses an `api_config_source` gRPC source to a cluster with no reachable endpoint, with `initial_fetch_timeout: 0s`, so it never answers. The slot has a default, which the parser must not report as running.
- **One active and one warming listener:** at start-up, a never-answering source keeps every listener warming and the server `INITIALIZING`. So the script starts Envoy with the first LDS file, waits for `LIVE`, then renames the second file into place inside the mounted directory (Envoy's file watcher reacts to a move). The new listener stays in `warming_state`.

### 3.4 Record script

`hack/record-envoy.sh <envoy-version> [case ...]`, next to `hack/record-dumps.sh`:

1. Creates a container from `envoyproxy/envoy:v<version>` with a per-run name, copies the case's `config/` into it (`docker cp`, so the host keeps no temp files), binds the admin port to a free `127.0.0.1` port and runs Envoy with `--concurrency 1`, so `server_info` is the same on every host.
2. Waits for `/server_info` state `LIVE`, moves the `step2/` files in if any, then polls `/config_dump` until the LDS version and listener states in `config/expect` hold and two reads in a row are equal. It stops with an error after a time limit.
3. Writes the dump with sorted object keys (Envoy writes the node's build metadata in a new key order on every read) and Envoy's section and list order (the section order is the evidence for F1), and `server_info.json` with the same projection as `record-dumps.sh` (`version`, `state`, `concurrency`).
4. Removes the container on exit, on success and on failure.

It needs Docker, curl and jq. The image is pinned by tag; `server_info.json` records the build SHA. Every admin request has a 5-second deadline; an interrupt or `TERM` still removes the container, cleanup removes only containers that carry this run's label, and a container it cannot remove fails the run; both files are fetched and staged (in a `mktemp -d` directory only this run owns) before either is renamed into place, so only an interrupt between the two renames can mix old and new (the recordings are tracked, so git shows and restores that).

Envoy keeps ECDS entries and static route configs in hash containers, so their order may differ between fresh runs. Plan step 2 records each case twice in fresh containers and compares; an order that moves is documented in the case README, and behaviour tests match those entries by name, not by position. Goldens follow the committed recording's order (R3).

### 3.5 Tests

- **Assertions to move:** the tests that read a recordable hand-built dump run the same assertions on the recordings of both versions: `pkg/envoy/parser/correctness_test.go`, `accuracy_e2e_test.go`, `listeners_test.go`, `pkg/envoy/chain/ecds_test.go`, and `cmd/krp/correctness_test.go` (static bootstrap, TCP proxy, ECDS with complete and file capture, ECDS network, default chain). The `spare_route` assertion (a static route config source with no parsed user) moves to `discovered_route` in `ecds-network`. Where the recording differs (§5), the test asserts what Envoy writes and the phase record says why.
- **Completeness:** a test lists the expected case × version pairs and fails when one is missing, so a glob that matches nothing can't pass.
- **Hand-built dumps (R6):** if the owner keeps the replacement commit, the recordable ones are removed once their assertions run on recordings. What stays either way, and why:
  - `cluster-selectors`, `matchers` (custom matcher), `route-actions` (`filter_action`): `example.*` extension types Envoy doesn't register.
  - `coverage`: a route config Envoy would reject (`virtual_hosts: 1`). Its unreadable-section case is built inside the test.
  - `ecds` is not among them: its `wrong_type` entry is recordable (§9). It goes with the other recordable dumps if the replacement is kept, and stays next to its recordings otherwise.

## 4. Out of scope

- kgateway recordings (`hack/record-dumps.sh`) and the scenario tree.
- Cluster ECDS and upstream network filters: clusters aren't read (P-010 rule 3).
- CI: the repo has none. Recording stays a manual step, like the kgateway corpus.

## 5. Findings from the spike

Spike: one Envoy with the static, LDS, HTTP and network ECDS listeners; then the `ecds` case alone; then `ExtensionWithMatcher` from ECDS. Both versions.

| # | What Envoy writes | What the hand-built dumps assume | Effect |
|---|---|---|---|
| F1 | One `EcdsConfigDump` section per filter category, in key order: `ecds_filter_http`, `ecds_filter_network`, `ecds_filter_upstream_http` (`config_dump_handler.cc`, a `std::map` of tracker callbacks) | `ecds-network` has no ECDS section | The parser counts only HTTP and upstream HTTP subscriptions, so with any network subscription the section map is unknown, and an HTTP ECDS filter whose name and type match an entry is unresolved with an `ecds-ambiguous` warning. This is fail-closed, not wrong. When the network subscription may deliver an HCM, staying unresolved is right: the HCM's own HTTP subscriptions are inside its ECDS entry and the parser can't see them. A filter with a default and no matching entry still resolves in a complete capture. |
| F2 | — | — | For an ambiguous filter, text output says `unresolved: no ECDS config in this dump` next to a warning that the config is in the dump. The row text is wrong. |
| F3 | Inline route configs of LDS listeners and of an ECDS-discovered HCM are in `static_route_configs` | Only bootstrap inline route configs; an unused one is invented (`spare_route`) | Real input for "a static route config source whose user isn't parsed". |
| F4 | Bootstrap, Clusters, ScopedRoutes and Secrets sections | Not present | More `ignored` sections in coverage. No other effect expected. |
| F5 | An empty ECDS file is rejected, and the listener still goes active on the default | — | The default and `none` cases are recordable; matches the parser's rule. |

F1 (P3: missed resolution, fail-closed) and F2 (P3) are in the neutral core, and no kgateway recording can show them, because kgateway uses no ECDS.

## 6. Fixing what the recordings show

Done in sub-phase 11.1 (`phase-11.1-complete.md`). As built, the map also stays unknown for any `HttpConnectionManager` type (drain-aware too) and for an ECDS entry that itself subscribes.

Recording finishes first (plan steps 1–4). Fixes come after, as a stabilization sub-phase 11.1 the owner approves:

- **F1:** count network subscriptions on listener network filters as `ecds_filter_network`, so the section map resolves when every category is accounted for. The map stays unknown when a network subscription allows the HCM type, as it does today for a router from ECDS. Tested on `ecds-mixed` (resolves). The case where a network subscription allows the HCM type, so the map must stay unknown, needs an HTTP entry next to a discovered HCM; no recording has one, so 11.1 adds one to `ecds-network` or tests it with a dump built in the test.
- **F2:** the row text for an ambiguous filter. `ecds-mixed` shows it today; after F1 no recording stays ambiguous, so the test uses a dump built in the test (for example two config sources for one name, as in `TestECDS_SubscriptionKey`).

Further findings from the full recordings join the same list.

## 7. Risks

| Risk | Mitigation |
|---|---|
| Docker or the image tag is gone later | The recordings are committed; the script is only needed to re-record. Tags are exact. |
| Re-recording is noisy | R3: timestamps only, or a documented order that no behaviour test pins; goldens snapshot the committed recording and change only through a reviewed `-update`. |
| A recording does not show the intended state (warming, default) | The script waits for `config/expect` and fails otherwise; tests assert each case's target on both versions. |
| Repo size | About 110 KB per dump (72 KB is the bootstrap node's extension list); 7 cases × 2 versions ≈ 1.5 MB. The scenarios are 8.7 MB. |

## 8. Release

Recording only (steps 1–4): no tag, test data only. With sub-phase 11.1: patch `v0.8.1` (parser and render fixes, no API change), notices per the program.

## 9. As built

| Item | Result on 1.38.7 and 1.39.6 |
|---|---|
| Cases | Seven, all recorded: the six of §3.2 plus `ecds-mixed`, which needs its own Envoy (§3.2). |
| `wrong_type` | Recordable. When listener `typed`, which allows RBAC, subscribes first, Envoy keeps its RBAC entry in the dump; listener `web` allows only Lua, and the parser leaves its slot unresolved. With `web` first, Envoy rejects the RBAC entry and it is not dumped. |
| `ExtensionWithMatcher` from ECDS | Recordable. |
| Default chain with a `filter_chain_match` | Envoy accepts and dumps it. |
| Warming listener | Two-step LDS; `pending` stays `warming_state`. |
| Two fresh runs | Equal after removing `last_updated`, except for the node's extension list in the bootstrap, ECDS entries and `static_route_configs`, which change order. |
| One read to the next | Envoy writes the node's build metadata in a new key order on every read, so the script compares and writes sorted keys. |
| Text output against the hand-built goldens | Same, except the extra `ignored dump sections` line (F4) and the new `typed` listener in `ecds`. |
| Hand-built dumps left | `cluster-selectors`, `matchers`, `route-actions`, `coverage` (§3.5), once the replacement commit is kept. |
