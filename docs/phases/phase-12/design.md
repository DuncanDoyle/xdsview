# Phase 12 — Remaining kgateway Policy Fields: design

**Status:** draft r1, waiting for the Codex design review and owner approval. Not yet in `phase-status.md` or `roadmap.md`: Phase 11 (A8) holds those files on another branch, so the status is merged at approval.
**Issue:** [#30](https://github.com/DuncanDoyle/xdsview/issues/30)
**Base:** `ceaba59` (`ceaba59981acd6a56db6a161e2b4695cbb0f1dd8`)
**Branch:** `duncandoyle/policyFields`
**Program:** no edge change. E15's contract (`PolicyRecord`, `FilterLink`) is unchanged; only the kgateway module emits more links.

## 1. Goal

The kgateway module links a TrafficPolicy's `merge.*` record to the HTTP filter slot the field configures. It knows six fields today ([`tables.go`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/adapter/kgateway/tables.go#L17-L24)): `extAuth`, `extProc`, `rateLimit.global`, `rateLimit.local`, `cors`, `headerModifiers`, plus `transformation` by name. #30 lists the rest: routes that use them show the policy under `policies:`, but the filter row has no owner.

The new scenario `testdata/scenarios/11-policy-fields` records each remaining field on kgateway v2.5.2 (Envoy 1.39.6). This phase maps each field against that dump and the kgateway source at v2.5.2.

`headerModifiers` is in #30's list but is already mapped; it needs nothing.

## 2. What the recording shows

One HTTPRoute per field, each with one TrafficPolicy (route level). Verified against the dump and against kgateway `v2.5.2` source under `pkg/kgateway/extensions2/plugins/trafficpolicy/`.

| Merge field | Spec field | Listener slot (name) | Slot type (or delegate) | Per-route entry | kgateway source |
|---|---|---|---|---|---|
| `jwt` | `jwtAuth` | `jwt/<ns>/<ext>` | Composite delegate `jwt_authn.v3.JwtAuthentication` | `PerRouteConfig` | `jwt.go:104-106` |
| `jwt` (disable) | `jwtAuth.disable` | `global_disable/jwt` | `set_metadata` (helper) | `FilterConfig` | `jwt.go:96` |
| `compression` | `compression.responseCompression` | `envoy.filters.http.compressor[.brotli\|.zstd]`, one per codec | `compressor.v3.Compressor` | `FilterConfig` | `compression.go:162-163, 176-184` |
| `decompression` | `compression.requestDecompression` | `envoy.filters.http.decompressor[.brotli\|.zstd]` | `decompressor.v3.Decompressor` | `FilterConfig` | `compression.go:257-258, 277-285` |
| `oidc` | `oauth2` | `envoy.filters.http.oauth2/<ns>/<ext>` | `oauth2.v3.OAuth2` | `FilterConfig` | `oauth2.go:529-530, 553` |
| `csrf` | `csrf` | `envoy.filters.http.csrf` | `csrf.v3.CsrfPolicy` | `CsrfPolicy` | `csrf_policy.go:53` |
| `buffer` | `buffer` | `envoy.filters.http.buffer` | `buffer.v3.Buffer` | `BufferPerRoute` | `buffer.go:123` |
| `rbac` | `rbac` | `envoy.filters.http.rbac` | `rbac.v3.RBAC` | `RBACPerRoute` | `rbac.go:64` |
| `apiKeyAuth` | `apiKeyAuth` | `envoy.filters.http.api_key_auth` | `api_key_auth.v3.ApiKeyAuth` | `ApiKeyAuthPerRoute` | `api_key_auth.go:304` (disable: `:290`) |
| `basicAuth` | `basicAuth` | `envoy.filters.http.basic_auth` | `basic_auth.v3.BasicAuth` | `BasicAuthPerRoute` | `basic_auth_policy.go:78` (disable: `:69`) |
| `faultInjection` | `faultInjection` | `envoy.filters.http.fault` | `fault.v3.HTTPFault` | `HTTPFault` | `fault_injection.go:104, 109` |
| `httpACL` | `acl` | `dynamic_modules/http-acl` | `DynamicModuleFilter`, module `rust_module`, `filter_name` `http-acl` | `DynamicModuleFilterPerRoute` | `http_acl_plugin.go:22-23, 117` |

Findings beyond the table:

1. **Two codecs, two slots.** `route-compression-multi` sets Brotli and Gzip. One `compression` record has per-route config on two compressor slots. Today's link rule (Phase 9 design §5 rule 4: one matching slot or none, [`module.go#L276-L285`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/adapter/kgateway/module.go#L276-L285)) leaves that record unplaced.
2. **The listener RBAC filter runs everywhere.** kgateway installs `envoy.filters.http.rbac` enabled, with an empty config, on every route of the chain. Only `route-rbac` has per-route config, so only it gets a link. The other routes keep the slot's default-on gap, as Phase 9 §5 already describes.
3. **The jwt slot is a Composite.** The slot type is `ExtensionWithMatcher`; the `jwt_authn` config sits in an `ExecuteFilterAction`. `candidates()` already walks to it (Phase 8 #5).
4. **The ACL filter is a dynamic module.** Its type says only `dynamic_modules`, like rustformation. The kind must come from the instance name, `filter_name` and module, as for `transformation` (Phase 8 #4).
5. **Spec and merge names differ** for `jwtAuth` → `jwt`, `oauth2` → `oidc`, `acl` → `httpACL`. Records carry the merge name; the table is keyed by it.
6. **The sides table lacked the decompressor.** `TestSides_CoverCorpus` failed on the new dump. Envoy 1.39.6 installs it as a stream filter (`decompressor/config.cc:35`), so it is `both`. This entry lands with the scenario (an Envoy fact, not a mapping).

Not recorded, so not mapped (the #30 rule: map once a dump shows it):

- `oauth2` with `jwt` set adds a second slot, `envoy.filters.http.oauth2/jwt/<ns>/<ext>` of type `jwt_authn` (`oauth2.go:533-534, 555`).
- The `*_enabled` helper filters (`jwt_enabled`, `basic_auth_enabled`, `api_key_auth_enabled`, `oauth2_enabled`) appear only with `enableAuthMetadata`.
- `basicAuth.disable` and `apiKeyAuth.disable` write a disabled entry for the same slot; they follow the same link without a new path.

## 3. Requirements

| # | Requirement |
|---|---|
| R1 | Each recorded field in §2 links its record to the slot the table names, on the route that carries the record, through the existing `link` path. |
| R2 | `jwtAuth.disable` links `jwt` to `global_disable/jwt`, as `extAuth`/`extProc` do today. |
| R3 | `httpACL` links only to a dynamic module instance named `dynamic_modules/http-acl` whose `filter_name` is `http-acl` and whose module is kgateway's `rust_module` (local `librust_module.so` when a module path is set). Other dynamic modules get no link. |
| R4 | A `jwt` record links only to a `jwt_authn` slot that kgateway names for JWT (`jwt` or `jwt/<...>`), never to the oauth2 JWT slot `envoy.filters.http.oauth2/jwt/...`. |
| R5 | `envoy.filters.http.oauth2/<ns>/<ext>` claims its GatewayExtension, as `jwt/<ns>/<ext>` does today. |
| R6 | `compression` and `decompression` link one record to every slot of that kind that has per-route config on the route (one `FilterLink` claim per slot). Every other field keeps "one matching slot or none". |
| R7 | The policy table names kgateway `v2.5.2` (recorded in scenarios 10 and 11), and every entry, old and new, cites its v2.5.2 source file and line. |
| R8 | `TestPolicyTable_CoversCorpus` passes with no exclusions. |
| R9 | No other golden changes. Scenario 11's goldens change only in filter rows and claims. |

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

`globalDisable` gains `"jwt": "global_disable/jwt"`.

Two fields need a name check beside the kind, so they get their own case in `configures`, like `transformation`:

- `jwt`: kind `jwt_authn` and the slot name is `jwt` or starts with `jwt/` (R4). Names are kgateway's `jwtFilterName` (`jwt.go:574-578`).
- `httpACL`: the dynamic-module check `runsRustformation` does today, generalised to take the expected instance name and `filter_name`: `dynamic_modules/simple_mutations` + `rustformation`, and `dynamic_modules/http-acl` + `http-acl`. Same module rule (R3).

`PolicyFields()` returns the union, so the corpus test sees the new fields.

### 4.2 Multi-slot fields (R6)

A set `multiSlot = {compression, decompression}` in `tables.go`. In `link`, a record whose field is in the set emits one `FilterLink` per match; any other field keeps `len(match) == 1`.

Why only these two: kgateway writes one filter per codec for one field, and the merge picks one policy per field per route, so every matching slot with per-route config on that route came from that record. For the other fields a second match means a second filter of the same kind that this record may not own (two ext_authz GatewayExtensions, say), so "none" stays the safe answer.

Compose rule 4 checks each link on its own (record exists, applies to the route, slot in the HCM, per-route config present; [`compose.go#L278-L297`](https://github.com/DuncanDoyle/xdsview/blob/ceaba59981acd6a56db6a161e2b4695cbb0f1dd8/pkg/envoy/provenance/compose.go#L278-L297)), so two links for one record pass. The E15 contract says a link "names the record and one slot" (Phase 9 R4); it does not say a record has one link. Consumers that index links by record must already handle several: a record at listener level links on every route.

### 4.3 Extension claim (R5)

`extensionFilters` gains `envoy.filters.http.oauth2`, so `envoy.filters.http.oauth2/<ns>/<ext>` splits into three parts and claims `GatewayExtension <ns>/<ext>`. The four-part oauth2 JWT name doesn't match the three-part rule, so it gets no extension claim (not recorded, §2).

### 4.4 Version and citations (R7)

`PolicyTableVersion` becomes `v2.5.2`. `TestVersionTables_MatchCorpus` needs a recording of that version: scenarios 10 and 11 are. Every comment cites the v2.5.2 file. Two existing citations name files that don't exist at v2.5.1 or v2.5.2 (`global_rate_limit_policy.go`, `local_rate_limit_policy.go`; the files are `*_plugin.go`); they are corrected.

### 4.5 Tests

- `TestPolicyTable_CoversCorpus` loses its scenario-11 exclusions (R8).
- A table test in `pkg/adapter/kgateway` composes scenario 11 and asserts, per route, the exact set of `(record field, slot name)` links from §2, literal values (R1, R2, R6). `route-compression-multi` expects two links; `route-rbac` one; routes without per-route RBAC config none for RBAC.
- Negative cases on hand-built snapshots: a `jwt` record with an `envoy.filters.http.oauth2/jwt/...` `jwt_authn` slot gets no link (R4); a `dynamic_modules/other` instance with `filter_name` `http-acl`, and `dynamic_modules/http-acl` with another module, get no `httpACL` link (R3); two ext_authz slots with per-route config still give no `extAuth` link (R6 boundary).
- `envoy.filters.http.oauth2/demo/oauth2-test` claims `GatewayExtension demo/oauth2-test` (R5).
- Goldens: `go test ./cmd/krp -update`; the diff must touch only scenario 11 (R9).

## 5. Out of scope

- The oauth2 JWT slot, the `*_enabled` helpers, and the disable paths of `basicAuth`/`apiKeyAuth`, until a dump shows them (§2).
- `TrafficPolicy` fields that configure route fields rather than filters (`retry`, `timeouts`, `urlRewrite`, `requestMirror`, `autoHostRewrite`, `statPrefix`, `tracing`, `internalRedirect`, `httpUpgrade`): they have no filter slot to link.
- Listener-scoped links for default-on slots (RBAC on routes without per-route config): Phase 9 §5 rule 7, unchanged.

## 6. Risks

| Risk | Mitigation |
|---|---|
| A consumer assumes one link per record (R6). | Listener-level records already give several links per record across routes; R6 adds several on one route. Named in the release notes and the kgwctl/Snellius notice. |
| kgateway changes a filter name or the merge key in a later minor. | R7 citations, `TestPolicyTable_CoversCorpus`, `TestVersionTables_MatchCorpus`; the standing "new kgateway minor" roadmap item re-records. |
| Name checks for `jwt` and `httpACL` miss a kgateway name variant. | They fail closed: no link, the record stays in `policies:` as today. |
| The scenario's test material looks real. | Public JWKS from a discarded key, `test-only` secret values, `example.com` hosts; Envoy redacts secrets in the dump. |

## 7. Release

Additive: more `FilterLink` claims, no API change. Patch or minor at the owner's choice; proposed minor `v0.9.0`, because the kgateway module's output changes for these fields. Notice to kgwctl and Snellius after release, per the program protocol.
