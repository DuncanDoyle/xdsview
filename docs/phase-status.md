# Phase status

## Phase
Phase: 13 — Skipped listeners unknown (#35, E16)
Base: bcb32b75d981eae6a580cf6d5c758c67d895715c
Author: anthropic (claude-opus-5-5)
Advisory: none
Docs: docs/phases/phase-13/
Status: complete (2026-12-20); released as `v0.10.0` (2026-12-22). Next phase not started: Phase 14 (#34) waits on the owner (option 1 or 2)

### Queue
- [x] Q1 Design + plan Codex review, triage — reviews/design-codex.md: 3 P2, 1 P3, all accepted; design r2 (R4 scoped to the used section, renamed `SkippedListenersUnknown`)
- [x] Q2 Owner approved design r2 (2026-12-20)
- [x] Q3 Plan steps 1–3: tests (fail before the change, pass after), `Coverage.SkippedListenersUnknown`, fixture `listener-list-unreadable`, README, D-027; no existing golden changes
- [x] Q4 Codex phase review, triage — reviews/phase-codex.md: 3 P2, 2 P3; r2 `reviews/phase-r2-codex.md`: 2 P2 (docs); r3 `reviews/phase-r3-codex.md`: 2 P2 (docs wording); all accepted and fixed
- [x] Q5 Close: `phase-13-complete.md`, roadmap
- [x] Q6 Program: E16 edge status and the xdsview contract row record Phase 13 in the `v0.10.0` candidate (program session, 2026-12-20; after the tag, the session moves `v0.10.0` into the version list)
- [x] Q7 Release `v0.10.0` (2026-12-22) on `5560348`: Codex release review `reviews/release-0.10.0-codex.md` (1 P1 accepted, fixed in #41 after two Codex rounds, `release-0.10.0-r2-codex.md` and `-r3-codex.md`; 1 P4 deferred, the owner decides on an issue); consumer check passed; `ci` green on main and on the tag; owner approved the exact SHA

### Exit gates
- [x] tests/vet pass (2026-12-20: gofmt, vet, go test, hygiene test)
- [x] all queue items done or deferred (Q6, Q7 are release steps)
- [x] design+plan cross-model review + triage: reviews/design-codex.md
- [x] phase cross-model review + triage: reviews/phase-codex.md, phase-r2, phase-r3
- [x] decisions.md / design / plan in sync with code
- [x] phase-13-complete.md written, roadmap updated, queue closed

## Sub-phase
none

## Program
Program file: https://github.com/DuncanDoyle/kgateway-tooling/blob/main/program.md
Waiting on: nothing. Open `cross-repo` here: #34. #35 closed with a root-cause comment.
Consumers: `v0.10.0` adds `Coverage.SkippedListenersUnknown` for E16 (additive; notice kgwctl#27); earlier: `v0.9.0` adds kgateway filter links (more `FilterLink` claims, link evidence names v2.5.2) for E15 consumers; `v0.8.1` is a parser and render bug fix (F1, F2) for every consumer. E16 (`v0.8.0`): kgwctl Phase 4c.3. E15 (`v0.7.3`): kgwctl `proxy routes`, kgwctl Phase 6 via E7, Snellius Phase 12. E6, E11, E13 available.

## Carry-over (for later phases)
- A4 (cross-module filter links) and E4 (sealed assertion kinds): owner decides, tracked in the program.
- #26 (P2) kube source: cancellation through an API-server proxy, not a requirement (owner, 2026-11-05).
- #30 (stays open): fields kgateway writes only in shapes no recording shows yet: oauth2's JWT slot, the `*_enabled` auth-metadata helpers, the `basicAuth`/`apiKeyAuth` disable entries. Map once a dump shows them (owner, 2026-12-01).
- #34: link one policy field to several filters (two-codec compression); the consumer passes the policy spec in, and the kgateway module compares.
- Phase 7 deferred (D-011): resumes only on a named convergence question from the program.

## Notes
- 2026-12-22: released `v0.10.0` on `5560348` (main after #38, #40 and #41), approved by the owner on that exact SHA. Release review (Codex, `v0.9.0..f13c9c7`) found one P1: README and live-mode error hints named `get pods`, but krp lists pods and `--deployment` gets the Deployment. Fixed in #41 (two Codex rounds, the last with no findings). One P4 (the CI gofmt step splits file names on spaces) deferred to the owner. Consumer check: `go get` and `go install` at the candidate, and the whole README library example builds and runs. `ci` passed on main and on the tag (run 51058627973). Notice kgwctl#27; #35 closed with a root-cause comment; program session told.
- 2026-12-20: owner approved Phase 13 design r2 (D-027). Phase 13 closed: `phase-13-complete.md`. Draft PR #38 carries it; CI passed on `00cc212`. README fix on `duncandoyle/readme` reviewed by Codex rounds 3–7 (round 7: no P1 or P2), local. Release pack drafts in the session scratch folder.
- 2026-12-04: Phase 13 implemented on `duncandoyle/listenersUncounted` (local) while the owner was away, before design approval. Codex: design review (3 P2, 1 P3) and three phase rounds (3 P2 + 2 P3, then 2 P2 and 2 P2 on doc wording), all accepted and fixed; the last two one-phrase fixes not reviewed again. Waiting on the owner: approve design r2; then close, the program E16 update, and `v0.10.0` through the release gate. README refresh on its own local branch `duncandoyle/readme` (Codex two rounds); older README text at the JSON table (`ambiguous` as a claim certainty) and the TUI section is left for a follow-up.
- 2026-12-02: every tag now goes through the skill's release gate (AGENTS.md §23). `v0.8.1` and `v0.9.0` predate it and were tagged without CI or a pre-release check. Retroactive check on `v0.9.0`: `go get …@v0.9.0` and `go install …/cmd/krp@v0.9.0` from the module proxy build, and the README library example runs on scenario 11. It found the README stale (status line, "Planned" list, "not yet published"). `.github/workflows/ci.yml` adds gofmt, vet, tests and a hygiene check on pull requests, `main` and `v*` tags.
- 2026-12-01: Phase 12 closed on `duncandoyle/policyFields`, local only. Codex round 4 confirmed the round 3 fix and the rebase, and found two record-consistency P2s, fixed; round 5 checked those fixes. Release step: owner said go; the coordinating session merges and tags `v0.9.0`, then the program file and notices to kgwctl and Snellius.
- 2026-12-01: owner accepted the ECDS filter-chain drain gap (11.1 review #2b) as a documented limit: a chain draining after an in-place update isn't in the dump, so for one drain window its ECDS subscription can own the entry the section map attaches. Removed from the carry-over; D-025 says so.
- 2026-12-01: owner said go on Phase 12: Codex round 4, release `v0.9.0` (the coordinating session merges and tags), unrecorded cases left on #30. Branch `duncandoyle/policyFields` rebased onto `066266e` (`v0.8.1`); D-025 stays Phase 11's, Phase 12's is D-026. Tests and goldens unchanged by the rebase.
- 2026-12-01: Phase 12 (#30) on `duncandoyle/policyFields`: scenario 11 recorded on kgateway v2.5.2; owner approved design r2; plan steps 1–5 done; Codex phase rounds 1–3 fixed (rounds 2–3 drifted to helper shapes kgateway doesn't emit). Two-codec compression stays unplaced (#34).
- 2026-12-01: sub-phase 11.1 and Phase 11 closed on `duncandoyle/plainEnvoy`, local only. 11.1: four Codex rounds; round 1 #2b (filter-chain drain) deferred to the owner, round 3 #1 kept as a fail-closed limit after its fix was reverted in round 4. Release step: owner said go; the coordinating session merges, pushes and tags `v0.8.1`, then the program and consumer notices.
- 2026-12-01: owner decisions, all as recommended: keep the replacement commit; agrees with rejecting r3 #1 and r6 #1; sub-phase 11.1 approved (F1: resolve HTTP ECDS only when no network subscription can deliver an HCM; F2: row text consistent with the warning); release after 11.1: owner said go, the coordinating session merges to main and tags v0.8.1. This session stops at local commits.
- 2026-12-01: plan steps 1–4 done on `duncandoyle/plainEnvoy`, not pushed. The replacement of the hand-built dumps is the last commit and can be dropped; every commit before it passes go vet and go test on its own. Codex phase review: seven rounds, the last with no P1 or P2.
- 2026-12-01: owner approved design r2. Replace vs keep the recordable hand-built dumps is not decided: replacement goes in a separate, last commit that can be dropped. Sub-phase 11.1 (F1, F2) not approved yet.
- 2026-12-01: owner asked for A8 as its own work ("in whatever shape or form you think is needed"). Phase 11, branch `duncandoyle/plainEnvoy`. The kgateway#15067 carry-over line is removed: the comment with the cost and stale-collision data was posted on 2026-11-26.
- 2026-11-30: owner said go: merged to `main` (`ca6ad4c`, fast-forward), pushed, tagged `v0.8.0`. No CI workflows in the repo. Program session asked to update E16. After the owner reloaded the gh token: #33 closed, notice kgwctl#20.
- 2026-11-30: owner approved design r2. Implemented; the provenance gap keys on a partial listener section, so a skipped HCM also counts (design §3.3, as built).
- 2026-11-30: owner said start Phase 10 (#33, E16), branch `duncandoyle/listenersOnly`. Owner agreed: entry warnings carry no section index; `Coverage.Listeners` scopes them (comment on #33).
- 2026-11-29: owner said go on patch `v0.7.3` (branch `duncandoyle/certEnum`): rule 3 drops a claim whose certainty or `IndexCertainty` is outside the enum (P4 from kgwctl's Codex); `Module` and `ModuleName` docs say a wrapper replaces `kgateway.New()`, never beside it (program session, E15 `a5aa0ba`). Codex review (`reviews/cert-enum-codex.md`): safe for a patch, three findings fixed. Owner said go: merged, tagged `v0.7.3`; notices kgwctl#19 and the downstream CLI repo #1.
- 2026-11-28: kgwctl reported the index-certainty tie (unset beat an explicit marker). Owner said go: fixed (`9d9fb1d`), Codex round 5 clean, patch `v0.7.2`; notice kgwctl#18.
- 2026-11-28: owner said fix both kgwctl notes. Four Codex rounds (`reviews/kgwctl-notes-codex.md`). Released as patch `v0.7.1`; notice kgwctl#17.
- 2026-11-27: D-023 (wrapping module) merged to `main` and pushed (`7094201`), no tag; Snellius told. Two kgwctl notes added to the carry-over, waiting on the owner. Program E15 commit waits in the program session.
- 2026-11-26: Phase 9 closed. Owner said go: merged to `main`, tagged `v0.7.0`. Strategies draft sent to the Snellius and program sessions (owner read it).
- 2026-11-26: owner decisions 1–4 done: bootstrap listeners need no attribution (`a503fc4`, scope fixed `ae0955d`); kind capture with kgateway v2.5.2 matched the fixtures, added as scenario 10 (`86357d8`..`77215bd`); `Index.Inputs` with gap reasons, `Complete` and `Exhaustive` (`ad3dcf6`, `5887ced`, `aefc86c`); Codex rounds r6 and r7 triaged and fixed. Decision 6: both upstream asks are already U2 (kgateway#15067, #15068); the new cost evidence and stale-collision case await the owner for a comment. Decision 5: strategies draft (local, not published), Codex-reviewed, not yet sent. Next, owner: send the draft; merge, push, tag `v0.7.0`; phase record; program E15; notices.
- 2026-11-26: owner discussion on route attribution and Snellius visibility. Agreed direction, not yet built: visibility becomes a pluggable strategy in Snellius (owner idea); xdsview supplies evidence only. Codex consult `reviews/visibility-strategies-codex.md`: feasible; xdsview adds, before the tag, a per-block route-input list (candidates, evidence, specific gap reasons, independent of cluster existence); Snellius owns strategies (`require-route-metadata`, `require-all-route-candidates`, `trust-current-route-inventory` needs a D-085 exception, `require-dump-access` as a separate operator view). Owner view: the stale-collision leak is rare and time-bound, so prefer proportionate rules over fail-closed for it; a coarse "who may see the dump at all" gate comes first. Open for the owner: (1) bootstrap listeners as "nothing to attribute"; (2) kind capture for listener/vhost `merge.*`; (3) a last Codex pass; (4) build the route-input list; (5) send the strategy proposal to the Snellius and program sessions; (6) upstream asks: `EnableRouteSourceMetadata` default-on (measured about 155 bytes per route, 0.1% of a real 1.2 MB dump, 7% of its route section), unambiguous route names behind a setting. Then merge, push, tag `v0.7.0`, `phase-9-complete.md`, program E15, notices. Scratch: a numbers-only size check script (local, not published).
- 2026-11-25 (night): 9.3 done; phase review plus five fix rounds. `Dependencies` is now a fail-closed enumeration with an independent oracle test (`oracle_test.go`). Corpus: no route block is gap-free (kgateway listeners: `gatewaySource` closed by consumer context, `routeSource` ambiguous without `route_source` metadata; static bootstrap blocks always gapped). Owner, pending: (1) kind capture for listener/vhost `merge.*` (R5) or accept fixtures; (2) accept that static bootstrap blocks and non-HCM network filters always gap; (3) a last Codex pass or stop; (4) merge to main, push, tag `v0.7.0`; (5) program file update (E15) and notices to kgwctl and Snellius. Close: `phase-9-complete.md` still to write.
- 2026-11-25 (night): 9.3 done. Part B ported krp to `Compose`/`Select`/`Narrow`/`Prune` with D-022, moved `-o json` to `v1alpha2`, and deleted `origin`, `filter` and the model provenance fields. Parity with the old path held on 671 outputs before the oracle was deleted. Text goldens unchanged; JSON goldens are the new shape. Open for the phase review: part A item 6 (regex matchers, `Route.Cluster`), the `Compose` benchmark. Carry-over items on Phase 8 P1s, `origin.ObjectForName` and `origin` ownership are now handled by the kgateway module and `NameMapper`.
- 2026-11-25 (late): 9.4 done and reviewed (Codex, 9 fixes). Consumer reviews done; API lockable. Next: 9.3. 9.3 must know: `Prune` keeps reported static sources; `RouteConfigUse.Chain` moves with `Route.Chain`; a static listener's Status still says active; cluster upstream ECDS not read (recorded risk); Snellius gaps (policyRecord, dropped, gatewaySource) and kgwctl selection rules are in design §5–§7. All on local branch `duncandoyle/phase9`; nothing pushed beyond `8d381f6`.
- 2026-11-25: 9.4 done on the local branch: static listeners, network filter IDs, default chain, missing RDS, ECDS, matchers, route actions, coverage. Every corpus text and JSON golden changed (bootstrap listeners, coverage line); nine deviations in phase-9.4-complete.md. Not yet cross-model reviewed.
- 2026-11-25: 9.1 and 9.2 done on local branch `duncandoyle/phase9` (not pushed); Codex review of both triaged, four fixes in. Owner, pending: file the kgwctl and Snellius design-review requests (local drafts, not published; link needs `main` pushed); run 9.4 before 9.3?
- 2026-11-25: 9.2 done: `chain.Effective` keyed by route ID, `Tri`, slot IDs, wrappers; `render` hooks keyed by `Row`; contributions computed in krp. `chain` and `render` no longer import `origin`. Text goldens unchanged; JSON chain shape changed, contributions moved top-level. Four deviations in phase-9.2-complete.md.
- 2026-11-25: 9.1 done: IDs, sources and uses, typed warnings, `Capture`, `model.Prune`. Text goldens unchanged; JSON goldens additive. Six deviations listed in phase-9.1-complete.md (scenario 00 `main_route` waits for 9.4 static listeners).
- 2026-11-25: program adopted P-011 and P-012 ("Architecture guidelines", kgateway-tooling `dbf7140`). Review prompts link that section from now on (protocol step 7).
- 2026-11-25: owner chose API option 1 (D-020). Design draft `phases/phase-9/design.md` written; waiting on owner review before the plan.
- 2026-11-24: Phase 9 started at 40822d0 (owner: yes).
- 2026-11-24: design in progress (brainstorming). Owner decided: one tag at the end of the phase, break plus core correctness (option A). Open, asked and unanswered: API shape. Proposed option 1 (position-keyed claims: `parser.Parse` → read-only snapshot with occurrence IDs; `chain.Effective` keyed by ID; `provenance.Compose(snap, modules...)` returns flat claims; conflicts → ambiguous). Rejected: a parallel provenance tree (not additive), keeping `Mapper` (misses scope 4–5). Resume there.
- 2026-11-24: P-009 done (`263055d`). Owner: missing-RDS finding into Phase 9; kgwctl#13, snellius#68 filed; program `0b71089`; M-3 not approved.
- 2026-11-23: Phase 8 closed: phase review and four fix rounds (Codex); three P1s deferred to Phase 9 by the owner. OSS output identical to `v0.5.0`.
- 2026-11-23: program adopted P-010 (`c304e76`): Phase 9 contract break after P-009 (D-019). Phase 8 unchanged.
- 2026-11-22: owner reordered Phase 8 certainty-first (D-015, via program session). After Phase 8, this session runs the xDS convergence investigation (design only).
- 2026-11-22: architectural review. Phase 7 deferred (D-011), attribution states its certainty (D-012), downstream corpus removed (D-013). Phase 8 started.
- 2026-11-21: Phase 6 patch `v0.4.3` (sub-phase 6.7, #31): warning for a skipped HCM; narrowing keeps listeners mid-update. E6 cleanup planned as Phase 8 (#32).
- 2026-11-21: Phase 6 patch `v0.4.2` (sub-phase 6.6, #29): narrowing edge cases. #30 open (unmapped policy fields).
- 2026-11-21: Phase 6 patch `v0.4.1` (sub-phase 6.5, #28, D-010): attribution gaps and `RouteExtra`.
- 2026-11-21: Phase 6 closed: `v0.4.0` tagged, #27 closed, notices kgwctl#10 and snellius#63, program file `3b71687`.
- 2026-11-20: owner started Phase 6 as the E11 route view (D-008); intended vs accepted moved to Phase 7.
- 2026-11-05: library renamed to `xdsview` (D-007, `v0.3.0`).
- 2026-11-05: route origins without `--route` decided as option B (D-006): live mode lists HTTPRoutes. Shipped in `v0.2.1`.
- Phases 1–3 predate the workflow: no base SHAs, no cross-model review files, and no `-complete` records for 1.1 and 3.1–3.4 (summarised in `phase-3-complete.md`). Not backfilled.
- Phase records keep their original `docs/plans/...` paths in the text; D-001 maps them to the new layout.
