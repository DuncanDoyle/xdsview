package parser_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/parser"
)

// TestSkippedListenersUnknown: the flag is set when a listener list of the used
// section can't be read, and only then. Single skipped entries are counted by
// their warnings, so they leave it false.
func TestSkippedListenersUnknown(t *testing.T) {
	badStatic := `{"last_updated": "t0", "listener": "oops"}`
	cases := []struct {
		name      string
		dump      string
		want      bool
		listeners []string
		skipped   int // listener-skipped warnings
	}{
		{"dynamic list not an array",
			dumpOf(listenerSection(`42`, `[`+staticListener("s")+`]`)), true, []string{"L0 s"}, 0},
		{"static list not an array",
			dumpOf(listenerSection(`[`+dynListener("a")+`]`, `"x"`)), true, []string{"L0 a"}, 0},
		{"bad list and a skipped entry",
			dumpOf(listenerSection(`42`, `[`+staticListener("s")+`, `+badStatic+`]`)), true, []string{"L0 s"}, 1},
		{"skipped and null entries",
			dumpOf(listenerSection(`[`+dynListener("a")+`, {"name": "b", "active_state": "oops"}, null]`, `[]`)), false, []string{"L0 a"}, 2},
		{"lists omitted", dumpOf(`{"@type": "` + listenersType + `"}`), false, nil, 0},
		{"lists null", dumpOf(listenerSection(`null`, `null`)), false, nil, 0},
		{"lists empty", dumpOf(listenerSection(`[]`, `[]`)), false, nil, 0},
		{"earlier listener section ignored",
			dumpOf(listenerSection(`42`, `[]`), listenerSection(`[`+dynListener("a")+`]`, `[]`)), false, []string{"L0 a"}, 0},
		{"unreadable @type, no listener section", dumpOf(`{"@type": 7}`), false, nil, 0},
	}
	for _, c := range cases {
		for _, m := range modes {
			t.Run(c.name+"/"+m.name, func(t *testing.T) {
				snap := parseDump(t, c.dump, m.opts)
				if snap.Coverage.SkippedListenersUnknown != c.want {
					t.Errorf("SkippedListenersUnknown = %v, want %v", snap.Coverage.SkippedListenersUnknown, c.want)
				}
				if got := listenerIDs(snap); !reflect.DeepEqual(got, c.listeners) {
					t.Errorf("listeners %v, want %v", got, c.listeners)
				}
				if got := len(warningsOf(snap, model.WarnListenerSkipped)); got != c.skipped {
					t.Errorf("%d listener-skipped warnings, want %d", got, c.skipped)
				}
			})
		}
	}
}

// TestSkippedListenersUnknown_HCMSkipped: an HCM that doesn't decode makes the
// section partial but skips no listener, so the flag stays false.
func TestSkippedListenersUnknown_HCMSkipped(t *testing.T) {
	bad := `{"name": "a", "active_state": {"listener": {"name": "a", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"http_filters": 5}}]}]}}}`
	snap := parseDump(t, dumpOf(listenerSection(`[`+bad+`]`, `[]`)), parser.Options{})
	if snap.Coverage.Sections[0].Status != model.CoveragePartial || len(snap.Listeners) != 1 {
		t.Fatalf("setup: section %s, %d listeners; want partial, 1", snap.Coverage.Sections[0].Status, len(snap.Listeners))
	}
	if snap.Coverage.SkippedListenersUnknown {
		t.Error("SkippedListenersUnknown = true, want false")
	}
}

// TestSkippedListenersUnknown_Corpus: no recorded dump or fixture sets the flag
// except the fixture built for it.
func TestSkippedListenersUnknown_Corpus(t *testing.T) {
	for _, path := range corpusDumps(t) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Contains(path, "listener-list-unreadable")
		for _, m := range modes {
			if got := parseDump(t, string(data), m.opts).Coverage.SkippedListenersUnknown; got != want {
				t.Errorf("%s (%s): SkippedListenersUnknown = %v, want %v", path, m.name, got, want)
			}
		}
	}
}

// TestSkippedListenersUnknown_Prune: a pruned snapshot keeps the flag.
func TestSkippedListenersUnknown_Prune(t *testing.T) {
	snap := parseDump(t, dumpOf(listenerSection(`42`, `[`+staticListener("s")+`]`)), parser.Options{})
	if !model.Prune(snap, func(model.ID) bool { return false }).Coverage.SkippedListenersUnknown {
		t.Error("pruned snapshot lost SkippedListenersUnknown")
	}
}
