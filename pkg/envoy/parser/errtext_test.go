package parser

import (
	"encoding/json"
	"fmt"
	"testing"
)

// TestStableErrText checks the wording of JSON type errors in warnings. Each
// case must read the same on every supported Go release.
func TestStableErrText(t *testing.T) {
	type vhost struct {
		Domains []string `json:"domains"`
	}
	type rc struct {
		VirtualHosts []vhost `json:"virtual_hosts"`
	}
	type doc struct {
		RouteConfig rc `json:"route_config"`
	}
	type port struct {
		PortValue uint32 `json:"port_value"`
	}
	cases := []struct {
		name, in string
		into     func() any
		want     string
	}{
		{"named field", `{"route_config":{"virtual_hosts":1}}`, func() any { return &doc{} },
			"json: field route_config.virtual_hosts: got a JSON number, want an array"},
		{"inside an array", `{"route_config":{"virtual_hosts":[{"domains":1}]}}`, func() any { return &doc{} },
			"json: field route_config.virtual_hosts.domains: got a JSON number, want an array"},
		{"no field", `[]`, func() any { return &doc{} },
			"json: got a JSON array, want an object"},
		{"integer field", `{"port_value":1.5}`, func() any { return &port{} },
			"json: field port_value: got a JSON number 1.5, want an integer"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(c.in), c.into())
			if err == nil {
				t.Fatal("expected a decode error")
			}
			if got := stableErrText(err); got != c.want {
				t.Errorf("got  %q\nwant %q", got, c.want)
			}
			// A %w wrapper keeps its own text around the rewritten cause.
			wrapped := fmt.Errorf("listener x: %w", err)
			if got := stableErrText(wrapped); got != "listener x: "+c.want {
				t.Errorf("wrapped: got %q", got)
			}
		})
	}
}
