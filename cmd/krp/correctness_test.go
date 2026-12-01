package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/source"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/source/kube"
)

// fixture returns the path of a hand-built fixture dump.
func fixture(name string) string {
	return filepath.Join(testdataDir, "fixtures", name, "envoy", "config_dump.json")
}

// caseDumps returns the dumps of a case: its hand-built fixture, if there is
// one, then its recording per Envoy version in testdata/standalone.
func caseDumps(t *testing.T, name string) []string {
	t.Helper()
	var out []string
	if _, err := os.Stat(fixture(name)); err == nil {
		out = append(out, fixture(name))
	}
	recorded, _ := filepath.Glob(filepath.Join(testdataDir, "standalone", name, "envoy", "envoy-*", "config_dump.json"))
	if len(recorded) != 2 {
		t.Fatalf("%s: recordings %v, want one per Envoy version", name, recorded)
	}
	return append(out, recorded...)
}

// wantOutput runs krp dump on args and checks that text and JSON output hold
// the given lines.
func wantOutput(t *testing.T, args []string, text, json []string) {
	t.Helper()
	out, _, err := runKrp(t, append([]string{"dump"}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range text {
		if !strings.Contains(out, w) {
			t.Errorf("text lacks %q:\n%s", w, out)
		}
	}
	out, _, err = runKrp(t, append([]string{"dump", "-o", "json"}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range json {
		if !strings.Contains(out, w) {
			t.Errorf("JSON lacks %s", w)
		}
	}
}

// TestDump_StaticBootstrap: a static listener with an inline route config
// is shown, marked static, with its routes.
func TestDump_StaticBootstrap(t *testing.T) {
	for _, path := range caseDumps(t, "static-bootstrap") {
		wantOutput(t, []string{"--file", path},
			[]string{"health_listener [::]:9902 · active · static", "route /ready (exact)", "backend: local_service"},
			[]string{`"static": true`, `"id": "L0/C0/N0/RCI"`, `"reported": "RS0"`, `"id": "RS0"`})
	}
}

// TestDump_NetworkFilters: a chain without an HCM lists its network filters;
// so does an HCM chain with another network filter.
func TestDump_NetworkFilters(t *testing.T) {
	for _, path := range caseDumps(t, "tcp-proxy") {
		wantOutput(t, []string{"--file", path},
			[]string{
				"└─ network filters: envoy.filters.network.tcp_proxy (TcpProxy) · no HTTP connection manager",
				"network filters: envoy.filters.network.rbac (RBAC), envoy.filters.network.http_connection_manager (HttpConnectionManager)",
				"backend: web_backend",
			},
			[]string{`"networkFilters"`, `"id": "L0/C0/N0"`, `"id": "L1/C0/N1"`})
	}
}

// complete is a file source that reports a complete capture, as Admin does.
type complete struct{ source.Source }

func (complete) Capture() model.Capture { return model.CaptureComplete }

// TestDump_MissingRDS: scenario 00 without its RDS config shows the route
// config as missing, with a warning, when the capture is complete (live), and
// as not found from a file.
func TestDump_MissingRDS(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(testdataDir, "scenarios/00-simple/envoy/kgateway-v2.5.0/config_dump.json"))
	if err != nil {
		t.Fatal(err)
	}
	var dump struct {
		Configs []map[string]any `json:"configs"`
	}
	if err := json.Unmarshal(data, &dump); err != nil {
		t.Fatal(err)
	}
	for _, s := range dump.Configs {
		delete(s, "dynamic_route_configs")
	}
	data, _ = json.Marshal(dump)
	path := filepath.Join(t.TempDir(), "config_dump.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	defer func(g func(string, string, kube.Options) source.Source, h func(context.Context, kube.Options) ([]model.Ref, error)) {
		kubeGateway, kubeHTTPRoutes = g, h
	}(kubeGateway, kubeHTTPRoutes)
	kubeGateway = func(string, string, kube.Options) source.Source { return complete{source.File(path)} }
	kubeHTTPRoutes = func(context.Context, kube.Options) ([]model.Ref, error) { return nil, nil }

	out, stderr, err := runKrp(t, "dump", "--gateway", "gw", "-n", "ns")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "route config listener~80 missing: no route config has this name in a complete dump") {
		t.Errorf("text:\n%s", out)
	}
	if !strings.Contains(stderr, `warning: listener "listener~80" filter chain "listener~80": route config "listener~80" is missing`) {
		t.Errorf("stderr = %q", stderr)
	}
	out, _, _ = runKrp(t, "dump", "--gateway", "gw", "-n", "ns", "-o", "json")
	for _, w := range []string{`"state": "missing"`, `"code": "rds-missing"`, `"subject": "L0/C0/N0/RC"`} {
		if !strings.Contains(out, w) {
			t.Errorf("JSON lacks %s", w)
		}
	}

	out, stderr, _ = runKrp(t, "dump", "--file", path)
	if !strings.Contains(out, "route config listener~80 not found") || strings.Contains(stderr, "missing") {
		t.Errorf("file input: want not found and no warning; stdout:\n%s\nstderr %q", out, stderr)
	}
}

// lineWith returns the first line of out that contains s.
func lineWith(out, s string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, s) {
			return l
		}
	}
	return ""
}

