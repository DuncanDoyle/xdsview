# Hand-built dumps

These dumps hold input a stock Envoy can't produce, so they can't be recorded like the ones in `testdata/standalone/` (D-025). Each one says why:

| Dump | Why it is hand-built |
|---|---|
| `cluster-selectors` | `example.*` extension types Envoy doesn't register. |
| `matchers` | A custom matcher with an `example.*` type. |
| `route-actions` | `filter_action`, which Envoy doesn't implement, with an `example.*` type. |
| `coverage` | A route config Envoy would reject (`virtual_hosts: 1`). |
| `listener-list-unreadable` | A `dynamic_listeners` that is not a list, beside a broken static entry (Envoy writes lists). |

Config Envoy can produce belongs in `testdata/standalone/`.
