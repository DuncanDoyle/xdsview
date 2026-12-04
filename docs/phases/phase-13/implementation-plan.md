# Phase 13 — Uncounted Listeners: implementation plan

Design: `design.md` (r1). One change, no sub-phases. `go test ./...` and `go vet ./...` stay green on Go 1.26.0 (CI) and 1.27.

Rules:
- Tests first. A test for changed behaviour fails before the change, for the expected reason. Tests that keep today's behaviour are marked *(keeps)*.
- Test at the public `parser.Parse` boundary with hand-built dumps, and through krp goldens for output.
- Goldens change only through a reviewed `-update` run.
- Exported doc comments follow Go doc conventions; code comments are 1–2 lines.

## Steps

1. **Tests first.** Every case runs with and without `ListenersOnly`.
   1. **Section undecodable.** The listener section is a JSON array instead of an object: `ListenersUncounted` true; `section-skipped` warning *(keeps)*.
   2. **List not an array.** `dynamic_listeners: 42` beside one good static listener: true; the static listener kept *(keeps)*. Same for `static_listeners: "x"`.
   3. **Entry skipped.** One broken dynamic entry among three: false; one `listener-skipped` warning *(keeps)*.
   4. **Clean dump.** Every corpus dump and fixture: false, except dumps that hit cases 1, 2 or 5.
   5. **Unreadable `@type`, no listener section.** A section `{"@type": 7}` and no listener section: true. The same section beside a readable listener section: false.
   6. **Earlier ignored section.** Two listener sections, the first with `dynamic_listeners: 42`: false (the first is not used).
   7. **Prune.** A pruned snapshot of case 2 keeps true.
   8. **krp JSON.** A fixture for case 2 has `"listenersUncounted": true` in `snapshot.coverage`; other goldens unchanged.
2. **Implement.** `model.Coverage.ListenersUncounted`; set in `listenerEntries`, `listenerList` and, after the section loop, for R4.
3. **Docs.** README JSON table; `parser` package doc next to `Coverage.Listeners`; D-027 in `decisions.md`.
4. **Codex phase review**, triage, fix rounds.
5. **Close.** `phase-13-complete.md`, roadmap, phase status. Release `v0.10.0` through the release gate (owner approves), then notify kgwctl and the program.

## Files

| File | Change |
|---|---|
| `pkg/envoy/model/envoy.go` | new field |
| `pkg/envoy/parser/parser.go` | set it in three places; package doc |
| `pkg/envoy/parser/*_test.go` | cases 1.1–1.7 |
| `testdata/fixtures/…` and `testdata/golden/fixtures/…` | case 1.8 fixture and golden |
| `cmd/krp/main_test.go` | only if the fixture list is explicit |
| `README.md`, `docs/decisions.md` | docs |
