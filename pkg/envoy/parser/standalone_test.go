package parser_test

import (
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

// TestStandalone_Recorded: every standalone case has a recording and its
// server_info for every Envoy version, from that Envoy version.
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
			info, err := os.ReadFile(filepath.Join(dir, "server_info.json"))
			if err != nil || !strings.Contains(string(info), "/"+v+"/") {
				t.Errorf("%s: server_info missing or not Envoy %s (%v)", dir, v, err)
			}
			if snap := parsePath(t, filepath.Join(dir, "config_dump.json"), model.CaptureComplete); len(snap.Listeners) == 0 {
				t.Errorf("%s: no listeners", dir)
			}
		}
	}
}
