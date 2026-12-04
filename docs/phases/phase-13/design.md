# Phase 13 — Uncounted Listeners: design

Issue: [#35](https://github.com/DuncanDoyle/xdsview/issues/35) (from kgwctl, program edge E16). Base: `bcb32b7`.

Status: r1, for review.

## 1. Goal

A consumer can tell from the snapshot, without reading warning text, that listeners may be missing that no warning counts. kgwctl `bundle analyze` then reports its skipped-listener count as unknown (`null`) instead of exact, and marks the listener evidence incomplete.

## 2. Requirements

- **R1.** The snapshot carries one boolean: listeners may be missing that no `listener-skipped` warning counts.
- **R2.** It is true when the used listener section can't be decoded, or its `dynamic_listeners` or `static_listeners` field can't be read as a list.
- **R3.** It stays false when only single entries are skipped: each has its own `listener-skipped` warning, so the count is exact.
- **R4.** It is true when the dump has no readable listener section and some section's `@type` can't be read: that section may have been the listener section.
- **R5.** It works the same with and without `Options.ListenersOnly`.
- **R6.** Additive: no existing field, warning code or message changes; `schemaVersion` stays `v1alpha2`. kgwctl's prefix match keeps working until it moves to the field.

## 3. Design

### 3.1 Field

```go
type Coverage struct {
	Sections  []SectionCoverage `json:"sections,omitempty"`
	Listeners int               `json:"listeners"`
	// ListenersUncounted is true when listeners may be missing that no
	// listener-skipped warning counts: the used listener section, or one of
	// its lists, could not be read, or no listener section was found and a
	// section's @type could not be read.
	ListenersUncounted bool `json:"listenersUncounted,omitempty"`
}
```

The name says what a consumer does with it: the listener count is not known. "Lost" (the issue's word) suggests listeners existed and vanished; the parser doesn't know that.

`omitempty` keeps every existing golden unchanged except dumps where it is true. `model.Prune` copies `Coverage` whole, so a pruned snapshot keeps it.

### 3.2 Where it is set (parser)

| Case | Today | After |
|---|---|---|
| Used listener section fails to decode (`listenerEntries`) | `section-skipped` warning, `listenersLost` | also `ListenersUncounted` |
| A list field is not an array (`listenerList`) | `section-skipped` warning, `listenersLost` | also `ListenersUncounted` |
| One entry skipped (`skipListener`) | `listener-skipped` warning, `listenersLost` | unchanged, flag stays false |
| No listener section; a section's `@type` unreadable | `section-skipped` warning | also `ListenersUncounted` |
| An earlier listener section, `ignored` (D-024) | not decoded | unchanged: only the used section counts |

The internal `listenersLost` stays as it is: it also covers single skipped entries, which is what the ECDS map needs (D-024 rule 4).

R4 sets the flag only when `Coverage.Listeners` is -1. When a readable listener section exists, an unreadable section is not counted: Envoy writes one `ListenersConfigDump`, and a dump with two is already outside what Envoy produces (D-024 keeps the last).

### 3.3 Consumers

- krp `-o json`: `snapshot.coverage.listenersUncounted` appears when true. README's JSON table names it.
- Text and TUI output: unchanged; the existing warning already prints.
- kgwctl: reads `snap.Coverage.ListenersUncounted`. Its prefix match is no longer needed, but keeps working (R6).

## 4. Out of scope

- A count of the lost entries: unknowable.
- Renaming `listenersLost` or changing ECDS or provenance behaviour.
- Flags for other sections (routes, ECDS): no consumer asks; their partial status and gaps already exist.

## 5. Risks

- R4 is fail-safe: a dump with an unreadable section and no listener section may truly have had no listeners. The flag then says "unknown", which is the honest answer.
- A consumer that treats any `section-skipped` warning as a lost list over-reports today; the field fixes that, it doesn't change it.

## 6. Release

Additive minor `v0.10.0` with the unreleased warning-text fix (#36), CI (#37) and a README refresh, through the release gate. Then a `cross-repo` notice to kgwctl naming E16, and the program file line.
