# Phase 12 — Remaining kgateway Policy Fields: design

**Status:** r2 approved by the owner (2026-12-01) after the Codex design review ([reviews/design-codex.md](reviews/design-codex.md)). Complete: implemented and phase-reviewed in four Codex rounds ([phase-12-complete.md](phase-12-complete.md)). R2 and R3 were amended in the fix rounds. Release `v0.9.0`: owner said go; the coordinating session merges and tags.
**Issue:** [#30](https://github.com/DuncanDoyle/xdsview/issues/30)
**Base:** `ceaba59` (`ceaba59981acd6a56db6a161e2b4695cbb0f1dd8`); rebased onto `066266e` (`v0.8.1`), so Phase 12's commits are `066266e..HEAD`
**Branch:** `duncandoyle/policyFields`
**Program:** no edge change. E15's contract (`PolicyRecord`, `FilterLink`) is unchanged; only the kgateway module emits more links.

## 1. Goal

The kgateway module links a TrafficPolicy's `merge.*` record to the HTTP filter slot the field configures. It knows six fields today ([`tables.go`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/adapter/kgateway/tables.go#L17-L24)): `extAuth`, `extProc`, `rateLimit.global`, `rateLimit.local`, `cors`, `headerModifiers`, plus `transformation` by name. #30 lists the rest: routes that use them show the policy under `policies:`, but the filter row has no owner.

The new scenario `testdata/scenarios/11-policy-fields` records each remaining field on kgateway v2.5.2 (Envoy 1.39.6). This phase maps each field against that dump and the kgateway source at v2.5.2.

`headerModifiers` is in #30's list but is already mapped; it needs nothing.

## 2. What the recording shows

Twelve HTTPRoutes, each with one route-level TrafficPolicy. `route-compression` sets two merge fields (`compression`, `decompression`); `route-compression-multi` sets `compression` with two codecs. Verified against the dump and against kgateway `v2.5.2` source under `pkg/kgateway/extensions2/plugins/trafficpolicy/`. Names in *italics* come from source only; the dump does not contain them.

| Merge field | Spec field | Listener slot (name) | Slot type (or delegate) | Per-route entry | kgateway source |
|---|---|---|---|---|---|
| `jwt` | `jwtAuth` | `jwt/<ns>/<ext>` | Composite delegate `jwt_authn.v3.JwtAuthentication` | `PerRouteConfig` | `jwt.go:104-106` |
| `jwt` (disable) | `jwtAuth.disable` | `global_disable/jwt` | `set_metadata` (helper) | `FilterConfig` | `jwt.go:96` |
| `compression` | `compression.responseCompression` | `envoy.filters.http.compressor` (Gzip), `envoy.filters.http.compressor.brotli`; *`.zstd`*: one per codec | `compressor.v3.Compressor` | `FilterConfig` | `compression.go:162-163, 176-184` |
| `decompression` | `compression.requestDecompression` | `envoy.filters.http.decompressor` (Gzip); *`.brotli`, `.zstd`* | `decompressor.v3.Decompressor` | `FilterConfig` | `compression.go:257-258, 277-285` |
| `oidc` | `oauth2` | `envoy.filters.http.oauth2/<ns>/<ext>` | `oauth2.v3.OAuth2` | `FilterConfig` | `oauth2.go:529-530, 553` |
| `csrf` | `csrf` | `envoy.filters.http.csrf` | `csrf.v3.CsrfPolicy` | `CsrfPolicy` | `csrf_policy.go:53` |
| `buffer` | `buffer` | `envoy.filters.http.buffer` | `buffer.v3.Buffer` | `BufferPerRoute` | `buffer.go:123` |
| `rbac` | `rbac` | `envoy.filters.http.rbac` | `rbac.v3.RBAC` | `RBACPerRoute` | `rbac.go:64` |
| `apiKeyAuth` | `apiKeyAuth` | `envoy.filters.http.api_key_auth` | `api_key_auth.v3.ApiKeyAuth` | `ApiKeyAuthPerRoute` | `api_key_auth.go:304` (disable: `:290`) |
| `basicAuth` | `basicAuth` | `envoy.filters.http.basic_auth` | `basic_auth.v3.BasicAuth` | `BasicAuthPerRoute` | `basic_auth_policy.go:78` (disable: `:69`) |
| `faultInjection` | `faultInjection` | `envoy.filters.http.fault` | `fault.v3.HTTPFault` | `HTTPFault` | `fault_injection.go:104, 109` |
| `httpACL` | `acl` | `dynamic_modules/http-acl` | `DynamicModuleFilter`, module `rust_module`, `filter_name` `http-acl` | `DynamicModuleFilterPerRoute` | `http_acl_plugin.go:22-23, 117` |

Findings beyond the table:

1. **Two codecs, two slots.** `route-compression-multi` sets Brotli and Gzip. One `compression` record has per-route config on two compressor slots. The kgateway module links a record only when one slot matches ([`module.go#L276-L285`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/adapter/kgateway/module.go#L276-L285)), and E15's Compose rule 4 drops both links when one record links two slots on one route ([`compose.go#L43-L47`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/envoy/provenance/compose.go#L43-L47), program P-010 rule 4). So this record stays unplaced in this phase (§4.2).
2. **The listener RBAC filter runs everywhere.** kgateway installs `envoy.filters.http.rbac` enabled, with an empty config, on every route of the chain. Only `route-rbac` has per-route config, so only it gets a link. The other routes keep the slot's default-on gap, as Phase 9 §5 already describes.
3. **The jwt slot is a Composite.** The slot type is `ExtensionWithMatcher`; the `jwt_authn` config sits in an `ExecuteFilterAction`. `candidates()` already walks to it (Phase 8 #5).
4. **The ACL filter is a dynamic module.** Its type says only `dynamic_modules`, like rustformation. The kind must come from the instance name, `filter_name` and module, as for `transformation` (Phase 8 #4).
5. **Spec and merge names differ** for `jwtAuth` → `jwt`, `oauth2` → `oidc`, `acl` → `httpACL`. Records carry the merge name; the table is keyed by it.
6. **The sides table lacked the decompressor.** `TestSides_CoverCorpus` failed on the new dump. Envoy 1.39.6 installs it as a stream filter (`decompressor/config.cc:35`), so it is `both`. This entry lands with the scenario (an Envoy fact, not a mapping).

Not recorded, so not mapped (the #30 rule: map once a dump shows it):

- `oauth2` with `jwt.accessToken` or `jwt.idToken` set adds a second slot, `envoy.filters.http.oauth2/jwt/<ns>/<ext>` of type `jwt_authn` (`oauth2.go:418, 533-534, 555`). A `jwt` block with neither adds nothing.
- The `*_enabled` helper filters (`jwt_enabled`, `basic_auth_enabled`, `api_key_auth_enabled`, `oauth2_enabled`) appear only with `enableAuthMetadata`.
- `basicAuth.disable` and `apiKeyAuth.disable` write a disabled entry for the same slot; they follow the same link without a new path.

## 3. Requirements

| # | Requirement |
|---|---|
| R1 | Each recorded field in §2 links its record to the slot the table names, on the route that carries the record, through the existing `link` path. |
| R2 | `jwtAuth.disable` links `jwt` to `global_disable/jwt`, as `extAuth`/`extProc` do today. The slot must be kgateway's helper: a `set_metadata` filter with one entry writing `{"disable": true}` to `dev.kgateway.disable_jwt` (`utils.go:34-65`); the same holds for the `extAuth`/`extProc` helpers. kgateway installs the helper only when the chain has a JWT provider (`traffic_policy_plugin.go:607-608`); without it the record stays unplaced. |
| R3 | `httpACL` links only to the installed slot named `dynamic_modules/http-acl` whose `filter_name` is `http-acl` and that loads kgateway's module: `librust_module.so` when a module file is set (Envoy then ignores the name, `dynamic_modules.cc:327-358`), else the name `rust_module`. The same module rule holds for `transformation`. A Composite delegate does not qualify, unlike `transformation`. Other dynamic modules get no link. |
| R4 | A `jwt` record links to a `jwt_authn` delegate only when the outer slot is named `jwt` or `jwt/<...>` (kgateway's `jwtFilterName`), plus the R2 helper. Never to the oauth2 JWT slot `envoy.filters.http.oauth2/jwt/...`. |
| R5 | `envoy.filters.http.oauth2/<ns>/<ext>` claims its GatewayExtension, as `jwt/<ns>/<ext>` does today. |
| R6 | A record that matches several slots on one route stays unplaced (no link, no wrong link), as E15 rule 4 requires. This covers a `compression` record with two codecs. |
| R7 | The policy table names kgateway `v2.5.2` (recorded in scenarios 10 and 11), and every entry, old and new, cites its v2.5.2 source file and line. |
| R8 | `TestPolicyTable_CoversCorpus` passes with the exclusion map removed. |
| R9 | Goldens outside scenario 11 change only in the table version inside link evidence (`policy field table v2.5.1` → `v2.5.2`). Scenario 11's goldens change only in filter rows and claims. |

## 4. Design

### 4.1 Table

`policyFilterKinds` gains, by filter kind (`filterKind` of the slot or delegate type):

| Field | Kind |
|---|---|
| `compression` | `compressor` |
| `decompression` | `decompressor` |
| `oidc` | `oauth2` |
| `csrf` | `csrf` |
| `buffer` | `buffer` |
| `rbac` | `rbac` |
| `apiKeyAuth` | `api_key_auth` |
| `basicAuth` | `basic_auth` |
| `faultInjection` | `fault` |

`globalDisable` gains `jwt`. A slot counts as the `global_disable/<name>` helper only when it has kgateway's shape: type `set_metadata`, with one entry writing `{"disable": true}` to `dev.kgateway.disable_<name>` (R2). This holds for the `extAuth` and `extProc` helpers too.

Two fields need a name check beside the kind, so they get their own case in `configures`, like `transformation`:

- `jwt`: a candidate of kind `jwt_authn` counts only when the outer slot (`f.Name`) is `jwt` or starts with `jwt/` (R4). The delegate is named `envoy.filters.http.jwt_authn`, so the check is on the outer slot. Names are kgateway's `jwtFilterName` (`jwt.go:574-578`). The `global_disable/jwt` helper still matches through `globalDisable`.
- `httpACL`: the module check `runsRustformation` does today, generalised to take the expected `filter_name` (`rustformation` or `http-acl`). The instance-name rule stays per field: `transformation` keeps its Composite delegate allowance; `httpACL` needs the installed slot itself named `dynamic_modules/http-acl` (R3).

`PolicyFields()` returns the union, so the corpus test sees the new fields.

### 4.2 Several matching slots (R6)

No change to `link` or Compose. A record that matches several slots on one route stays unplaced, which is what E15 rule 4 requires (Compose drops both links, [`compose.go#L43-L47`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/envoy/provenance/compose.go#L43-L47)).

That leaves a two-codec `compression` record without a link; it still shows under `policies:`, as today. Linking it would need an E15 contract change: Compose rule 4 and program P-010 rule 4 would have to allow several links from one record on one route. The change would also have to say which per-filter config proves a record owns a slot when records at several scopes configure the same field. `configuredFor` pools route, vhost, route config and weighted-backend config, and kgateway writes compression config at each of those scopes (`traffic_policy_plugin.go:372`, `merge.go:464`). That is tracked in [#34](https://github.com/DuncanDoyle/xdsview/issues/34), out of this phase (§5).

The same pooling affects single-slot fields only by failing closed. Take a route with `jwtAuth.disable` whose parent scope enables JWT: the route's `jwt` record matches both `global_disable/jwt` and `jwt/<ns>/<ext>`, so it gets no link. `extAuth` and `extProc` behave the same way today.

### 4.3 Extension claim (R5)

`extensionFilters` gains `envoy.filters.http.oauth2`, so `envoy.filters.http.oauth2/<ns>/<ext>` splits into three parts and claims `GatewayExtension <ns>/<ext>`. The four-part oauth2 JWT name doesn't match the three-part rule, so it gets no extension claim (not recorded, §2).

### 4.4 Version and citations (R7)

`PolicyTableVersion` becomes `v2.5.2`. `TestVersionTables_MatchCorpus` needs a recording of that version: scenarios 10 and 11 are. Every comment cites the v2.5.2 file. Two existing citations name files that don't exist at v2.5.1 or v2.5.2 (`global_rate_limit_policy.go`, `local_rate_limit_policy.go`; the files are `*_plugin.go`); they are corrected.

The version is part of each link's evidence text (`module.go:290`), so 17 JSON goldens change in that string only (R9). Step 5 checks that by diffing the goldens with the version string normalised.

### 4.5 Tests

- `TestPolicyTable_CoversCorpus`: each field's exclusion goes in the step that maps it; the exclusion map and its check go at the R8 gate.
- A table test in `pkg/adapter/kgateway` composes scenario 11 and asserts, per route, the exact set of `(record field, slot name)` links from §2, literal values (R1, R2). `route-compression-multi` expects no link and no `link-dropped` warning (R6); `route-rbac` one RBAC link, and its listener-level default-on gap for the RBAC slot stays.
- Negative cases on hand-built snapshots:
  - R4: a `jwt` record with an `envoy.filters.http.oauth2/jwt/...` `jwt_authn` slot gets no link.
  - R3: no `httpACL` link for `dynamic_modules/other` with `filter_name` `http-acl`; for `dynamic_modules/http-acl` with another `filter_name`; for one with another module; or for an ACL config as a Composite delegate. A local `librust_module.so` module path links.
  - `transformation` keeps its delegate allowance (existing tests stay green).
  - A `jwt` record on a route with `global_disable/jwt` whose vhost also configures `jwt/<ns>/<ext>` gets no link (fail closed, §4.2).
- `envoy.filters.http.oauth2/demo/oauth2-test` claims `GatewayExtension demo/oauth2-test` (R5).
- Goldens: `go test ./cmd/krp -update`. Outside scenario 11, the diff after replacing `v2.5.1` with `v2.5.2` in evidence strings must be empty (R9).

## 5. Out of scope

- The oauth2 JWT slot, the `*_enabled` helpers, and the disable paths of `basicAuth`/`apiKeyAuth`, until a dump shows them (§2).
- `TrafficPolicy` fields that configure route fields rather than filters (`retry`, `timeouts`, `urlRewrite`, `requestMirror`, `autoHostRewrite`, `statPrefix`, `tracing`, `internalRedirect`, `httpUpgrade`): they have no filter slot to link.
- Listener-scoped links for default-on slots (RBAC on routes without per-route config): Phase 9 §5 rule 7, unchanged.
- Several links from one record on one route (two-codec compression), and scope ownership when records at several levels configure one field: [#34](https://github.com/DuncanDoyle/xdsview/issues/34). The owner chose the direction: the consumer passes the policy spec in, and the kgateway module compares it with the filter config (§4.2).

## 6. Risks

| Risk | Mitigation |
|---|---|
| A two-codec compression policy shows no filter owner. | Same as today; the record stays under `policies:`. Named in the release notes; fix tracked in #34 (§5). |
| The version bump changes 17 existing goldens. | Evidence text only; checked by the normalised diff (R9). |
| kgateway changes a filter name or the merge key in a later minor. | R7 citations, `TestPolicyTable_CoversCorpus`, `TestVersionTables_MatchCorpus`; the standing "new kgateway minor" roadmap item re-records. |
| Name checks for `jwt` and `httpACL` miss a kgateway name variant. | They fail closed: no link, the record stays in `policies:` as today. |
| The scenario's test material looks real. | Public JWKS from a discarded key, `test-only` secret values, `example.com` hosts; Envoy redacts secrets in the dump. |

## 7. Release

Additive: more `FilterLink` claims, no API or contract change; the evidence text names `v2.5.2`. Minor `v0.9.0`, because the kgateway module's output changes for these fields: owner said go (2026-12-01); the coordinating session merges and tags. Notice to kgwctl and Snellius after release, per the program protocol.
