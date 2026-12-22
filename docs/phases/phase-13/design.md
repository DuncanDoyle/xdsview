# Phase 13 — Skipped Listeners Unknown: design

Issue: [#35](https://github.com/DuncanDoyle/xdsview/issues/35) (from kgwctl, program edge E16). Base: `bcb32b7`.

Status: r2, after the Codex design review (`reviews/design-codex.md`). Owner approved 2026-12-20.

## 1. Goal

A consumer can tell from the snapshot, without reading warning text, that the number of skipped listeners is unknown. kgwctl `bundle analyze` then reports its skipped count as `null` instead of exact, and marks the listener evidence incomplete.

## 2. Requirements

- **R1.** The snapshot carries one boolean: in the listener section the parser used, listeners may be missing that no `listener-skipped` warning counts.
- **R2.** It is true when that section's `dynamic_listeners` or `static_listeners` is present but can't be read as a list. An omitted list, `null` and `[]` stay empty lists, as today, and leave it false.
- **R3.** It stays false when only single entries are skipped, `null` entries included: each has its own `listener-skipped` warning, so the count is exact.
- **R4.** It covers only the section `Coverage.Listeners` names. Which section counts as the listener section (an unreadable `@type`, an earlier section that D-024 ignores) stays the consumer's call from `Coverage.Sections`, as kgwctl does today.
- **R5.** It works the same with and without `Options.ListenersOnly`.
- **R6.** Additive: no existing field, warning code or message changes; `schemaVersion` stays `v1alpha2`. kgwctl's prefix match keeps working until it moves to the field.

## 3. Design

### 3.1 Field

```go
type Coverage struct {
	Sections  []SectionCoverage `json:"sections,omitempty"`
	Listeners int               `json:"listeners"`
	// SkippedListenersUnknown is true when a listener list in the section
	// at Listeners could not be read, so the number of skipped listeners is
	// unknown: listener-skipped warnings count only single entries.
	SkippedListenersUnknown bool `json:"skippedListenersUnknown,omitempty"`
}
```

The name says what is unknown: the skipped count, not whether a listener section exists. "Lost" (the issue's word) suggests listeners existed and vanished; the parser doesn't know that.

`omitempty` keeps every existing golden unchanged except dumps where it is true. `model.Prune` copies `Coverage` whole, so a pruned snapshot keeps it.

### 3.2 Where it is set (parser)

| Case | Today | After |
|---|---|---|
| A list field is present but not an array (`listenerList`) | `section-skipped` warning, `listenersLost` | also the flag |
| The used section fails to decode (`listenerEntries`) | `section-skipped` warning, `listenersLost` | also the flag. Not reachable today: the section passed the `@type` probe and its fields are raw JSON. Kept as a guard |
| One entry skipped, `null` entries too (`skipListener`) | `listener-skipped` warning, `listenersLost` | unchanged, flag false |
| A list omitted, `null` or `[]` | empty list | unchanged, flag false |
| An HCM skipped (full mode) | `hcm-skipped`, section `partial`, listener kept | unchanged, flag false |
| An earlier listener section, or a section with an unreadable `@type` | `ignored` / `section-skipped` | unchanged, flag false (R4) |

The internal `listenersLost` stays as it is: it also covers single skipped entries, which is what the ECDS map needs (D-024 rule 4).

### 3.3 Consumers

- krp `-o json`: `snapshot.coverage.skippedListenersUnknown` appears when true. README's JSON table names it.
- Text and TUI output: unchanged; the existing warning already prints.
- kgwctl: reads `snap.Coverage.SkippedListenersUnknown` instead of matching `skipped ListenersConfigDump`, and keeps its own section-choice check.

## 4. Out of scope

- A count of the missing entries: unknowable.
- Deciding which section is the listener section beyond D-024.
- Renaming `listenersLost` or changing ECDS or provenance behaviour.
- Flags for other sections (routes, ECDS): no consumer asks; their partial status and gaps already exist.

## 5. Risks

- A dump with both a broken list and skipped entries in the other list: the warnings count some skips, the flag says the total is unknown. The design doc and the field comment say the flag wins.

## 6. Release

1. At phase close, through the program session: the E16 edge status and the xdsview row of the contract table name the field.
2. Then the additive minor `v0.10.0`, with the unreleased warning-text fix (#36), CI (#37) and a README refresh, through the release gate.
3. After the tag and its checks, a `cross-repo` notice to kgwctl naming E16.
