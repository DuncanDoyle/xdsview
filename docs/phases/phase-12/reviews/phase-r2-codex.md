Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.2-sol, command: codex via run-reviewer.sh; resolved_model gpt-6.2-sol, status ok)
Scope: phase 12, round 2 (fix round)
Dimensions: correctness
Diff: 8100dbb..0742237 (the round 1 fixes; the commit was then amended to `2db9b6a` to drop a local checkout name from the round 1 review text, with no code change)
Timing: on time

Links to files in this worktree were made repo-relative; the text is otherwise verbatim.

Five of the seven round-1 findings are resolved as triaged. The JWT helper fix still allows false attribution (#2), and the shared transformation rule has a coverage gap (#1).

## Findings

1. **P1 · correctness — A Set Metadata filter can qualify as a disable helper without disabling anything.** `isDisableHelper` accepts a matching namespace with no value or with `disable: false`. Envoy skips entries that have neither `value` nor `typed_value`, and kgateway’s helper writes the untyped value `{"disable": true}`. With a matching per-route config key, the current matcher emits a false `FilterLink`. This affects JWT, extAuth, and extProc. The extAuth/extProc certainty fixture itself omits the value, so it currently depends on this behavior. [tables.go:56](../../../../pkg/adapter/kgateway/tables.go#L56) · [claims_test.go:397](../../../../cmd/krp/claims_test.go#L397) · [Envoy Set Metadata](https://github.com/envoyproxy/envoy/blob/aacd0340210b536e99ec44ebe59ab9d16b259552/source/extensions/filters/http/set_metadata/set_metadata_filter.cc#L73-L85) · [kgateway helper](https://github.com/kgateway-dev/kgateway/blob/v2.5.2/pkg/kgateway/extensions2/plugins/trafficpolicy/utils.go#L55-L65)

2. **P2 · correctness — The implementation plan still describes the pre-amendment matchers.** Steps 2 and 3 omit the helper identity check shared by JWT, extAuth, and extProc and the file-over-name rule shared by ACL and transformation. Design §4.1 also says `globalDisable["jwt"]` stores `"global_disable/jwt"`, while the code stores `"jwt"` and adds the prefix when matching. The amended requirements and the implementation instructions describe different behavior. [implementation-plan.md:14](../../../../docs/phases/phase-12/implementation-plan.md#L14) · [design.md:83](../../../../docs/phases/phase-12/design.md#L83)

3. **P3 · correctness — The JWT negatives leave the type check unprotected.** Both cases fail against the pre-fix name-only matcher, as reported. The wrong-type fixture also omits metadata, so it still passes if the type check is removed from the current matcher. The case labeled “other namespace” supplies no namespace. Give the wrong-type fixture the otherwise valid helper payload and give the other fixture an actual different namespace. [fields_test.go:171](../../../../pkg/adapter/kgateway/fields_test.go#L171)

4. **P3 · correctness — Transformation has no positive test for file precedence.** The ACL test covers a file with the name omitted. The transformation tests cover name-based loading, Composite delegation, and rejection of `libother.so`. Those tests would all pass if transformation regained the old `rust_module` name requirement. A transformation link case with `/lib/librust_module.so` and an omitted or conflicting name would protect amended R3. [claims_test.go:623](../../../../cmd/krp/claims_test.go#L623) · [kgateway_test.go:190](../../../../pkg/adapter/kgateway/kgateway_test.go#L190)

Round-1 #1 is fixed in code. The explicit local file takes precedence for ACL and transformation, and the existing transformation delegate allowance and wrong-file rejection are preserved. For #2, the matcher now checks type and namespace for all three fields, and the recorded extAuth/extProc helpers carry the expected payload. The remaining false positive is described above. For #3–#7, R2 states the installed-helper precondition, R7 cites the transformation source lines, D-026 records the merge dependency and golden scope, and the tests check the exact-name Composite exclusion, compression record survival, and both extension slots. The missing-helper and subject-presence assertions guard existing behavior through the emitted claims.

I used the local program guidelines at `1d4de95` after GitHub DNS resolution failed. The changes stay within the kgateway adapter and preserve E15’s one-slot rule. I verified that the fix round changes no goldens and that all 17 phase goldens outside scenario 11 match after normalizing the evidence version. The test and vet results are from the author. I ran no tests and edited no files.
## Triage
| # | Finding | Dimension | Source | Decision | Note |
|---|---|---|---|---|---|
| 1 | A helper with no value or `disable: false` qualifies | correctness | reviewer | accept | `isDisableHelper` also requires `{"disable": true}`, the value kgateway writes. The krp fixture gains it. New cases "helper without a value" and "helper writing false" fail on the round 1 code. |
| 2 | Plan and design §4.1 describe the pre-amendment matchers | correctness | reviewer | accept | Plan steps 2–3 and §4.1 name the helper identity check and the module-file rule. |
| 3 | JWT negatives leave the type check unprotected | correctness | reviewer | accept | The wrong-type and other-namespace cases now carry an otherwise valid helper payload. |
| 4 | No transformation positive for file precedence | correctness | reviewer | accept | `TestFieldLinks_TransformationModuleFile`: file with no name and with another name link; another file doesn't. |
