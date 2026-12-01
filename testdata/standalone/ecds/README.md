# ecds

Two steps. Envoy starts with `config/lds.yaml`; once it is LIVE, `config/step2/lds.yaml` is moved in.

- `typed` (first, so it subscribes first): `ecds.wrong_type` allows RBAC and gets the RBAC entry.
- `web`: `ecds.found` and `ecds.matched` (an `ExtensionWithMatcher`) have entries; `ecds.wrong_type` allows only Lua, so the RBAC entry is not its config; `ecds.default` and `ecds.default_no_warming` read an empty file, so Envoy runs their defaults; `ecds.none` reads an empty file and has no default.
- `pending` (step 2): `ecds.default` uses a gRPC source that never answers, with no fetch timeout, so the listener stays warming.

ECDS entries and the inline route configs under `static_route_configs` may change order between runs.

Hand-built counterpart: `fixtures/ecds`, including its `wrong_type` entry.
