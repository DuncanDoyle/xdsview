package kgateway_test

import (
	"maps"
	"os"
	"slices"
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
		"jwt_example_com":               {"jwt": "jwt/demo/jwt-test"},
		"jwt-off_example_com":           {"jwt": "global_disable/jwt"},
		"acl_example_com":               {"httpACL": "dynamic_modules/http-acl"},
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

const jwtType = "type.googleapis.com/envoy.extensions.filters.http.jwt_authn.v3.JwtAuthentication"

// oneRoute is a dump with the given HTTP filters (JSON list items before the
// router), per-filter config on the vhost and route, and one merge field on
// the route.
func oneRoute(filters, vhostPFC, routePFC, field string) string {
	return `{"configs": [
 {"@type": "type.googleapis.com/envoy.admin.v3.ListenersConfigDump", "dynamic_listeners": [
  {"name": "listener~80", "active_state": {"listener": {"name": "listener~80", "filter_chains": [{"name": "listener~80", "filters": [
   {"name": "envoy.filters.network.http_connection_manager", "typed_config": {"rds": {"route_config_name": "listener~80"}, "http_filters": [` + filters + `,
    {"name": "envoy.filters.http.router", "typed_config": {"@type": "type.googleapis.com/envoy.extensions.filters.http.router.v3.Router"}}]}}]}]}}}]},
 {"@type": "type.googleapis.com/envoy.admin.v3.RoutesConfigDump", "dynamic_route_configs": [
  {"route_config": {"name": "listener~80", "virtual_hosts": [{"name": "listener~80~example_com", "domains": ["example.com"],
   "typed_per_filter_config": {` + vhostPFC + `}, "routes": [
   {"name": "listener~80~example_com-route-0-httproute-web-ns-0-0-matcher-0", "match": {"prefix": "/"}, "route": {"cluster": "kube_ns_web_80"},
    "typed_per_filter_config": {` + routePFC + `}, ` + mergeMD(field, "p") + `}]}]}}]}]}`
}

// slotNames returns the filter names of the route's links.
func slotNames(t *testing.T, dump string) []string {
	t.Helper()
	snap := parse(t, dump)
	ix := compose(t, snap)
	names := map[model.ID]string{}
	for _, f := range snap.Listeners[0].FilterChains[0].HCM.HTTPFilters {
		names[f.ID] = f.Name
	}
	var out []string
	for _, c := range ix.About("L0/C0/N0/RC/V0/R0") {
		if l, ok := c.Assertion.(provenance.FilterLink); ok {
			out = append(out, names[l.Slot])
		}
	}
	return out
}

// filter is a disabled HTTP filter with an empty config of type typ.
func filter(name, typ string) string {
	return `{"name": "` + name + `", "disabled": true, "typed_config": {"@type": "` + typ + `"}}`
}

// TestFieldLinks_JWT (R2, R4): a jwt record links to kgateway's JWT slots by
// their outer name, never to oauth2's JWT slot, and fails closed when the
// disable helper and a parent's JWT slot both match.
func TestFieldLinks_JWT(t *testing.T) {
	const setMD = "type.googleapis.com/envoy.extensions.filters.http.set_metadata.v3.Config"
	cases := []struct {
		name, filters, vhost, route string
		want                        []string
	}{
		{"bare jwt slot", filter("jwt", jwtType), ``, `"jwt": {}`, []string{"jwt"}},
		{"oauth2 jwt slot", filter("envoy.filters.http.oauth2/jwt/ns/o", jwtType), ``, `"envoy.filters.http.oauth2/jwt/ns/o": {}`, nil},
		{"other jwt_authn name", filter("my-jwt", jwtType), ``, `"my-jwt": {}`, nil},
		{"disable with parent jwt", filter("global_disable/jwt", setMD) + `, ` + filter("jwt/ns/x", jwtType),
			`"jwt/ns/x": {}`, `"global_disable/jwt": {}`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := slotNames(t, oneRoute(c.filters, c.vhost, c.route, "jwt")); !slices.Equal(got, c.want) {
				t.Errorf("links %v, want %v", got, c.want)
			}
		})
	}
}

