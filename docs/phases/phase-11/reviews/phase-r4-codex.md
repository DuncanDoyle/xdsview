Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh, status ok)
Scope: phase 11, round 4 (fixes for round 3)
Dimensions: both (phase)
Diff: 11bedd4..15d62b3, without goldens and deleted hand-built dumps (listed by name)
Timing: on time
Note: local file links in the report were rewritten to repo-relative paths (hygiene test).

Round 3 #2–#4 are partially resolved. #5 is resolved at both commits. `15d62b3` remains the separate, droppable tip commit. Dropping it restores the six hand-built dumps, their goldens, and the tests that use them.

1. **P1 · correctness — A signal can still make cleanup delete another container.** The new failure handler clears `created` when a name-conflict error returns normally. If TERM arrives while Bash is waiting for the conflicting `docker create`, Bash runs the pending signal trap before the `||` handler. The EXIT trap still sees `created=1` and force-removes the container that owned the name. The new handler also introduces the opposite failure path. If Docker creates the container but the client loses the response and returns an error, clearing `created` skips cleanup and leaves the container behind. Both paths violate R2 at both commits. [hack/record-envoy.sh:27](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:71](../../../../hack/record-envoy.sh)

2. **P1 · correctness — Staging files can still collide across PID namespaces.** The PID suffix separates concurrent runs in one PID namespace. Two processes in different PID namespaces can have the same `$$` and share the same `--out` directory. If they also share a Docker daemon, the run that loses the container-name race can still unlink the winner’s staging files on exit, because file cleanup checks only `dest`. The winner can then fail during publication. This remains possible at both commits. [hack/record-envoy.sh:24](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:29](../../../../hack/record-envoy.sh) · [hack/record-envoy.sh:111](../../../../hack/record-envoy.sh)

3. **P2 · correctness — Design §3.5 still contradicts the retained-fixture option for `ecds`.** R6 and the opening sentence of §3.5 now make deletion conditional. The `ecds` bullet still sits under “What stays either way” and says “the whole dump is replaced.” `2880bf4` retains that dump, as D-025 permits, so the bullet still gives the wrong outcome if the owner drops the tip commit. [design.md:89](../../../../docs/phases/phase-11/design.md) · [design.md:92](../../../../docs/phases/phase-11/design.md)

For #5, §3.4 now explicitly says behavior tests match reorderable entries by name and goldens follow the committed recording’s order. I found no additional defect introduced by the replacement commit. I reviewed both states by inspection and relied on the author’s reported Go and Docker results. [design.md:83](../../../../docs/phases/phase-11/design.md)
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 | A signal during a conflicting create can remove another container; a lost create response leaves one | correctness | reviewer | accept | The container name and temp files use a per-run token (PID, time, random), so a name conflict with another container can't happen in practice; the failure handler is gone, so a create that succeeded is always removed. |
| 2 | Staging files collide across PID namespaces | correctness | reviewer | accept | Same fix: the token is not just the PID. |
| 3 | Design §3.5 `ecds` bullet assumes the deletion | correctness | reviewer | accept | The bullet now covers both outcomes. |
