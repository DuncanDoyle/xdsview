# Phase 11 — Recorded Standalone-Envoy Dumps: implementation plan

Design: `design.md` (r2). One change for steps 1–4; sub-phase 11.1 only if the owner approves it. `go test ./...` and `go vet ./...` stay green.

Rules:
- A recording is never edited by hand. If it is wrong, fix the config or the script and re-record.
- Goldens change only through a reviewed `-update` run.
- The script writes only into its temp dir in the ignored scratch area and into `testdata/standalone/<case>/envoy/`.
- Code comments are 1–2 lines.

## Steps

1. **Script.** `hack/record-envoy.sh <envoy-version> [case ...]` (design §3.4): waits for `config/expect` with a time limit, two-step LDS by rename, `server_info` projection, cleanup on every exit. Check cleanup once on a success and once on a forced failure (a case whose `expect` can't hold).
2. **Cases.** Write `config/` for the six cases (design §3.2). Record each on `1.38.7` and `1.39.6`, twice in fresh containers; compare the two runs with `last_updated` removed and document any order that moves in the case README. Try, on both versions, and record the outcome:
   1. a populated `filter_chain_match` on the default chain;
   2. `wrong_type` through a second listener that joins an existing subscription (design §3.5);
   3. the `ecds-network` mixed case in the same Envoy as the discovered HCM, or in its own run if it changes the first listener's result.
3. **Tests.**
   1. Add the `standalone` glob to the krp text golden test and the provenance enumeration. Add a test that fails when a case × version recording is missing.
   2. Run every recordable-case assertion (design §3.5) on both recordings: parser `correctness_test.go` (`TestStaticListeners`, `TestNetworkFilters`, `TestECDS` and the rest that read these dumps), `accuracy_e2e_test.go`, `listeners_test.go`, chain `ecds_test.go`, and krp `correctness_test.go`. Assertions that hold move to the recordings. For each one that doesn't, record the decision: the test asserts what Envoy writes, or a defect becomes a tracked item.
   3. `go test ./cmd/krp -update` for the new goldens; review them.
   4. Only if the owner keeps replacement (D-025), in a separate last commit: remove the recordable hand-built dumps and their goldens; trim `ecds` to `wrong_type` if step 2.2 failed; write `testdata/fixtures/README.md` (R6).
4. **Docs.** Roadmap "Test Scenarios" section, `docs/decisions.md` entry for the new tree and the replace rule, phase record with the finding table and each assertion's outcome.
5. **Sub-phase 11.1 (owner approves).** Stabilization: F1 and F2 (design §6) and any defect from step 3.2, tests first at the `parser.Parse` and `render.Text` boundaries, on the inputs design §6 names (recordings where one shows the case, else a dump built in the test).

**Done (steps 1–4):** all fourteen case × version recordings (seven cases, two versions) present and checked by a test; two-run comparison done; every moved assertion runs on both versions; with step 3.4, every hand-built dump left has a reason; Codex phase review triaged with no open P1 or P2.

## Files

| File | Change |
|---|---|
| `hack/record-envoy.sh` | new |
| `testdata/standalone/<case>/` | new: config, recordings, README |
| `testdata/golden/standalone/` | new goldens |
| `testdata/fixtures/` | recordable dumps removed, `ecds` maybe trimmed, README |
| `testdata/golden/fixtures/` | goldens of removed dumps removed |
| `pkg/envoy/parser/*_test.go`, `pkg/envoy/chain/ecds_test.go`, `pkg/envoy/provenance/invariance_test.go`, `cmd/krp/golden_text_test.go`, `cmd/krp/correctness_test.go` | read the recordings |
| docs | design, plan, decisions, roadmap, status |
