# static-bootstrap

A static listener `health_listener` with an inline route config, from the bootstrap only. Envoy lists the inline route config again under `static_route_configs`.

A static route config that no parsed listener uses is in `ecds-network` (`discovered_route`).
