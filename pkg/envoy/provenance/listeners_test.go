package provenance_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/parser"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/provenance"
)

// TestListenersSkipped_Gap: when the listener section is partial, a route
// config source's users may be incomplete, so its block is a gap in both
// Inputs and Dependencies, bootstrap sources included.
func TestListenersSkipped_Gap(t *testing.T) {
	user := func(name, hcm string) string {
		return `{"name": "` + name + `", "active_state": {"listener": {"name": "` + name + `", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": ` + hcm + `}]}]}}}`
	}
	rds := `{"rds": {"route_config_name": "r"}, "http_filters": []}`
	boot := `{"listener": {"name": "boot", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"route_config": {"name": "s"}, "http_filters": []}}]}]}}`
	const skipped = `{"name": "b", "active_state": 1}`
	cases := []struct {
		name     string
		dynamic  string
		static   string
		sections string   // extra sections
		blocks   []string // source blocks that must have the gap
		clean    []string // source blocks that must not
	}{
		{"all read", user("a", rds), ``, ``, nil, []string{"RD0"}},
		{"skipped user", skipped + `, ` + user("a", rds), ``, ``, []string{"RD0"}, nil},
		{"no decoded user", skipped, ``, ``, []string{"RD0"}, nil},
		{"skipped HCM", user("a", rds) + `, ` + user("c", `{"http_filters": 5}`), ``, ``, []string{"RD0"}, nil},
		{"bootstrap sources", skipped + `, ` + user("a", rds), boot,
			`, {"@type": "type.googleapis.com/envoy.admin.v3.RoutesConfigDump", "static_route_configs": [{"route_config": {"name": "s"}}]}`,
			[]string{"RD0", "L2/C0/N0/RCI", "RS0"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dump := `{"configs": [
 {"@type": "type.googleapis.com/envoy.admin.v3.ListenersConfigDump", "dynamic_listeners": [` + c.dynamic + `], "static_listeners": [` + c.static + `]},
 {"@type": "type.googleapis.com/envoy.admin.v3.RoutesConfigDump", "dynamic_route_configs": [{"route_config": {"name": "r"}}]}` + c.sections + `]}`
			snap, err := parser.Parse(strings.NewReader(dump), parser.Options{Capture: model.CaptureComplete})
			if err != nil {
				t.Fatal(err)
			}
			ix, err := provenance.Compose(snap)
			if err != nil {
				t.Fatal(err)
			}
			for _, b := range c.blocks {
				if !gapped(ix, model.ID(b)) {
					t.Errorf("%s: no listenersSkipped gap; inputs %+v", b, ix.Inputs(model.ID(b)))
				}
				if !slices.Contains(ix.Dependencies(model.ID(b)).Gaps, provenance.Gap{Subject: model.ID(b)}) {
					t.Errorf("%s: Dependencies gaps %+v lack the block", b, ix.Dependencies(model.ID(b)).Gaps)
				}
			}
			for _, b := range c.clean {
				if gapped(ix, model.ID(b)) {
					t.Errorf("%s: unexpected listenersSkipped gap", b)
				}
			}
		})
	}
}

// TestListenersSkipped_OtherSection: a partial section that isn't the
// listener section gives no gap, even when Coverage.Listeners was left zero.
func TestListenersSkipped_OtherSection(t *testing.T) {
	snap := twoListeners()
	snap.Coverage = model.Coverage{Sections: []model.SectionCoverage{
		{Type: "type.googleapis.com/envoy.admin.v3.RoutesConfigDump", Status: model.CoveragePartial}}}
	ix, err := provenance.Compose(snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range snap.RouteConfigs {
		if gapped(ix, s.ID) {
			t.Errorf("%s: listenersSkipped gap from a route section", s.ID)
		}
	}
}

func gapped(ix *provenance.Index, block model.ID) bool {
	return slices.ContainsFunc(ix.Inputs(block), func(in provenance.Input) bool {
		return in.Reason == provenance.ReasonListenersSkipped && in.Status == provenance.InputGap && in.Subject == block
	})
}

// TestListenersSkipped_Superseded: a partial listener section that a later
// one replaced gives no gap, even with Coverage.Listeners left zero.
func TestListenersSkipped_Superseded(t *testing.T) {
	const lt = "type.googleapis.com/envoy.admin.v3.ListenersConfigDump"
	snap := twoListeners()
	snap.Coverage = model.Coverage{Sections: []model.SectionCoverage{
		{Type: lt, Status: model.CoveragePartial}, {Type: lt, Status: model.CoverageParsed}}}
	ix, err := provenance.Compose(snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range snap.RouteConfigs {
		if gapped(ix, s.ID) {
			t.Errorf("%s: listenersSkipped gap from a replaced section", s.ID)
		}
	}
}

// TestListenersSkipped_LastPartial: with several listener sections, a partial
// last one still gaps every route config source.
func TestListenersSkipped_LastPartial(t *testing.T) {
	const lt = "type.googleapis.com/envoy.admin.v3.ListenersConfigDump"
	snap := twoListeners()
	snap.Coverage = model.Coverage{Listeners: 1, Sections: []model.SectionCoverage{
		{Type: lt, Status: model.CoverageIgnored}, {Type: lt, Status: model.CoveragePartial}}}
	ix, err := provenance.Compose(snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range snap.RouteConfigs {
		if !gapped(ix, s.ID) {
			t.Errorf("%s: no listenersSkipped gap", s.ID)
		}
	}
}
