package parser_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/parser"
)

const listenersType = "type.googleapis.com/envoy.admin.v3.ListenersConfigDump"

// Listener dump builders.
func dynListener(name string) string {
	return `{"name": "` + name + `", "active_state": {"last_updated": "t1", "listener": {"name": "` + name + `",
 "address": {"socket_address": {"address": "0.0.0.0", "port_value": 80}}, "filter_chains": [{"filters": [{"name": "envoy.filters.network.tcp_proxy"}]}]}}}`
}

func staticListener(name string) string {
	return `{"last_updated": "t0", "listener": {"name": "` + name + `", "filter_chains": [{"filters": [{"name": "envoy.filters.network.tcp_proxy"}]}]}}`
}

func listenerSection(dynamic, static string) string {
	return `{"@type": "` + listenersType + `", "dynamic_listeners": ` + dynamic + `, "static_listeners": ` + static + `}`
}

func dumpOf(sections ...string) string {
	return `{"configs": [` + strings.Join(sections, ",") + `]}`
}

var modes = []struct {
	name string
	opts parser.Options
}{{"full", parser.Options{}}, {"listeners-only", parser.Options{ListenersOnly: true}}}

func parseDump(t *testing.T, dump string, opts parser.Options) *model.Snapshot {
	t.Helper()
	snap, err := parser.Parse(strings.NewReader(dump), opts)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func listenerIDs(snap *model.Snapshot) []string {
	var out []string
	for _, l := range snap.Listeners {
		out = append(out, string(l.ID)+" "+l.Name)
	}
	return out
}

func warningsOf(snap *model.Snapshot, code string) []model.Warning {
	var out []model.Warning
	for _, w := range snap.Warnings {
		if w.Code == code {
			out = append(out, w)
		}
	}
	return out
}

// TestListenerEntries: each listener entry decodes on its own. A skipped entry
// costs only itself, keeps the other IDs at their dump position, and gives a
// dump-wide listener-skipped warning naming its would-be ID and its name.
func TestListenerEntries(t *testing.T) {
	cases := []struct {
		name     string
		dynamic  string
		static   string
		want     []string
		warnings []string // substrings, one per listener-skipped warning
	}{
		{"bad dynamic entry",
			`[` + dynListener("a") + `, {"name": "b", "active_state": "oops"}, ` + dynListener("c") + `]`, `[]`,
			[]string{"L0 a", "L2 c"}, []string{`L1 "b"`}},
		{"null and empty dynamic entries",
			`[null, ` + dynListener("a") + `, {}]`, `[]`,
			[]string{"L1 a"}, []string{"L0", "L2"}},
		{"null and empty static entries",
			`[` + dynListener("a") + `]`, `[null, ` + staticListener("s") + `, {}, {"listener": null}]`,
			[]string{"L0 a", "L2 s"}, []string{"L1", "L3", "L4"}},
		{"static IDs follow dynamic entries",
			`[{"name": "x", "active_state": 7}, ` + dynListener("a") + `]`, `[` + staticListener("s") + `]`,
			[]string{"L1 a", "L2 s"}, []string{`L0 "x"`}},
		{"bad static entry",
			`[]`, `[{"last_updated": 5, "listener": {"name": "bad"}}, ` + staticListener("s") + `]`,
			[]string{"L1 s"}, []string{`L0 "bad"`}},
	}
	for _, m := range modes {
		for _, c := range cases {
			t.Run(m.name+"/"+c.name, func(t *testing.T) {
				snap := parseDump(t, dumpOf(listenerSection(c.dynamic, c.static)), m.opts)
				if got := listenerIDs(snap); !reflect.DeepEqual(got, c.want) {
					t.Errorf("listeners = %v, want %v", got, c.want)
				}
				ws := warningsOf(snap, model.WarnListenerSkipped)
				if len(ws) != len(c.warnings) {
					t.Fatalf("listener-skipped warnings = %+v, want %d", ws, len(c.warnings))
				}
				for i, w := range ws {
					if w.Subject != "" || !strings.Contains(w.Message, c.warnings[i]) {
						t.Errorf("warning %d = %+v, want no subject and %q in the message", i, w, c.warnings[i])
					}
				}
				for _, l := range snap.Listeners {
					if l.State.Status != model.ListenerActive || l.State.LastUpdated == "" {
						t.Errorf("%s: state = %+v, want active with last_updated", l.ID, l.State)
					}
				}
				if got := snap.Coverage.Sections[0].Status; got != model.CoveragePartial {
					t.Errorf("listener section = %s, want partial", got)
				}
				if snap.Coverage.Listeners != 0 {
					t.Errorf("Coverage.Listeners = %d, want 0", snap.Coverage.Listeners)
				}
			})
		}
	}
}

// TestListenerEntries_LDSError: a nameless entry with only error_state is
// Envoy's LDS-wide error and stays a rejected listener.
func TestListenerEntries_LDSError(t *testing.T) {
	for _, m := range modes {
		snap := parseDump(t, dumpOf(listenerSection(`[{"error_state": {"details": "bad LDS", "last_update_attempt": "t"}}]`, `[]`)), m.opts)
		if len(snap.Listeners) != 1 || snap.Listeners[0].State.Status != model.ListenerRejected ||
			snap.Listeners[0].State.Error == nil || snap.Listeners[0].State.Error.Details != "bad LDS" {
			t.Errorf("%s: listeners = %+v, want one rejected listener with the LDS error", m.name, snap.Listeners)
		}
		if ws := warningsOf(snap, model.WarnListenerSkipped); len(ws) != 0 {
			t.Errorf("%s: warnings = %+v, want none", m.name, ws)
		}
	}
}

// TestListenerSection: the last listener section is used; earlier ones are
// ignored and give no warnings. Coverage.Listeners is its position.
func TestListenerSection(t *testing.T) {
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			snap := parseDump(t, dumpOf(
				listenerSection(`[`+dynListener("old")+`, null]`, `[]`),
				`{"@type": "type.googleapis.com/envoy.admin.v3.ClustersConfigDump"}`,
				listenerSection(`[`+dynListener("new")+`]`, `[]`)), m.opts)
			if got := listenerIDs(snap); !reflect.DeepEqual(got, []string{"L0 new"}) {
				t.Errorf("listeners = %v, want [L0 new]", got)
			}
			if snap.Coverage.Listeners != 2 {
				t.Errorf("Coverage.Listeners = %d, want 2", snap.Coverage.Listeners)
			}
			if got := snap.Coverage.Sections[0].Status; got != model.CoverageIgnored {
				t.Errorf("replaced section = %s, want ignored", got)
			}
			if len(snap.Warnings) != 0 {
				t.Errorf("warnings = %+v, want none", snap.Warnings)
			}

			// A list that isn't an array is dropped; the section is still used.
			// An earlier valid section doesn't take its place.
			snap = parseDump(t, dumpOf(listenerSection(`[`+dynListener("old")+`]`, `[]`), listenerSection(`5`, `[`+staticListener("s")+`]`)), m.opts)
			if got := listenerIDs(snap); !reflect.DeepEqual(got, []string{"L0 s"}) {
				t.Errorf("listeners = %v, want [L0 s]", got)
			}
			if ws := warningsOf(snap, model.WarnSectionSkipped); len(ws) != 1 || snap.Coverage.Sections[1].Status != model.CoveragePartial ||
				snap.Coverage.Sections[0].Status != model.CoverageIgnored || snap.Coverage.Listeners != 1 {
				t.Errorf("warnings = %+v, coverage = %+v; want one section-skipped, section 1 partial and used, section 0 ignored", snap.Warnings, snap.Coverage)
			}

			snap = parseDump(t, dumpOf(`{"@type": "type.googleapis.com/envoy.admin.v3.ClustersConfigDump"}`), m.opts)
			if snap.Coverage.Listeners != -1 {
				t.Errorf("no listener section: Coverage.Listeners = %d, want -1", snap.Coverage.Listeners)
			}
		})
	}
}

