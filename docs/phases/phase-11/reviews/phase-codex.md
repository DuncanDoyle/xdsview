Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh, status ok)
Scope: phase 11
Dimensions: both (phase)
Diff: ceaba59..987424f, filtered: the full diff (2.1 MB) is over the reviewer's input limit, so recordings, goldens and the deleted hand-built dumps were listed by name and read from the repo
Timing: on time
Note: local file links in the report were rewritten to repo-relative paths (hygiene test).

## Phase 11 review

Steps 1–4 have open findings. `987424f` is independently droppable at the code and data level. The recorder and R3 findings also apply to `39d4fb8`.

### Findings

1. **P1 · correctness — Interrupting the recorder can leave Envoy running.** The script installs only an `EXIT` trap. A shell-only check with the host Bash confirmed that this trap does not run when Bash terminates on `SIGINT` or `SIGTERM`. Once Docker has created the container, either signal can bypass cleanup and leave the container and its published admin port behind. The author’s forced `expect` failure exercised a normal error exit. [hack/record-envoy.sh:26](../../../../hack/record-envoy.sh)

2. **P1 · correctness — A failed final `/server_info` request can damage an existing recording.** The script overwrites `config_dump.json` and opens `server_info.json` for truncation before the final fetch and projection succeed. If Envoy exits between the accepted dump and that request, the script returns an error after leaving a new dump and an empty or partial `server_info.json`. Fetch and validate the metadata before publishing either file. [hack/record-envoy.sh:97](../../../../hack/record-envoy.sh)

3. **P1 · correctness — The polling time limit does not bound a stalled request.** Both loops limit the number of attempts, but neither `curl` call sets a request deadline. An admin connection that accepts the request and never finishes the response can block the first attempt indefinitely, so the recorder never reaches its timeout or cleanup. [hack/record-envoy.sh:46](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:83](../../../../hack/record-envoy.sh)

4. **P2 · correctness — Bash here-strings create host temporary files.** Both JSON paths pass dump bodies to `jq` with `<<<`. I checked the same redirection with a committed dump on the host’s Bash 3.2 and got `cannot create temp file for here document` under the read-only sandbox. This violates R2’s filesystem boundary. The design and README also say Docker is the only dependency, although the script invokes host `curl` and `jq`. [hack/record-envoy.sh:39](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:84](../../../../hack/record-envoy.sh) · [testdata/standalone/README.md:8](../../../../testdata/standalone/README.md)

5. **P2 · architecture — The JSON goldens pin an order R3 explicitly permits to vary.** The `ecds-network` README says `discovered_route` and `router_route` can swap between fresh runs. The parser assigns `RS` IDs in dump order, and the byte-for-byte golden fixes `discovered_route` at `RS0` and the inline route’s `reported` link at `RS1`. A valid re-recording with the reverse order fails the suite until the golden is rewritten. Preserve Envoy’s section order in the recording and make the standalone comparison insensitive to the documented permutation while still verifying that `reported` points to the correct source. [ecds-network/README.md:6](../../../../testdata/standalone/ecds-network/README.md) · [envoy-1.38.7.json:104](../../../../testdata/golden/standalone/ecds-network/envoy-1.38.7.json) · [cmd/krp/main_test.go:87](../../../../cmd/krp/main_test.go)

6. **P2 · correctness — Several migrated parser assertions are weaker under R5.** The TCP and network-ECDS tests formerly checked listener positions and fixed occurrence IDs. Both recordings preserve the old listener order in those cases, but the new tests look up listeners by name and derive the expected IDs from the parsed listener ID. A listener-ID reassignment can now pass those focused tests. The `spare_route` replacement also checks the unused static source only by kind and name. Its old assertion compared the complete source record. The corresponding `discovered_route` occurrence can be checked against its position in each input dump without fixing its position across runs. The CLI goldens still capture these positions in the checked-in recordings. [pkg/envoy/parser/correctness_test.go:47](../../../../pkg/envoy/parser/correctness_test.go) · [pkg/envoy/parser/correctness_test.go:80](../../../../pkg/envoy/parser/correctness_test.go) · [pkg/envoy/parser/correctness_test.go:402](../../../../pkg/envoy/parser/correctness_test.go)

