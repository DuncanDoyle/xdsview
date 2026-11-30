package provenance_test

import (
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/parser"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/provenance"
)

// TestInputs_ListenersSkipped: when a listener entry was skipped, a route
// config source's users may be incomplete, so its block has a gap.
func TestInputs_ListenersSkipped(t *testing.T) {
	user := `{"name": "a", "active_state": {"listener": {"name": "a", "filter_chains": [{"filters": [
 {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"rds": {"route_config_name": "r"}, "http_filters": []}}]}]}}}`
	for _, c := range []struct {
		name    string
		entries string
		want    bool
	}{
		{"all read", user, false},
		{"skipped user", `{"name": "b", "active_state": 1}, ` + user, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dump := `{"configs": [
 {"@type": "type.googleapis.com/envoy.admin.v3.ListenersConfigDump", "dynamic_listeners": [` + c.entries + `]},
 {"@type": "type.googleapis.com/envoy.admin.v3.RoutesConfigDump", "dynamic_route_configs": [{"route_config": {"name": "r"}}]}]}`
			snap, err := parser.Parse(strings.NewReader(dump), parser.Options{Capture: model.CaptureComplete})
			if err != nil {
				t.Fatal(err)
			}
			ix, err := provenance.Compose(snap)
			if err != nil {
				t.Fatal(err)
			}
			got := false
			for _, in := range ix.Inputs("RD0") {
				if in.Reason == provenance.ReasonListenersSkipped {
					got = in.Status == provenance.InputGap && in.Subject == "RD0"
				}
			}
			if got != c.want {
				t.Errorf("listenersSkipped gap on RD0 = %v, want %v; inputs %+v", got, c.want, ix.Inputs("RD0"))
			}
		})
	}
}
