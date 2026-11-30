# Phase 10 — Listeners-Only Parse: implementation plan

Design: `design.md` (r2). One change, no sub-phases. `go test ./...` and `go vet ./...` stay green.

Rules:
- Tests first. A test for changed behaviour fails before the change, for the expected reason. Tests that keep today's behaviour are marked *(keeps)*.
- Test at the public `parser.Parse` boundary with hand-built dumps, through `provenance` and `render` public APIs, and through krp goldens for output.
- Goldens change only through a reviewed `-update` run. The only expected golden change is the new `coverage.listeners` field in krp JSON.
- Exported doc comments follow Go doc conventions; code comments are 1–2 lines.

## Steps

1. **Tests first.** Cases 1.1–1.5 run in both modes.
   1. **Bad dynamic entry.** Three dynamic entries, the middle one with `active_state` as a string: listeners `L0` and `L2` with their names and states; one `listener-skipped` warning, no subject, whose message names `L1` and the entry's name; listener section `partial`.
   2. **Null and empty entries.** Dynamic `[null, {...}, {}]`: one listener `L1`, two warnings. Static `[null, {...}, {}]`: likewise, IDs after the dynamic entries.
   3. **LDS-wide error** *(keeps)*. An entry with only `error_state`: a rejected listener with that error, no warning.
   4. **Static IDs.** Two dynamic entries, the first broken, and one static listener: dynamic `L1`, static `L2`.
   5. **Bad static entry.** One broken static entry with a readable `listener.name` among two: the other stays with its ID; the warning names the static entry.
   6. **Section choice.** Two listener sections, the first with a broken entry: listeners from the second, `Coverage.Listeners` is its position, the first is `ignored`, no warning from it. A last section whose `dynamic_listeners` is not an array: that section is used, a `section-skipped` warning, its static listeners kept. No listener section: -1.
   7. **ECDS map.** A dump whose ECDS mapping resolves today, plus one broken listener entry: the HTTP filters that ECDS supplies resolve as unknown. Same with a non-array `static_listeners` and a surviving dynamic subscriber.
   8. **Verdicts after a skip.** Complete capture. (a) The only active dynamic entry is skipped: a static HCM's RDS use stays `unknown`, no `rds-missing`. (b) A surviving active dynamic HCM whose RDS name has no source: `missing`, with `rds-missing` *(keeps)*.
   9. **Provenance gap.** A dynamic route config used by a skipped listener: `Index.Dependencies` on the source block has a `listenersSkipped` gap. Without a skip, no such gap *(keeps)*.
   10. **Listeners-only.** A scenario dump with routes and ECDS: `ListenersOnly` set; every HCM nil; no `RouteConfigs`; route and ECDS sections `ignored`; no HCM, route or ECDS warnings. A dump whose HCM has a malformed `http_filters`: full mode marks the listener section `partial`, listeners-only leaves it `parsed`, listener fields equal.
   11. **Render.** A listeners-only snapshot with an inline-route HCM and no route section: `render.Text` prints `HTTP connection manager not read`, never `no HTTP connection manager`.
   12. **Modes agree (R7).** For every corpus dump and fixture: listeners deep-equal once each full-mode `HCM` is nil; equal `Coverage.Listeners`; equal `listener-skipped` warnings.
2. **Implement**:
   1. `model`: `Snapshot.ListenersOnly`, `Coverage.Listeners`, `WarnListenerSkipped`.
   2. `parser`: section choice (last listener section; earlier ones `ignored`), per-entry decode, `listenersLost` for the ECDS map, and the mode switch. The switch gates the route and ECDS sections, the ECDS subscription pass, HCM parsing and the join.
   3. `provenance`: `ReasonListenersSkipped` on route config source blocks.
   4. `render`: the not-read text.
3. **Goldens:** `go test ./cmd/krp -update`; check that the diff is only `"listeners": <n>` in `coverage`.
4. **Benchmark:** `BenchmarkParse` over the largest corpus dump in both modes. Report time and allocations in the complete record; no threshold.
5. **Docs:** parser package doc (per-entry decode, listeners-only), `docs/decisions.md` D-024, roadmap Phase 10.

**Done:** all tests pass; the golden diff is only the new field; Codex phase review triaged with no open P1 or P2.

## Files

| File | Change |
|---|---|
| `pkg/envoy/model/envoy.go`, `id.go` | `Snapshot.ListenersOnly`, `Coverage.Listeners`, `WarnListenerSkipped` |
| `pkg/envoy/parser/parser.go` | section choice, per-entry decode, mode switch |
| `pkg/envoy/parser/listeners_test.go` | new: cases 1.1–1.8, 1.10, 1.12, benchmark |
| `pkg/envoy/provenance/index.go` + test | `ReasonListenersSkipped` (1.9) |
| `pkg/envoy/render/render.go` + test | not-read text (1.11) |
| `testdata/golden/**/*.json` | `coverage.listeners` |
| docs | design, plan, decisions, roadmap, status |