// asComplete makes krp's live mode (--gateway gw -n ns) read path as a
// complete capture, as Admin does, until the test ends.
func asComplete(t *testing.T, path string) {
	g, h := kubeGateway, kubeHTTPRoutes
	t.Cleanup(func() { kubeGateway, kubeHTTPRoutes = g, h })
	kubeGateway = func(string, string, kube.Options) source.Source { return complete{source.File(path)} }
	kubeHTTPRoutes = func(context.Context, kube.Options) ([]model.Ref, error) { return nil, nil }
}

// TestDump_ECDS: ECDS filters say where their config comes from; an
// unresolved one is in position, marked "?" and labelled, never as running.
// A default config counts as running only in a complete capture.
func TestDump_ECDS(t *testing.T) {
	for _, path := range caseDumps(t, "ecds") {
		dumpECDS(t, path)
	}
}

func dumpECDS(t *testing.T, path string) {
	asComplete(t, path)
	unresolved := "unresolved: no ECDS config in this dump"
	for _, c := range []struct {
		args    []string
		dflt    string
		jsonHas string
	}{
		{[]string{"--gateway", "gw", "-n", "ns"}, "on · ECDS default config", `"configSource": "ecdsDefault"`},
		{[]string{"--file", path}, unresolved, `"state": "unresolved"`},
	} {
		out, _, err := runKrp(t, append([]string{"dump"}, c.args...)...)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]string{
			"ecds.found ":             "on · ECDS",
			"ecds.wrong_type ":        unresolved,
			"ecds.default ":           c.dflt,
			"ecds.default_no_warming": c.dflt,
			"ecds.none ":              unresolved,
		} {
			// Listener web's lines; a recording lists listener typed first.
			l := lineWith(out[strings.Index(out, "web "):], name)
			if !strings.Contains(l, want) {
				t.Errorf("%v: %s line = %q, want %q", c.args, name, l, want)
			}
			if strings.HasPrefix(want, "unresolved") && !strings.Contains(l, "?") {
				t.Errorf("%v: %s line = %q, want a ? mark", c.args, name, l)
			}
		}
		if strings.Contains(out, "not run:") {
			t.Errorf("an unresolved filter is listed as not run:\n%s", out)
		}
		wantOutput(t, c.args, nil, []string{`"state": "unresolved"`, c.jsonHas, `"source": "ecds"`, `"typeUrls"`})
	}
}

// TestDump_ECDSNetworkAndRouter: an ECDS network filter shows unresolved, not
// as a chain without an HCM; an ECDS router shows its upstream filters.
func TestDump_ECDSNetworkAndRouter(t *testing.T) {
	for _, path := range caseDumps(t, "ecds-network") {
		asComplete(t, path)
		wantOutput(t, []string{"--gateway", "gw", "-n", "ns"},
			[]string{"network filters: ecds.hcm (ECDS, unresolved) · HTTP filters unknown", "router upstream filters (as configured): envoy.filters.http.upstream_codec"},
			[]string{`"discovery": {`, `"name": "envoy.filters.http.upstream_codec"`})
		out, _, err := runKrp(t, "dump", "--file", path)
		if err != nil || strings.Contains(out, "no HTTP connection manager") {
			t.Errorf("%s: err %v; an unresolved ECDS network filter reads as no HCM:\n%s", path, err, out)
		}
	}
}

// TestDump_Matchers: every matcher form prints; unmodelled predicates show
// in text and JSON, so a route never looks wider than it is.
func TestDump_Matchers(t *testing.T) {
	wantOutput(t, []string{"--file", fixture("matchers")},
		[]string{
			"route /top (prefix) + case-insensitive + header(x-exact=a) + header(x-prefix prefix b) + header(x-suffix suffix c) + " +
				"header(x-contains contains d) + header(x-regex~e+) + header(x-present present) + header(x-absent absent) + " +
				"header(x-range in [1,5)) + header(x-bare present) + not header(x-not=f) + header(x-any any value)",
			"route /string (exact) + header(x-exact=A, ignore case) + header(x-prefix prefix b) + header(x-suffix suffix c) + " +
				"header(x-contains contains d) + header(x-regex~e+) + header(x-custom custom type.googleapis.com/example.CustomMatcher) + " +
				"header(x-empty=, missing as empty)",
			"route /query (exact) + query(exact=1) + query(prefix prefix Ab, ignore case) + query(regex~[0-9]+) + " +
				"query(present present) + query(absent absent) + query(bare present)",
			"route CONNECT",
			"route /other (prefix) + unparsed: cookies, dynamic_metadata, grpc, runtime_fraction, tls_context",
			"route unparsed: path_match_policy",
		},
		[]string{`"kind": "suffix"`, `"kind": "anyValue"`, `"invert": true`, `"ignoreCase": true`, `"caseSensitive": false`, `"connect": true`, `"unparsed": [`, `"path_match_policy"`})
}

