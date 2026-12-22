# Phase 13 — Skipped Listeners Unknown: implementation plan

Design: `design.md` (r2). One change, no sub-phases. `go test ./...` and `go vet ./...` stay green on Go 1.26.0 (CI) and 1.27.

Rules:
- Tests first. A test for changed behaviour fails before the change, for the expected reason. Tests that keep today's behaviour are marked *(keeps)*.
- Test at the public `parser.Parse` boundary with hand-built dumps, and through krp goldens for output.
- Goldens change only through a reviewed `-update` run.
- Exported doc comments follow Go doc conventions; code comments are 1–2 lines.

## Steps

1. **Tests first.** Every case runs with and without `ListenersOnly`, through `parser.Parse`.
   1. **List not an array.** `dynamic_listeners: 42` beside one good static listener: `SkippedListenersUnknown` true; the static listener kept and `section-skipped` warning *(keeps)*. Same for `static_listeners: "x"` beside a good dynamic listener.
   2. **Mixed.** `dynamic_listeners: 42`, and `static_listeners` with one good and one broken entry: true; the good static listener kept; one `listener-skipped` warning *(keeps)*.
   3. **Entry skipped.** One broken dynamic entry and one `null` entry among good ones: false; two `listener-skipped` warnings *(keeps)*.
   4. **Empty lists.** Lists omitted, `null` and `[]`: false, no warning *(keeps)*.
   5. **HCM skipped** (full mode). A listener with a malformed `http_filters`: section `partial`, listener kept, false.
   6. **Sections outside R4.** Two listener sections, the first with `dynamic_listeners: 42`: false. A section `{"@type": 7}` and no listener section: false.
   7. **Clean dumps.** Every corpus dump and fixture: false.
   8. **Prune.** A pruned snapshot of case 1 keeps true.
   9. **krp JSON.** A fixture for case 2 has `"skippedListenersUnknown": true` in `snapshot.coverage`; other goldens unchanged.
2. **Implement.** `model.Coverage.SkippedListenersUnknown`; set in `listenerList` and `listenerEntries`.
3. **Docs.** README JSON table; `parser` package doc next to `Coverage.Listeners`; D-027 in `decisions.md`.
4. **Codex phase review**, triage, fix rounds.
5. **Close.** `phase-13-complete.md`, roadmap, phase status.
6. **Program.** Through the program session, before the tag is proposed: the E16 edge status and the xdsview row of the contract table name `Coverage.SkippedListenersUnknown` and the coming `v0.10.0`.
7. **Release.** `v0.10.0` through the release gate (owner approves). After the tag and its checks, a `cross-repo` notice to kgwctl naming E16.

## Files

| File | Change |
|---|---|
| `pkg/envoy/model/envoy.go` | new field |
| `pkg/envoy/parser/parser.go` | set it in two places; package doc |
| `pkg/envoy/parser/*_test.go` | cases 1.1–1.8 |
| `testdata/fixtures/…` and `testdata/golden/fixtures/…` | case 1.9 fixture and golden |
| `cmd/krp/main_test.go` | only if the fixture list is explicit |
| `README.md`, `docs/decisions.md` | docs |
