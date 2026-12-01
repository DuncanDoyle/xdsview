# ecds-network

- `discovered`: its only network filter, the HCM, comes from network ECDS. Envoy lists the HCM's inline route config `discovered_route` under `static_route_configs`, though no parsed listener uses it.
- `router`: its router comes from HTTP ECDS. The file has no resource, so Envoy rejects that update and runs the default config.

Envoy writes one `EcdsConfigDump` section per filter category (HTTP, network). `discovered_route` and `router_route` may swap places between runs.

Hand-built counterpart: `fixtures/ecds-network`.
