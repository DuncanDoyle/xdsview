# Standalone-Envoy recordings

Config dumps from a stock Envoy container with no control plane, for config that no kgateway recording has. Each case has:

- `config/`: the bootstrap (`envoy.yaml`), the xDS files it reads (LDS, RDS, ECDS), `expect` (the listener states and LDS version to wait for) and, for a two-step case, `step2/`.
- `envoy/envoy-<version>/`: `config_dump.json` and `server_info.json` per Envoy version. The versions are the ones the kgateway recordings run.

Record with `hack/record-envoy.sh <envoy-version> [case ...]`; it needs Docker, curl and jq. The dump is written with sorted object keys; section and list order are Envoy's.

Two fresh runs give the same dump except for `last_updated` and for lists Envoy keeps in hash containers: the node's extension list in the bootstrap, ECDS entries, and `static_route_configs`. Behaviour tests match those by name, never by position; only the goldens, a snapshot of the committed recording, follow their order.

A re-recording can reorder those lists, and the goldens with them; review that `-update` diff like any other.