// TestListenerSkip_ECDSMap: a lost listener entry or list may hold ECDS
// subscriptions, so ECDS sections no longer map to categories.
func TestListenerSkip_ECDSMap(t *testing.T) {
	sub := ecdsListener("a", "", ecdsDiscovery("x", ads)+",", "")
	cases := []struct {
		name            string
		dynamic, static string
		want            string
	}{
		{"all read", `[` + sub + `]`, `[]`, model.ConfigECDS},
		{"skipped entry", `[` + sub + `, {"name": "b", "active_state": 1}]`, `[]`, ""},
		{"dropped static list", `[` + sub + `]`, `{}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			snap := parseDump(t, dumpOf(listenerSection(c.dynamic, c.static), ecdsSection("x")), parser.Options{Capture: model.CaptureComplete})
			f := snap.Listeners[0].FilterChains[0].HCM.HTTPFilters[0]
			if f.Discovery == nil || f.Discovery.Source != c.want {
				t.Errorf("filter x discovery = %+v, want source %q", f.Discovery, c.want)
			}
		})
	}

	// With every ECDS entry read and none for the filter, its default still runs.
	withDefault := `{"name": "x", "config_discovery": {"config_source": ` + ads + `, "default_config": {"@type": "` + luaType + `"}, "type_urls": ["` + luaType + `"]}},`
	snap := parseDump(t, dumpOf(listenerSection(`[`+ecdsListener("a", "", withDefault, "")+`, {"name": "b", "active_state": 1}]`, `[]`), ecdsSection()),
		parser.Options{Capture: model.CaptureComplete})
	if f := snap.Listeners[0].FilterChains[0].HCM.HTTPFilters[0]; f.Discovery == nil || f.Discovery.Source != model.ConfigECDSDefault {
		t.Errorf("filter x discovery = %+v, want its default", f.Discovery)
	}
}

// TestListenerSkip_Verdicts: a skip doesn't prove static listeners serve, and
// leaves a decoded active HCM's missing-RDS verdict alone.
func TestListenerSkip_Verdicts(t *testing.T) {
	static := `{"listener": {"name": "boot", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"rds": {"route_config_name": "boot_route"}, "http_filters": []}}]}]}}`
	dyn := func(name, rds string) string {
		return `{"name": "` + name + `", "active_state": {"listener": {"name": "` + name + `", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"rds": {"route_config_name": "` + rds + `"}, "http_filters": []}}]}]}}}`
	}
	routes := `{"@type": "` + routesType + `", "dynamic_route_configs": [{"route_config": {"name": "known"}}]}`
	opts := parser.Options{Capture: model.CaptureComplete}

	// The only active dynamic entry is skipped: static listeners aren't proven to serve.
	snap := parseDump(t, dumpOf(listenerSection(`[{"name": "d", "active_state": 1}]`, `[`+static+`]`), routes), opts)
	if got := snap.Listeners[0].FilterChains[0].HCM.RouteConfigUse.State; got != model.RouteConfigUnknown {
		t.Errorf("static HCM = %s, want unknown", got)
	}
	if ws := warningsOf(snap, model.WarnRDSMissing); len(ws) != 0 {
		t.Errorf("rds-missing = %+v, want none", ws)
	}

	// A decoded active HCM whose RDS name has no source is still missing.
	snap = parseDump(t, dumpOf(listenerSection(`[`+dyn("a", "gone")+`, {"name": "d", "active_state": 1}]`, `[]`), routes), opts)
	if got := snap.Listeners[0].FilterChains[0].HCM.RouteConfigUse.State; got != model.RouteConfigMissing {
		t.Errorf("dynamic HCM = %s, want missing", got)
	}
	if ws := warningsOf(snap, model.WarnRDSMissing); len(ws) != 1 {
		t.Errorf("rds-missing = %+v, want one", ws)
	}

	// A surviving active dynamic entry still proves static listeners serve.
	snap = parseDump(t, dumpOf(listenerSection(`[{"name": "d", "active_state": 1}, `+dyn("a", "known")+`]`, `[`+static+`]`), routes), opts)
	if got := snap.Listeners[1].FilterChains[0].HCM.RouteConfigUse.State; got != model.RouteConfigMissing {
		t.Errorf("static HCM = %s, want missing", got)
	}
}

// TestListenersOnly: listeners-only mode reads no HCM, route config or ECDS,
// marks the snapshot, and lists route and ECDS sections as ignored.
func TestListenersOnly(t *testing.T) {
	for _, path := range []string{
		"../../../testdata/scenarios/00-simple/envoy/kgateway-v2.5.0/config_dump.json",
		fixtures + "ecds/envoy/config_dump.json",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		snap := parseDump(t, string(data), parser.Options{ListenersOnly: true, Capture: model.CaptureComplete})
		if !snap.ListenersOnly || len(snap.RouteConfigs) != 0 || len(snap.Listeners) == 0 {
			t.Errorf("%s: ListenersOnly %v, %d route configs, %d listeners", path, snap.ListenersOnly, len(snap.RouteConfigs), len(snap.Listeners))
		}
		for _, l := range snap.Listeners {
			for _, fc := range l.FilterChains {
				if fc.HCM != nil {
					t.Errorf("%s: %s has an HCM", path, fc.ID)
				}
			}
		}
		for i, s := range snap.Coverage.Sections {
			if (strings.HasSuffix(s.Type, "RoutesConfigDump") || strings.HasSuffix(s.Type, "EcdsConfigDump")) && s.Status != model.CoverageIgnored {
				t.Errorf("%s: section %d %s = %s, want ignored", path, i, s.Type, s.Status)
			}
		}
		if len(snap.Warnings) != 0 {
			t.Errorf("%s: warnings = %+v, want none", path, snap.Warnings)
		}
	}

	// An HCM that doesn't decode makes the section partial in full mode only.
	bad := `{"name": "a", "active_state": {"listener": {"name": "a", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"http_filters": 5}}]}]}}}`
	dump := dumpOf(listenerSection(`[`+bad+`]`, `[]`))
	full, only := parseDump(t, dump, parser.Options{}), parseDump(t, dump, parser.Options{ListenersOnly: true})
	if full.Coverage.Sections[0].Status != model.CoveragePartial || only.Coverage.Sections[0].Status != model.CoverageParsed {
		t.Errorf("section: full %s, listeners-only %s; want partial, parsed", full.Coverage.Sections[0].Status, only.Coverage.Sections[0].Status)
	}
	if !reflect.DeepEqual(full.Listeners, only.Listeners) {
		t.Errorf("listeners differ:\nfull %+v\nonly %+v", full.Listeners, only.Listeners)
	}
}

// TestListenersOnly_ModesAgree: on every corpus dump, both modes give the same
// listeners apart from the HCM, the same listener section and the same
// listener-skipped warnings.
func TestListenersOnly_ModesAgree(t *testing.T) {
	for _, path := range corpusDumps(t) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		full := parseDump(t, string(data), parser.Options{})
		only := parseDump(t, string(data), parser.Options{ListenersOnly: true})
		for li := range full.Listeners {
			for ci := range full.Listeners[li].FilterChains {
				full.Listeners[li].FilterChains[ci].HCM = nil
			}
		}
		if !reflect.DeepEqual(full.Listeners, only.Listeners) {
			t.Errorf("%s: listeners differ between modes", path)
		}
		if full.Coverage.Listeners != only.Coverage.Listeners {
			t.Errorf("%s: Coverage.Listeners %d vs %d", path, full.Coverage.Listeners, only.Coverage.Listeners)
		}
		if a, b := warningsOf(full, model.WarnListenerSkipped), warningsOf(only, model.WarnListenerSkipped); !reflect.DeepEqual(a, b) {
			t.Errorf("%s: listener-skipped warnings %+v vs %+v", path, a, b)
		}
	}
}

// BenchmarkParse compares both modes on the largest corpus dump.
func BenchmarkParse(b *testing.B) {
	var largest []byte
	for _, path := range corpusDumps(b) {
		if data, err := os.ReadFile(path); err == nil && len(data) > len(largest) {
			largest = data
		}
	}
	for _, m := range modes {
		b.Run(fmt.Sprintf("%s/%dKB", m.name, len(largest)/1024), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := parser.Parse(strings.NewReader(string(largest)), m.opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
