package kgateway_test

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/provenance"
)

const fieldsDump = "../../../testdata/scenarios/11-policy-fields/envoy/kgateway-v2.5.2-route-source/config_dump.json"

// fieldLinks composes scenario 11 and returns, per virtual host (the part of
// its name after "~"), each linked record's field and the slot's filter name.
func fieldLinks(t *testing.T) (map[string]map[string]string, *provenance.Index, *model.Snapshot) {
	t.Helper()
	b, err := os.ReadFile(fieldsDump)
	if err != nil {
		t.Fatal(err)
	}
	snap := parse(t, string(b))
	ix := compose(t, snap)
	out := map[string]map[string]string{}
	for _, l := range snap.Listeners {
		for _, fc := range l.FilterChains {
			if fc.HCM == nil || fc.HCM.RouteConfig == nil {
				continue
			}
			names := map[model.ID]string{}
			for _, f := range fc.HCM.HTTPFilters {
				names[f.ID] = f.Name
			}
			for _, vh := range fc.HCM.RouteConfig.VirtualHosts {
				host := vh.Name[strings.LastIndex(vh.Name, "~")+1:]
				got := map[string]string{}
				for _, r := range vh.Routes {
					for _, c := range ix.About(r.ID) {
						if link, ok := c.Assertion.(provenance.FilterLink); ok {
							rec, _ := ix.Record(c)
							got[rec.Assertion.(provenance.PolicyRecord).Field] = names[link.Slot]
						}
					}
				}
				out[host] = got
			}
		}
	}
	return out, ix, snap
}

// TestFieldLinks (Phase 12 R1, R2, R6): each scenario-11 route links its
// record to the slot design §2 names, and nothing else.
func TestFieldLinks(t *testing.T) {
	want := map[string]map[string]string{
		"apikey_example_com":            {"apiKeyAuth": "envoy.filters.http.api_key_auth"},
		"basic_example_com":             {"basicAuth": "envoy.filters.http.basic_auth"},
		"buffer_example_com":            {"buffer": "envoy.filters.http.buffer"},
		"compression_example_com":       {"compression": "envoy.filters.http.compressor", "decompression": "envoy.filters.http.decompressor"},
		"compression-multi_example_com": {}, // two compressor slots: unplaced (R6)
		"csrf_example_com":              {"csrf": "envoy.filters.http.csrf"},
		"fault_example_com":             {"faultInjection": "envoy.filters.http.fault"},
		"oauth2_example_com":            {"oidc": "envoy.filters.http.oauth2/demo/oauth2-test"},
		"rbac_example_com":              {"rbac": "envoy.filters.http.rbac"},
	}
	got, ix, snap := fieldLinks(t)
	for host, w := range want {
		if !maps.Equal(got[host], w) {
			t.Errorf("%s links %v, want %v", host, got[host], w)
		}
	}

	// The listener's RBAC filter runs on every route with an empty config, so
	// route-rbac's link covers its route-level input but the listener gap stays.
	hcm := snap.Listeners[0].FilterChains[0].HCM
	var rbacSlot, rbacRoute model.ID
	for _, f := range hcm.HTTPFilters {
		if f.Name == "envoy.filters.http.rbac" {
			rbacSlot = f.ID
		}
	}
	for _, vh := range hcm.RouteConfig.VirtualHosts {
		if strings.HasSuffix(vh.Name, "~rbac_example_com") {
			rbacRoute = vh.Routes[0].ID
		}
	}
	status := map[provenance.Level]provenance.InputStatus{}
	for _, in := range ix.Inputs(rbacRoute) {
		if in.Kind == provenance.KindPolicyRecord && in.Slot == rbacSlot {
			status[in.Level] = in.Status
		}
	}
	if status[provenance.LevelRoute] != provenance.InputCovered || status[provenance.LevelListener] != provenance.InputGap {
		t.Errorf("route-rbac RBAC inputs %v, want route covered and listener gap", status)
	}
}
