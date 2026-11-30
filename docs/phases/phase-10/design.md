# Phase 10 — Listeners-Only Parse: design

**Status:** approved by the owner (r2, 2026-11-30). §3.3 provenance row updated as built.
**Issue:** [#33](https://github.com/DuncanDoyle/xdsview/issues/33) (from kgwctl, edge E16)
**Base:** `1b88377`

## 1. Goal

kgwctl Phase 4c.3 (`bundle analyze`) reads each proxy replica's config dump from a support bundle and shows listener state only. Two things in the parser get in its way:

1. `Parse` always parses HCMs, ECDS and route configs, and copies a route config per HCM that uses it. Bundle dumps run up to 64 MiB, and kgwctl uses none of it.
2. `dynamic_listeners` and `static_listeners` are each decoded as one array ([`parser.go#L102-L113`](https://github.com/DuncanDoyle/xdsview/blob/1b88377e4bee5e86e2e7f6c022dbeac7057ac2af/pkg/envoy/parser/parser.go#L102-L113)). One entry that doesn't decode drops every listener in that list. A `null` dynamic entry becomes a rejected listener with no name; a `null` static entry becomes an active one.

## 2. Requirements

| # | Requirement |
|---|---|
| R1 | One listener entry that doesn't decode costs only that entry, in both modes. The other listeners keep their IDs, which stay their dump position. |
| R2 | A `null` or empty (`{}`) listener entry, dynamic or static, is skipped like an entry that doesn't decode. |
| R3 | Every skipped entry gets a warning that names its would-be ID and, if readable, its name. The listener section becomes `partial`. |
| R4 | `Options.ListenersOnly` reads listeners only: no HCM, ECDS or route config parsing, no join, including the ECDS subscription pass. |
| R5 | A listeners-only snapshot says so, lists route and ECDS sections as ignored in `Coverage`, and its text output does not claim an unread HCM is absent. |
| R6 | `Coverage.Listeners` is the dump position of the section the listeners came from, or -1 for none. |
| R7 | Listener fields except `FilterChains[].HCM`, `Coverage.Listeners` and listener-entry warnings are identical in both modes. |
| R8 | Full mode never reads more certainty into a dump with skipped listener entries than into the same dump without them: ECDS mapping, serving and missing-RDS verdicts, and provenance gaps fail closed. |
| R9 | Additive only: existing callers that use keyed struct literals compile, and the full-mode output is unchanged for dumps whose listener section reads in full (D-024 lists what changes otherwise). |

## 3. Design

### 3.1 Which section is used (R6)

The last `ListenersConfigDump` section in the dump is used. An earlier one is replaced: its status becomes `ignored`, since only its `@type` is read, and it gives no warnings. Its envelope can't fail to decode once `@type` was read (its fields stay raw), so "the last one that decodes" is the same as "the last one".

`Coverage.Listeners` is that section's position, -1 when there is none. Every `listener-skipped` warning belongs to it, so warnings carry no section index (agreed on #33, 2026-11-30).

Change for dumps with more than one listener section: a replaced section was `parsed` (or `partial` with a `section-skipped` warning when its lists failed) and is now `ignored` with no warning. The corpus has one listener section per dump.

### 3.2 Per-entry listener decode (R1–R3, both modes)

- `dynamic_listeners` and `static_listeners` each decode into `[]json.RawMessage`. If a field is not an array, its listeners are dropped with a `section-skipped` warning, as today.
- Each entry decodes on its own. An entry that fails, or that has no name, no state and no `error_state`, is skipped. An entry with no name and only `error_state` (Envoy's LDS-wide error) stays a listener, as today.
- IDs count entries, not decoded listeners: with dynamic entries 0 and 2 decoded, the listeners are `L0` and `L2`. Static IDs start after the number of dynamic *entries*.
- New warning code `listener-skipped`, which makes the listener section `partial`. The warning has no subject. The message carries the would-be ID and, if readable, the name (`name` for a dynamic entry, `listener.name` for a static one): `skipped dynamic listener L1 "listener~443": <error>`. A subject would be an ID that is in no snapshot: `model.Prune` drops such warnings and `render` prints warnings only under their subject's row.

A partly readable entry is skipped as a whole. Keeping its name and state without its body would show an empty listener to every consumer.

### 3.3 Full mode after a skip (R8)

The parser records `listenersLost`: an entry was skipped or a list was dropped.

| Verdict | Rule |
|---|---|
| ECDS section-to-category map | unknown when `listenersLost`: the subscription inventory is incomplete. ECDS entry completeness (`ecdsComplete`) is separate and unchanged. |
| Workers started (static listeners serve) | proven only by a decoded active dynamic entry, as today. If the only active entry was skipped, static HCM verdicts stay `unknown`. |
| Missing RDS (`rdsComplete`) | unchanged: depends on capture and route coverage only. A decoded active HCM whose RDS name has no source is still `missing`. |
| Provenance | when the listener section in use (the last one in `Coverage.Sections`) is `partial` (a skipped listener entry, list, HCM or inline route config), every route config source block gets a gap, bootstrap ones included, with the new reason `listenersSkipped`: its users may be incomplete. As built: the section status is the signal, so a skipped HCM, which may also have used the source, is covered too. |

Today, a dropped list can still leave the ECDS map known when the category count happens to match. The new rule closes that too.

### 3.4 Listeners-only mode (R4, R5, R7)

`Options.ListenersOnly` changes `Parse` as follows:

| Part | Full mode | Listeners-only |
|---|---|---|
| `RoutesConfigDump`, `EcdsConfigDump` sections | decoded | only `@type` read; status `ignored` |
| ECDS subscription pass, workers-started check | run | not run |
| Listener ID, name, static, state, error, address, metadata | read | read, identical |
| Filter chains, TLS SNI, default chain, network filters with discovery | read | read, identical |
| HCM (`FilterChains[].HCM`) | parsed and joined | `nil`, no warning |
| `Snapshot.RouteConfigs` | filled | empty |
| `Snapshot.ListenersOnly` | `false` | `true` |

The HCM network filter stays in `NetworkFilters`, so a consumer still sees that a chain serves HTTP.

The listener section's status reflects the work each mode did. Full mode marks it `partial` for an HCM or inline route config that fails; listeners-only mode never reads those, so it can stay `parsed`.

### 3.5 API

```go
// parser
type Options struct {
	Capture model.Capture
	// ListenersOnly reads listeners and their filter chains only: no HCM,
	// route config or ECDS parsing. See [model.Snapshot.ListenersOnly].
	ListenersOnly bool
}

// model
type Snapshot struct {
	...
	// ListenersOnly says HCMs, route configs and ECDS were not read: a nil
	// HCM means "not read", not "no HCM".
	ListenersOnly bool `json:"listenersOnly,omitempty"`
}

type Coverage struct {
	Sections  []SectionCoverage `json:"sections,omitempty"`
	Listeners int               `json:"listeners"` // position in Sections of the listener section used; -1 for none
}

const WarnListenerSkipped = "listener-skipped" // a listener entry could not be read

// provenance
const ReasonListenersSkipped GapReason = "listenersSkipped" // a listener entry was skipped: a source's users may be incomplete
```

`Listeners` has no `omitempty`: 0 is a valid position. Every krp JSON golden gains the field.

### 3.6 Downstream packages

| Package | Listeners-only snapshot | Skipped entries (full mode) |
|---|---|---|
| `chain.Effective` | no routes, no chains | unchanged |
| `provenance` | no route blocks. A static listener's chain still reads as bootstrap, with no gap, as today. `Index` describes the evidence it indexed; whether HCMs were read is `Snapshot.ListenersOnly` | source blocks gain the `listenersSkipped` gap (§3.3) |
| `render.Text` | a chain whose HCM was not read prints `HTTP connection manager not read` instead of `no HTTP connection manager` | unchanged; the warning is dump-wide and the caller's |
| `model.Prune` | a route projection: on a listeners-only snapshot it keeps only listeners that are not plainly active. Consumers that want the listener list use the snapshot itself | unchanged |

The `ListenersOnly` doc comment says that route-level results from such a snapshot are empty because nothing was read.

## 4. Out of scope

- A krp flag for listeners-only mode. The library is the contract; krp can add one when needed.
- Streaming or lower-memory JSON decode. `Parse` still reads the whole dump; listeners-only mode removes the HCM, route and ECDS work and the per-HCM route config copies.
- Any change to how route config or ECDS entries are decoded.

## 5. Risks

| Risk | Mitigation |
|---|---|
| A consumer treats a nil HCM in a listeners-only snapshot as "no HTTP" | `Snapshot.ListenersOnly`, its doc comment, the HCM network filter that stays listed, and the render text |
| Full-mode output changes for some dumps | Only when the listener section does not read in full: a bad or null listener entry, a dropped list, more than one listener section, or a skipped HCM or inline route config (D-024 lists the effects: warning order, ECDS map, provenance gaps). The corpus has none, so goldens change only by the new `coverage.listeners` field |
| The two modes drift apart | R7 test over every corpus dump and fixture |

## 6. Release

Minor `v0.8.0` (additive API). Notices: kgwctl (`cross-repo` issue, E16), and the program session for the E16 row.
