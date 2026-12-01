Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh, status ok)
Scope: phase 11, round 3 (fixes for round 2)
Dimensions: both (phase)
Diff: 3eb1a0e..8766ecb, without goldens and deleted hand-built dumps (listed by name)
Timing: on time
Note: local file links in the report were rewritten to repo-relative paths (hygiene test).

Round 2 fixes the specific Bash trap-ordering bug and the serialized-text build check. Three recorder bugs remain at both `11bedd4` and `8766ecb`. The fixture replacement is still the separate, droppable tip commit.

1. **P1 · correctness — A failed or interrupted publish can leave half a recording.** Round 2 #2 is partially resolved. With one writer, both files are staged before either final file changes. Once the first `mv` succeeds, TERM or a failed second `mv` leaves the new dump beside the old sidecar, or leaves the sidecar missing on a first recording. Cleanup only removes the temporary files. The narrowed comment accurately describes the staging window, but the original failure case remains during publication. [hack/record-envoy.sh:105](../../../../hack/record-envoy.sh)

2. **P1 · correctness — Concurrent runs share staging files.** Both runs use the same `.tmp` paths for a given case, version, and output directory. Either run’s EXIT trap can unlink the other’s staged files, even if the exiting run failed before staging anything. If both runs open the same temporary file, one can also keep writing through its open descriptor after the other renames that file into place. This defeats the staging guarantee and can corrupt the published dump. [hack/record-envoy.sh:29](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:109](../../../../hack/record-envoy.sh)

3. **P1 · correctness — A Docker name conflict can delete another container.** Moving `created=1` before `docker create` closes the exact TERM window in round 2 #1. It also makes cleanup run when Docker rejects creation because `xdsview-record-$$` already exists. A container left by a killed run can still own that name when its PID is reused. The new invocation then force-removes a container it never created, violating R2’s ownership boundary. [hack/record-envoy.sh:23](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:27](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:72](../../../../hack/record-envoy.sh)

4. **P2 · correctness — The approved design still requires the optional fixture deletion.** Round 2 #3 is fixed in the plan step and completion gate. R6 still says only unrecordable fixtures may stay and requires their README, while design §3.5 says the recordable fixtures are removed once their assertions move. Dropping `8766ecb` leaves six recordable fixtures and no fixture README, as D-025 permits. The retained-fixture state still conflicts with the written requirement. [design.md:24](../../../../docs/phases/phase-11/design.md) · [design.md:89](../../../../docs/phases/phase-11/design.md) · [docs/decisions.md:237](../../../../docs/decisions.md)

5. **P2 · correctness — The recorder design still omits the golden exception.** Round 2 #4 is fixed in design §7 and the standalone README, as triaged. Design §3.4 still tells readers that tests match reorderable entries by name without qualifying that rule. A reviewed `ecds-network` re-recording can legitimately change the positional `RS0` and `RS1` entries in the goldens under R3. [design.md:83](../../../../docs/phases/phase-11/design.md)

Round 2 **#5 and #6 are resolved as triaged**. The plan follows design §6’s input choices, and the recording test decodes `server_info.version` before comparing the version and build SHA. The findings above come from source inspection. I relied on the author’s Go and Docker results for both commits.
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 | Interrupt between the two renames can mix old and new | correctness | reviewer | reject: the recordings are tracked files, reviewed through `git diff` before any commit, and git restores them; making two renames atomic needs a directory swap with rollback, complexity no requirement needs | The script comment and design §3.4 now state the window. |
| 2 | Concurrent runs share staging files | correctness | reviewer | accept | Temp files carry the run's PID (`.tmp-$$`); cleanup removes only this run's. |
| 3 | Name conflict can delete another container | correctness | reviewer | accept | A failed `docker create` clears the mark before exiting, so cleanup never removes a container this run didn't create. |
| 4 | R6 and §3.5 still require the deletion | correctness | reviewer | accept | Both are conditional on the owner keeping the replacement. |
| 5 | §3.4 omits the golden exception | correctness | reviewer | accept | §3.4: behaviour tests match by name; goldens follow the committed recording (R3). |

Only one P1 is rejected, with a reason; no P1 or P2 is open. Loop stopped here: what remains is the rejected publish window.
