Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh; status ok)
Scope: phase 13
Dimensions: both (phase)
Diff: bcb32b7..6726893
Timing: on time

Links were made repo-relative; the text is otherwise verbatim.

## Findings

No P1 findings. The flag is set on both reachable whole-list loss paths in the listener section selected by `Coverage.Listeners`. Full and listener-only parsing share that decoder. Individual entry skips, omitted or `null` lists, empty arrays, skipped HCMs, and sections outside the selected one leave the flag false. The listener-envelope failure also sets it defensively. That branch is unreachable after the current `@type` probe because both list fields remain raw JSON. [Parser selection](../../../../pkg/envoy/parser/parser.go#L109) · [Listener decoding](../../../../pkg/envoy/parser/parser.go#L351)

### Findings

1. **P2 · correctness · README.md:136 — The public contract leaves the flag’s scope ambiguous.** The README and parser package doc say “a listener list” without explicitly tying it to `Coverage.Listeners` or stating the `null` exception. D-027 records both rules, but describes section choice as the consumer’s call. The parser chooses the section it decodes. kgwctl separately decides whether that section provides eligible evidence. A later unreadable `@type` can leave the flag false while kgwctl still reports a fallback gap. Document that distinction and state that when the flag is true, the total is unknown even if `listener-skipped` warnings provide a partial count. The field comment already scopes the flag correctly, and the fixtures README accurately describes the input. [README](../../../../README.md#L136) · [Package doc](../../../../pkg/envoy/parser/parser.go#L15) · [Field comment](../../../../pkg/envoy/model/envoy.go#L29) · [D-027](../../../../docs/decisions.md#L259) · [Fixtures README](../../../../testdata/fixtures/README.md#L11)

2. **P2 · correctness · docs/decisions.md:268 — The Go compatibility note omits the unkeyed-literal break.** Adding the third field makes an existing two-value `model.Coverage` literal fail to compile. D-024 explicitly qualified the same kind of change. Carry that qualifier into D-027 so Go consumers can assess the upgrade. The JSON change is additive. [D-027](../../../../docs/decisions.md#L268) · [D-024 precedent](../../../../docs/decisions.md#L219) · [Coverage](../../../../pkg/envoy/model/envoy.go#L24)

3. **P2 · correctness · docs/phases/phase-13/implementation-plan.md:26 — The close step leaves the E16 contract update until after release.** The design likewise puts the program update after the release gate. The coordination protocol calls for updating the edge status and contract table at phase close, then proposing the tag, then notifying consumers. The current sequence allows the tag to ship while the shared E16 record still describes the old contract. Make the program update explicit and place it before the tag proposal. [Implementation plan](../../../../docs/phases/phase-13/implementation-plan.md#L26) · [Design release step](../../../../docs/phases/phase-13/design.md#L69) · [Program coordination protocol](https://github.com/DuncanDoyle/kgateway-tooling/blob/386d436/program.md#L338)

4. **P3 · correctness · pkg/envoy/parser/skipped_unknown_test.go:50 — The Parse tests only partially prove warning compatibility in both modes.** The new table counts `listener-skipped` warnings. It does not check the `section-skipped` code and consumer-facing prefix for both malformed lists, or require zero total warnings for omitted, `null`, and empty lists. Existing tests cover the dynamic-list code in both modes and its prefix in full mode. The new JSON golden covers the mixed dynamic-list case in full mode and pins `v1alpha2`. A static-list prefix regression or a new `section-skipped` warning on `null` could still pass. [New assertions](../../../../pkg/envoy/parser/skipped_unknown_test.go#L40) · [Plan cases](../../../../docs/phases/phase-13/implementation-plan.md#L13) · [Existing section test](../../../../pkg/envoy/parser/listeners_test.go#L162) · [Existing warning test](../../../../pkg/envoy/parser/snapshot_test.go#L318) · [JSON golden](../../../../testdata/golden/fixtures/listener-list-unreadable.json#L42)

5. **P3 · correctness · pkg/envoy/parser/skipped_unknown_test.go:25 — The positive cases all retain a listener and use a single section.** They establish R1–R3 and mode parity for the core cases, and the negative cases cover ignored and unidentifiable sections. They leave two consumer-relevant combinations unverified: the selected last section loses a list with an earlier valid section available, and list loss leaves zero surviving listeners. The existing no-fallback test already covers the first input in both modes but omits the new flag assertion. The second matters because kgwctl uses the flag with zero survivors to report undecodable evidence and `skipped: null`. [Positive cases](../../../../pkg/envoy/parser/skipped_unknown_test.go#L25) · [Existing no-fallback test](../../../../pkg/envoy/parser/listeners_test.go#L162) · [Prior review’s consumer analysis](../../../../docs/phases/phase-13/reviews/design-codex.md#L11)

### Architecture

No architecture finding. The parser exposes the decode fact, kgwctl retains section eligibility and evidence policy, and the internal `listenersLost` signal still serves ECDS, where even one skipped entry matters. That boundary fits E16 and the program’s control-plane-neutral core. P-011’s snapshot-local identity rules are preserved, and P-012’s upstream version checks have no trigger in this diff. [Design boundary](../../../../docs/phases/phase-13/design.md#L39) · [Program architecture guidelines](https://github.com/DuncanDoyle/kgateway-tooling/blob/386d436/program.md#L255)

`gh` could not reach GitHub. I used the issue summary in design r2, the prior review and its triage, and the local kgwctl consumer code. I made no edits and ran no tests. The reported vet, test, and golden results are the author’s.
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 | Public docs leave the flag's scope ambiguous | correctness | reviewer | accept | README, package doc and field comment name the section at `Coverage.Listeners`, the omitted/`null`/`[]` rule, and that warnings are a lower bound when the flag is set. D-027 rule 3 says section eligibility stays the consumer's |
| 2 | D-027 omits the unkeyed-literal break | correctness | reviewer | accept | D-027 consequences say so, like D-024 |
| 3 | Program update comes after the tag | correctness | reviewer | accept | Plan steps 6–7 and design §6: program line before the tag proposal, notice after the tag |
| 4 | Warning compatibility only partly proven | correctness | reviewer | accept | Every case asserts all warning codes in order (zero for omitted/`null`/`[]`) and the `skipped ListenersConfigDump` prefix, in both modes |
| 5 | Missing combinations | correctness | reviewer | accept | Cases added: last section loses a list with an earlier valid section; list lost with no listener left |
