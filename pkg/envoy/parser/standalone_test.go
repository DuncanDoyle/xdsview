package parser_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/DuncanDoyle/xdsview/pkg/envoy/model"
	"github.com/DuncanDoyle/xdsview/pkg/envoy/parser"
)

const standalone = "../../../testdata/standalone/"

// envoyVersions are the Envoy versions the standalone recordings run: the ones
// the kgateway recordings run (hack/record-envoy.sh).
var envoyVersions = []string{"1.38.7", "1.39.6"}

// standaloneCases are the cases in testdata/standalone.
var standaloneCases = []string{"default-chain", "ecds", "ecds-mixed", "ecds-network", "static-bootstrap", "tcp-proxy", "upstream-extproc"}

// dumps returns the dump paths of a case: its hand-built fixture, if there is
// one, then its recording per Envoy version.
func dumps(t testing.TB, name string) []string {
	t.Helper()
	var out []string
	if p := fixtures + name + "/envoy/config_dump.json"; exists(p) {
		out = append(out, p)
	}
	for _, v := range envoyVersions {
		p := standalone + name + "/envoy/envoy-" + v + "/config_dump.json"
		if !exists(p) {
			t.Fatalf("no recording %s", p)
		}
		out = append(out, p)
	}
	return out
}

// recordings returns only the recordings of a case, one per Envoy version.
func recordings(t testing.TB, name string) []string {
	t.Helper()
	out := dumps(t, name)
	if !strings.HasPrefix(out[0], fixtures) {
		return out
	}
	return out[1:]
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// parsePath parses the dump at path with the given capture.
func parsePath(t testing.TB, path string, capture model.Capture) *model.Snapshot {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := parser.Parse(strings.NewReader(string(data)), parser.Options{Capture: capture})
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// listener returns the listener named name; Envoy's listener order is not part of these tests.
func listener(t testing.TB, snap *model.Snapshot, name string) *model.Listener {
	t.Helper()
	for i := range snap.Listeners {
		if snap.Listeners[i].Name == name {
			return &snap.Listeners[i]
		}
	}
	t.Fatalf("no listener %q", name)
	return nil
}

// rawDump is the part of a dump the position checks read, decoded without the parser.
type rawDump struct {
	Configs []struct {
		Type      string `json:"@type"`
		Bootstrap struct {
			Node struct {
				Build struct {
					Metadata map[string]string `json:"metadata"`
				} `json:"user_agent_build_version"`
			} `json:"node"`
		} `json:"bootstrap"`
		Dynamic []struct {
			Name string `json:"name"`
		} `json:"dynamic_listeners"`
		Static []struct {
			Listener struct {
				Name string `json:"name"`
			} `json:"listener"`
		} `json:"static_listeners"`
		StaticRoutes []struct {
			RouteConfig struct {
				Name string `json:"name"`
			} `json:"route_config"`
		} `json:"static_route_configs"`
	} `json:"configs"`
}

func readRaw(t testing.TB, path string) rawDump {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var d rawDump
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

// wantDumpPositions checks that each listener's ID is its position in the
// dump: dynamic listeners first, then static ones.
func wantDumpPositions(t testing.TB, path string, snap *model.Snapshot) {
	t.Helper()
	var names []string
	for _, c := range readRaw(t, path).Configs {
		if strings.HasSuffix(c.Type, ".ListenersConfigDump") {
			for _, l := range c.Dynamic {
				names = append(names, l.Name)
			}
			for _, l := range c.Static {
				names = append(names, l.Listener.Name)
			}
		}
	}
	var got []string
	for _, l := range snap.Listeners {
		got = append(got, string(l.ID)+" "+l.Name)
	}
	var want []string
	for i, n := range names {
		want = append(want, fmt.Sprintf("L%d %s", i, n))
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: listeners %v, want %v", path, got, want)
	}
}

// staticRoutePosition returns the position of the static route config named name in the dump.
func staticRoutePosition(t testing.TB, path, name string) int {
	t.Helper()
	for _, c := range readRaw(t, path).Configs {
		for i, r := range c.StaticRoutes {
			if r.RouteConfig.Name == name {
				return i
			}
		}
	}
	t.Fatalf("%s: no static route config %q", path, name)
	return -1
}

// TestStandalone_Recorded: every standalone case has a recording and its
// server_info for every Envoy version, from the same Envoy build as the dump.
func TestStandalone_Recorded(t *testing.T) {
	entries, err := os.ReadDir(standalone)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		if e.IsDir() {
			got = append(got, e.Name())
		}
	}
	if !slices.Equal(got, standaloneCases) {
		t.Fatalf("cases = %v, want %v", got, standaloneCases)
	}
	for _, c := range standaloneCases {
		for _, v := range envoyVersions {
			dir := filepath.Join(standalone, c, "envoy", "envoy-"+v)
			// server_info.version is "<build sha>/<version>/<status>/<build type>/<ssl>".
			var info struct{ Version string }
			data, err := os.ReadFile(filepath.Join(dir, "server_info.json"))
			if err == nil {
				err = json.Unmarshal(data, &info)
			}
			parts := strings.Split(info.Version, "/")
			if err != nil || len(parts) != 5 || parts[1] != v {
				t.Errorf("%s: server_info version %q, want Envoy %s (%v)", dir, info.Version, v, err)
				continue
			}
			dump := filepath.Join(dir, "config_dump.json")
			if snap := parsePath(t, dump, model.CaptureComplete); len(snap.Listeners) == 0 {
				t.Errorf("%s: no listeners", dir)
			}
			// The dump's own build SHA must be the one server_info names.
			var sha string
			for _, c := range readRaw(t, dump).Configs {
				if s := c.Bootstrap.Node.Build.Metadata["revision.sha"]; s != "" {
					sha = s
				}
			}
			if sha == "" || sha != parts[0] {
				t.Errorf("%s: dump build %q, server_info build %q", dir, sha, parts[0])
			}
		}
	}
}
