Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh, status ok)
Scope: phase 11, round 2 (fixes for round 1)
Dimensions: both (phase)
Diff: 39d4fb8..47b7f9e, without goldens and deleted hand-built dumps (listed by name)
Timing: on time
Note: local file links in the report were rewritten to repo-relative paths (hygiene test).

Round 2 found two recorder failure paths that affect both `3eb1a0e` and `47b7f9e`. The fixture replacement in `47b7f9e` remains the last commit and can be dropped independently. The plan still describes that optional commit as mandatory.

## Findings

1. **P1 · correctness — TERM during `docker create` can leave a container behind.** Docker can create the container before its CLI returns. If Bash receives TERM in that window, it runs the pending trap before `created=1` and the EXIT handler skips removal. I reproduced that trap ordering with a stand-in command: the shell exited 130 with `created` empty. The author’s mid-recording TERM check covers the path after creation. Round 1 #1 is only partially resolved. [hack/record-envoy.sh:27](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:70](../../../../hack/record-envoy.sh)

2. **P1 · correctness — A failed write can still damage an existing recording.** Round 1 #2’s specific failure is fixed: the final `/server_info` fetch and its LIVE and version checks happen before either file is opened. The two outputs still use separate truncating writes. A write error can leave the dump partial, and TERM between writes can leave a new dump paired with the old sidecar. The comment’s broader guarantee that a failure leaves the earlier recording whole is still false. [hack/record-envoy.sh:102](../../../../hack/record-envoy.sh)

3. **P2 · correctness — The plan still requires the droppable replacement.** Round 1 #8’s roadmap and fourteen-pair count are fixed. Step 3.4 still requires deleting the recordable fixtures and creating their README, and the completion gate still requires every retained hand-built dump to have a reason. At `3eb1a0e`, the six recordable fixtures remain and that README is absent, as D-025 permits. Dropping `47b7f9e` therefore leaves a supported commit state that fails the written gate. [implementation-plan.md:22](../../../../docs/phases/phase-11/implementation-plan.md) · [docs/decisions.md:237](../../../../docs/decisions.md)

4. **P2 · correctness — The golden exception is inconsistent across the recording docs.** The revised R3 supports the triage decision for #5: fresh recordings can reorder hash-backed lists, and reviewed goldens snapshot the committed input. Design §7 still says “no test pins” the order, and the standalone README says “never by position” immediately before explaining that goldens can reorder. Following those absolute statements would reject the same `ecds-network` golden changes the revised R3 permits. [design.md:128](../../../../docs/phases/phase-11/design.md) · [testdata/standalone/README.md:10](../../../../testdata/standalone/README.md)

5. **P2 · correctness — The plan retains the recording-only test instruction from round 1 #7.** Design §6 corrects the case selection and specifies an in-test dump for the remaining ambiguity check. Plan step 5 still directs those checks to run “on the recordings.” The two documents prescribe different inputs for the same check. [implementation-plan.md:24](../../../../docs/phases/phase-11/implementation-plan.md) · [design.md:118](../../../../docs/phases/phase-11/design.md)

6. **P3 · correctness — The new build check matches serialized text.** The SHA check in round 1 #9 catches the reported swap between the two committed Envoy builds. It also rejects a valid sidecar with reordered keys or compact JSON, while accepting a truncated sidecar that starts with the expected version prefix. Decoding the sidecar’s `version` field would check build identity independently of formatting. [pkg/envoy/parser/standalone_test.go:171](../../../../pkg/envoy/parser/standalone_test.go)

Round 1 **#3, #4, and #6 are resolved as triaged**. Every admin request has a deadline, the JSON paths use pipes and document their dependencies, and the parser tests recover listener IDs and the full unused static source from each input dump. Those positional IDs stay within their originating snapshot, consistent with P-011.

GitHub DNS resolution failed, so I used the Architecture guidelines from the local coordination checkout at `f96b6f3`. I relied on the author’s Go and Docker results for both commits. No files were edited.
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 | TERM during `docker create` leaves a container | correctness | reviewer | accept | `created=1` is set before `docker create`; removing a container that doesn't exist is harmless. Checked: TERM 0.3 s after start exits 130, no container left. |
| 2 | A failed write can still damage a recording | correctness | reviewer | accept | Both files go to `.tmp` files, then are renamed; cleanup removes the `.tmp` files. The comment now says what holds: until the renames, the earlier recording stays whole. |
| 3 | Plan requires the droppable replacement | correctness | reviewer | accept | Plan step 3.4 and the done gate are conditional on the owner keeping the replacement. |
| 4 | Golden exception inconsistent in design §7 and README | correctness | reviewer | accept | Both now say behaviour tests don't pin the order; goldens snapshot the committed recording. |
| 5 | Plan step 5 says "on the recordings" | correctness | reviewer | accept | Plan step 5 points at the inputs design §6 names. |
| 6 | Build check matches serialized text | correctness | reviewer | accept | The test decodes `server_info.version` and compares its SHA and version fields. |