// TestExtension_OAuth2 (R5): kgateway's oauth2 slot names its GatewayExtension,
// like the JWT slot does.
func TestExtension_OAuth2(t *testing.T) {
	_, ix, snap := fieldLinks(t)
	want := map[string]string{
		"envoy.filters.http.oauth2/demo/oauth2-test": "oauth2-test",
		"jwt/demo/jwt-test":                          "jwt-test",
	}
	for _, f := range snap.Listeners[0].FilterChains[0].HCM.HTTPFilters {
		name, ok := want[f.Name]
		if !ok {
			continue
		}
		res := provenance.Resolve[provenance.ExtensionSource](ix, f.ID)
		ext := model.Ref{Group: "gateway.kgateway.dev", Kind: "GatewayExtension", Namespace: "demo", Name: name}
		if len(res.Candidates) != 1 || res.Candidates[0].Extension == nil || *res.Candidates[0].Extension != ext {
			t.Errorf("%s extension %+v, want %v", f.Name, res.Candidates, ext)
		}
	}
}

// TestFieldLinks_ACL (R3): httpACL links only to the installed slot
// dynamic_modules/http-acl running kgateway's module with filter_name http-acl.
func TestFieldLinks_ACL(t *testing.T) {
	module := func(name, filterName, lib string) string {
		cfg := `{"@type": "type.googleapis.com/envoy.extensions.filters.http.dynamic_modules.v3.DynamicModuleFilter", "dynamic_module_config": {"name": "rust_module"`
		if lib != "" {
			cfg += `, "module": {"local": {"filename": "` + lib + `"}}`
		}
		cfg += `}, "filter_name": "` + filterName + `"}`
		return `{"name": "` + name + `", "disabled": true, "typed_config": ` + cfg + `}`
	}
	// The ACL module as a Composite delegate under another slot name.
	delegate := `{"name": "composite_acl", "disabled": true, "typed_config": {"@type": "type.googleapis.com/envoy.extensions.common.matching.v3.ExtensionWithMatcher",
  "extension_config": {"name": "c", "typed_config": {"@type": "type.googleapis.com/envoy.extensions.filters.http.composite.v3.Composite"}},
  "xds_matcher": {"on_no_match": {"action": {"name": "a", "typed_config": {"@type": "type.googleapis.com/envoy.extensions.filters.http.composite.v3.ExecuteFilterAction",
   "typed_config": {"name": "dynamic_modules/http-acl", "typed_config": {"@type": "type.googleapis.com/envoy.extensions.filters.http.dynamic_modules.v3.DynamicModuleFilter",
    "dynamic_module_config": {"name": "rust_module"}, "filter_name": "http-acl"}}}}}}}}`
	cases := []struct {
		name, filters, slot string
		want                []string
	}{
		{"recorded shape", module("dynamic_modules/http-acl", "http-acl", ""), "dynamic_modules/http-acl", []string{"dynamic_modules/http-acl"}},
		{"local module file", module("dynamic_modules/http-acl", "http-acl", "/lib/librust_module.so"), "dynamic_modules/http-acl", []string{"dynamic_modules/http-acl"}},
		{"other instance name", module("dynamic_modules/other", "http-acl", ""), "dynamic_modules/other", nil},
		{"other filter_name", module("dynamic_modules/http-acl", "other", ""), "dynamic_modules/http-acl", nil},
		{"other module file", module("dynamic_modules/http-acl", "http-acl", "/lib/libother.so"), "dynamic_modules/http-acl", nil},
		{"composite delegate", delegate, "composite_acl", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := slotNames(t, oneRoute(c.filters, ``, `"`+c.slot+`": {}`, "httpACL")); !slices.Equal(got, c.want) {
				t.Errorf("links %v, want %v", got, c.want)
			}
		})
	}
}
