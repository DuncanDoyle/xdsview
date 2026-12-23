Cross-model: YES (author: anthropic/claude-opus-5-5, reviewer: openai/gpt-6.3-astra, command: codex via run-reviewer.sh; status ok)
Scope: release v0.10.0, fix for release finding 1
Dimensions: correctness, architecture
Diff: f13c9c7..ca2650c
Timing: on time

The text is verbatim; the Triage section is the author's.

## Review verdict

**One P2 finding.** The original P1 is resolved for RBAC verbs and resources. The README still describes the namespace too narrowly for `--deployment`.

### P2 — correctness — `README.md:164`

**Evidence:** The README scopes all mandatory permissions to the “Gateway namespace.” However, `cmd/krp/main.go:259–261` passes the selected `--namespace` independently to either source. Deployment mode gets the Deployment and lists its pods in that namespace (`portforward.go:331,338`), then opens the port-forward there (`portforward.go:141–145`).

**Why:** Deployment mode requires no Gateway object. An administrator following the README could grant permissions in the wrong namespace.

Suggested wording:

> RBAC in the selected namespace (`-n` / `--namespace`): `list pods` and `create pods/portforward`, plus `get deployments.apps` for `--deployment`.

## Client-go permission trace

| Operation | Source | `--gateway` | `--deployment` |
|---|---|---|---|
| Get named Deployment | `portforward.go:331` | — | `get deployments.apps` |
| List matching pods | `portforward.go:310,338` | `list pods` | `list pods` |
| Open SPDY port-forward | `portforward.go:141–145,279–284` | `create pods/portforward` | `create pods/portforward` |
| List HTTPRoutes cluster-wide | `httproutes.go:14,36` | Optional | Optional |

The port-forward URL builder and actual SPDY upgrade both use POST, confirming `create pods/portforward`. Pod readiness is evaluated locally from the list response. Neither mode needs `get pods`, `get gateways`, or additional discovery permissions.

The HTTPRoute listing uses `NamespaceAll`. Both live modes attempt it unless `--route` is supplied. Failure produces a warning and processing continues (`cmd/krp/main.go:294–304`). README line 165 correctly describes its optional scope.

## Error hints

- **`portforward.go:323` — correct.** Both required Gateway-mode permissions are present.
- **`portforward.go:351` — correct.** All three required Deployment-mode permissions are present. `get deployments` is equivalent here to the README's more explicit `get deployments.apps`.

Both hints use the actual selected namespace. Neither needs to mention optional HTTPRoute access.

## Architecture

No architecture findings. The change introduces no logical identifiers, version bumps, new resource kinds, or client behavior. The program's P-011 and P-012 guidelines raise no additional issue for this diff.

I reviewed `ca2650c` against the local `kgateway-tooling` checkout's `origin/main:program.md` because direct GitHub access was unavailable. I relied on the author's supplied test results and did not run tests or modify files.
## Triage

| # | Rank | Dimension | Decision |
|---|---|---|---|
| 1 | P2 | correctness | accept. Verified: `cmd/krp/main.go:259-261` passes `--namespace` to both sources. Fixed in `efe2f96` with the suggested wording |
