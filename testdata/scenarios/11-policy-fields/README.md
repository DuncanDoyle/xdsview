# Scenario 11: Policy fields

A kgateway v2.5.2 dump (Envoy 1.39.6, Gateway API v1.7.0) from a kind cluster, installed with `hack/route-source-values.yaml`. Each HTTPRoute carries one TrafficPolicy that sets one filter-backed field the kgateway module did not map before Phase 12 ([#30](https://github.com/DuncanDoyle/xdsview/issues/30)).

## What to observe

| Route | Policy field (spec) | Merge field | Filter slot | Per-route config |
|---|---|---|---|---|
| `route-jwt` | `jwtAuth` | `jwt` | `jwt/demo/jwt-test` (Composite delegate `jwt_authn`) | `PerRouteConfig` |
| `route-jwt-off` | `jwtAuth.disable` | `jwt` | `global_disable/jwt` | `FilterConfig` |
| `route-compression` | `compression` | `compression`, `decompression` | `envoy.filters.http.compressor`, `envoy.filters.http.decompressor` | `FilterConfig` |
| `route-compression-multi` | `compression` (Brotli, Gzip) | `compression` | `envoy.filters.http.compressor.brotli` and `envoy.filters.http.compressor` | `FilterConfig` on both |
| `route-oauth2` | `oauth2` | `oidc` | `envoy.filters.http.oauth2/demo/oauth2-test` | `FilterConfig` |
| `route-csrf` | `csrf` | `csrf` | `envoy.filters.http.csrf` | `CsrfPolicy` |
| `route-buffer` | `buffer` | `buffer` | `envoy.filters.http.buffer` | `BufferPerRoute` |
| `route-rbac` | `rbac` | `rbac` | `envoy.filters.http.rbac` | `RBACPerRoute` |
| `route-apikey` | `apiKeyAuth` | `apiKeyAuth` | `envoy.filters.http.api_key_auth` | `ApiKeyAuthPerRoute` |
| `route-basic` | `basicAuth` | `basicAuth` | `envoy.filters.http.basic_auth` | `BasicAuthPerRoute` |
| `route-fault` | `faultInjection` | `faultInjection` | `envoy.filters.http.fault` | `HTTPFault` |
| `route-acl` | `acl` | `httpACL` | `dynamic_modules/http-acl` (module `rust_module`, `filter_name` `http-acl`) | `DynamicModuleFilterPerRoute` |

- Every listener filter except `envoy.filters.http.rbac` and the router is disabled on the listener and enabled per route. The listener's RBAC filter has an empty config and runs on every route.
- The spec field name and the merge field differ for `jwtAuth` (`jwt`), `oauth2` (`oidc`) and `acl` (`httpACL`).
- Two codecs give two compressor filters, both configured by one `compression` record.

## K8S resources

`manifest.yaml`: namespace `demo`, the `echo` backend, Gateway `gw` with listener `http` (8080), one HTTPRoute and one TrafficPolicy per field, two GatewayExtensions (`jwt-test` with an inline public JWKS, `oauth2-test` with explicit endpoints), and two Secrets. All keys and secrets are test values; Envoy redacts secrets in the dump.

Like scenario 10, the manifest uses its own namespace and Gateway, so `hack/record-dumps.sh` skips it. To re-record, apply `manifest.yaml`, wait until every TrafficPolicy is Accepted, and save `/config_dump` (through `jq .`) and `/server_info` (trimmed as in `hack/record-dumps.sh`) from the `gw` proxy in namespace `demo`.

## Envoy dump

`envoy/kgateway-v2.5.2-route-source/config_dump.json`, with `server_info.json`.