7. **P2 · correctness — Design §6 names the wrong recordings for the proposed 11.1 checks.** The positive mixed case is `ecds-mixed`. In both `ecds-network` recordings, the HTTP ECDS section has no entries and the only installed entry is the network HCM. The discovered listener therefore exercises unknown HTTP filters, and `ecds.router` exercises a default in a complete capture. Neither provides the ambiguous HTTP row §6 names for F2. The current `TestECDS_MixedCategories` correctly pins the fail-closed behavior on `ecds-mixed`. [design.md:118](../../../../docs/phases/phase-11/design.md) · [ecds-network/config_dump.json:3116](../../../../testdata/standalone/ecds-network/envoy/envoy-1.38.7/config_dump.json)

8. **P2 · correctness — The standalone commit’s documentation assumes the optional deletion.** At `39d4fb8`, the roadmap says only unrecordable fixtures stay, but all six recordable hand-built dumps are still present alongside the recordings. The implementation plan also still sets the completion threshold at twelve pairs, while the implementation and phase status require fourteen. D-025 and design §9 already make the deletion conditional on the owner’s decision. The roadmap and plan should describe the same two valid commit states. [docs/roadmap.md:138](../../../../docs/roadmap.md) · [implementation-plan.md:26](../../../../docs/phases/phase-11/implementation-plan.md) · [docs/decisions.md:237](../../../../docs/decisions.md)

9. **P3 · correctness — The completeness test checks presence but can accept a mislabeled dump.** It searches `server_info.json` for `/<version>/` and checks that the dump parses with at least one listener. Copying a 1.38.7 dump over its 1.39.6 counterpart while leaving the 1.39.6 sidecar in place passes this test. Both dumps expose their actual build version and revision in the bootstrap node, which can be compared with the decoded sidecar. [pkg/envoy/parser/standalone_test.go:84](../../../../pkg/envoy/parser/standalone_test.go) · [tcp-proxy/config_dump.json:3039](../../../../testdata/standalone/tcp-proxy/envoy/envoy-1.38.7/config_dump.json)

### Verified

- Both versions contain the requested payloads, including `pending` in `warming_state`, both active default variants, the RBAC `wrong_type` entry alongside `web`’s Lua-only subscription, `discovered_route`, the populated default-chain match, both mixed ECDS sections and entries, and the `/private` ext_proc override. All fourteen dumps have sorted object keys.
- The parser corpus, provenance invariance, and CLI text and JSON goldens include the recordings. The kgateway policy and version-table tests exclude them. The phase changes no library code. At `987424f`, the four remaining synthetic fixtures have documented reasons under R6.

GitHub DNS resolution failed, so I read the Architecture guidelines from the local coordination checkout at `f96b6f3`. I relied on the author’s Go and Docker results for both commits. No files were edited.
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 | Interrupt can leave Envoy running | correctness | reviewer | accept | `trap 'exit 130' INT TERM` exits through the EXIT trap. Checked: `TERM` during a recording exits 130 and leaves no container. |
| 2 | Failed `/server_info` can damage a recording | correctness | reviewer | accept | Both files are fetched and checked (state `LIVE`, the expected version) before either is written. |
| 3 | No deadline on a stalled request | correctness | reviewer | accept | Every admin request goes through `curl --max-time 5`. |
| 4 | Here-strings make host temp files; curl and jq not named | correctness | reviewer | accept | Here-strings replaced by pipes; script header, design §3.4 and README name Docker, curl and jq. |
| 5 | JSON goldens pin an order R3 lets vary | architecture | reviewer | accept, docs only | Verified: `ecds-network` goldens fix `RS0`/`RS1`. Goldens are a snapshot of the committed recording; re-recording goes through a reviewed `-update` anyway. R3 and D-025 now say so. Order-insensitive goldens would be complexity no requirement needs. |
| 6 | Migrated assertions weaker | correctness | reviewer | accept | `wantDumpPositions` checks every listener ID against its position in the raw dump (TCP proxy, ECDS, ECDS network); the unused static source is compared as a whole record, with its ID from its raw position. |
| 7 | Design §6 names the wrong recordings | correctness | reviewer | accept | §6: F1 tested on `ecds-mixed`; the "must stay unknown" case and F2 need a dump built in the test or a new listener. |
| 8 | Commit A docs assume the deletion; twelve vs fourteen | correctness | reviewer | accept | Roadmap at commit A says the six recordable hand-built dumps stay until the owner chooses; the replacement commit changes it. Plan says fourteen. |
| 9 | Completeness test accepts a mislabeled dump | correctness | reviewer | accept | The dump's own build SHA (bootstrap node) must match `server_info`. |

All fixes are in a commit before the replacement commit, which stays last. The fixed script re-recorded all fourteen in scratch: equal to the committed ones except `last_updated` and the documented hash orders.
