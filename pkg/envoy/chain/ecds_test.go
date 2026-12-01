package chain_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/DuncanDoyle/xdsview/internal/snaptest"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/chain"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/parser"
)

// TestEffective_ECDS: an ECDS filter runs its ECDS or default config; one
// with neither stays in position with Runs unknown and State unresolved.
func TestEffective_ECDS(t *testing.T) {
	// The hand-built dump, if present, and the recordings of testdata/standalone/ecds.
	paths, _ := filepath.Glob("../../../testdata/fixtures/ecds/envoy/config_dump.json")
	recorded, _ := filepath.Glob("../../../testdata/standalone/ecds/envoy/envoy-*/config_dump.json")
	if len(recorded) != 2 {
		t.Fatalf("recordings = %v, want one per Envoy version", recorded)
	}
	for _, path := range append(paths, recorded...) {
		effectiveECDS(t, path)
	}

	// Disabled in the HCM and not enabled for the route: it doesn't run,
	// whatever its config.
	off := snaptest.IDs(&model.Snapshot{Listeners: []model.Listener{{FilterChains: []model.NetworkFilterChain{{HCM: &model.HCMConfig{
		HTTPFilters: []model.HTTPFilter{{Name: "x", Disabled: true, Discovery: &model.Discovery{}}},
		RouteConfig: &model.RouteConfig{VirtualHosts: []model.VirtualHost{{Routes: []model.Route{{Name: "r"}}}}},
	}}}}}})
	e := chain.Effective(off)["L0/C0/N0/RC/V0/R0"].Filters[0]
	if e.Runs != model.TriNo || e.State != model.FilterOff || e.ConfigSource != "" {
		t.Errorf("disabled unresolved entry = %+v, want off", e)
	}
}

// effectiveECDS checks the chain of listener web's route in the dump at path.
func effectiveECDS(t *testing.T, path string) {
	t.Helper()
	// A complete capture, so a filter with no ECDS entry runs its default.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := parser.Parse(bytes.NewReader(data), parser.Options{Capture: model.CaptureComplete})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(snap.Listeners, func(l model.Listener) bool { return l.Name == "web" })
	if i < 0 {
		t.Fatalf("%s: no listener web", path)
	}
	route := snap.Listeners[i].FilterChains[0].HCM.RouteConfig.VirtualHosts[0].Routes[0].ID
	c := chain.Effective(snap)[route]
	type row struct {
		Name, Source, Wrapper string
		Runs                  model.Tri
		State                 model.FilterState
	}
	var got []row
	for _, e := range c.Filters {
		got = append(got, row{e.Name, e.ConfigSource, e.Wrapper, e.Runs, e.State})
	}
	want := []row{
		{"ecds.found", model.ConfigECDS, "", model.TriYes, model.FilterOn},
		{"ecds.wrong_type", "", "", model.TriUnknown, model.FilterUnresolved},
		{"ecds.default", model.ConfigECDSDefault, "", model.TriYes, model.FilterOn},
		{"ecds.default_no_warming", model.ConfigECDSDefault, "", model.TriYes, model.FilterOn},
		{"ecds.none", "", "", model.TriUnknown, model.FilterUnresolved},
		{"ecds.matched", model.ConfigECDS, model.WrapperExtensionWithMatcher, model.TriYes, model.FilterOn},
		{"envoy.filters.http.router", model.ConfigInline, "", model.TriYes, model.FilterOn},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: chain =\n%+v\nwant\n%+v", path, got, want)
	}
	if n := len(c.RequestOrder()); n != len(want) {
		t.Errorf("%s: request order has %d entries, want all %d (unresolved ones stay in position)", path, n, len(want))
	}
}
