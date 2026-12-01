# static-bootstrap

A static listener `health_listener` with an inline route config, from the bootstrap only. Envoy lists the inline route config again under `static_route_configs`.

Hand-built counterpart: `fixtures/static-bootstrap`. Its `spare_route`, a static route config no listener uses, is not something Envoy writes; the real form of that case is `discovered_route` in `ecds-network`.