// TestDump_ClusterSelectors: a route that picks its cluster per request says
// how, instead of showing no backend.
func TestDump_ClusterSelectors(t *testing.T) {
	wantOutput(t, []string{"--file", fixture("cluster-selectors")},
		[]string{
			"backend: from request header x-target-cluster",
			"backend: from cluster specifier plugin picker",
			"backend: from inline cluster specifier plugin inline-picker (InlinePicker)",
			"backend: web_backend",
		},
		[]string{`"kind": "route"`, `"clusterHeader": "x-target-cluster"`, `"clusterSpecifierPlugin": "picker"`, `"inlineClusterSpecifierPlugin"`})
}

// TestDump_RouteActions: redirects and direct responses print their fields;
// a direct response body never reaches the output, only its size.
func TestDump_RouteActions(t *testing.T) {
	wantOutput(t, []string{"--file", fixture("route-actions")},
		[]string{
			"redirect: 308 · scheme https · host new.example.test · port 8443 · path /moved · strip query",
			"redirect: 301 · prefix /v2/",
			`redirect: 302 · scheme http · regex ^/a/(.*) → /b/\1`,
			"redirect: 301 · path rewrite /new/%REQ(x-version)%",
			"direct response: 503 · body 24 bytes",
			"direct response: 200 · body 5 bytes",
			"direct response: 404 · body from a file",
			"direct response: 200 · body format",
			"direct response: 204",
			"filter action: type.googleapis.com/example.Action",
			"non-forwarding",
		},
		[]string{`"kind": "redirect"`, `"responseCode": 308`, `"kind": "directResponse"`, `"bodySize": 24`, `"kind": "filterAction"`, `"kind": "nonForwarding"`})
	for _, format := range []string{"text", "json"} {
		out, _, err := runKrp(t, "dump", "--file", fixture("route-actions"), "-o", format)
		if err != nil || strings.Contains(out, "BODY-MARKER") {
			t.Errorf("-o %s: err %v; output holds a direct response body", format, err)
		}
	}
}

// TestDump_Coverage: one text line names the ignored sections; JSON lists
// every section; secrets never reach the output.
func TestDump_Coverage(t *testing.T) {
	wantOutput(t, []string{"--file", fixture("coverage")},
		[]string{
			"ignored dump sections: BootstrapConfigDump, ClustersConfigDump, EndpointsConfigDump, ScopedRoutesConfigDump, SecretsConfigDump, UnknownConfigDump",
			"route config: scoped routes, not parsed",
		},
		[]string{`"coverage": {`, `"status": "partial"`, `"status": "ignored"`, `"scopedRoutes": true`})
	for _, format := range []string{"text", "json"} {
		out, stderr, err := runKrp(t, "dump", "--file", fixture("coverage"), "-o", format)
		if err != nil || strings.Contains(out+stderr, "SECRET-MARKER") {
			t.Errorf("-o %s: err %v; output holds a secret", format, err)
		}
	}
}

// TestDump_UnjoinedUseChain: an HCM with no joined route config (here scoped
// routes) has its chain in JSON under the use's ID, as text prints it.
func TestDump_UnjoinedUseChain(t *testing.T) {
	out, _, err := runKrp(t, "dump", "--file", fixture("coverage"), "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Snapshot model.Snapshot                    `json:"snapshot"`
		Chains   map[model.ID]model.EffectiveChain `json:"chains"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, l := range doc.Snapshot.Listeners {
		for _, fc := range l.FilterChains {
			if hcm := fc.HCM; hcm != nil && hcm.RouteConfig == nil {
				found = true
				if c, ok := doc.Chains[hcm.RouteConfigUse.ID]; !ok || len(c.Filters) != len(hcm.HTTPFilters) {
					t.Errorf("%s: use chain = %+v, want one entry per HTTP filter", hcm.RouteConfigUse.ID, c)
				}
			}
		}
	}
	if !found {
		t.Fatal("no HCM without a route config in the fixture")
	}
}

// TestDump_DefaultFilterChain: the default chain is shown last, labelled,
// with its routes and their chains.
func TestDump_DefaultFilterChain(t *testing.T) {
	for _, path := range caseDumps(t, "default-chain") {
		wantOutput(t, []string{"--file", path},
			[]string{"├─ chain known · TLS known.example.test", "└─ default chain fallback", "backend: fallback_backend", "1 envoy.filters.http.router  on"},
			[]string{`"id": "L0/Cd"`, `"default": true`, `"L0/Cd/N0/RC/V0/R0"`})
		// Envoy ignores the default chain's filter_chain_match (listener.proto);
		// the dump still has it, so its absence here is the parser's doing.
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "ignored.example.test") {
			t.Fatalf("%s: err %v; the dump lacks the default chain's SNI", path, err)
		}
		for _, format := range []string{"text", "json"} {
			out, _, err := runKrp(t, "dump", "--file", path, "-o", format)
			if err != nil || strings.Contains(out, "ignored.example.test") {
				t.Errorf("%s -o %s: err %v; output shows the default chain's SNI:\n%s", path, format, err, out)
			}
		}
	}
}
