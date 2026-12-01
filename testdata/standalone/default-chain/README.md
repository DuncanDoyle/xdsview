# default-chain

Listener `edge` (LDS) with a TLS chain `known` and a `default_filter_chain` named `fallback` with an HCM. The default chain keeps a `filter_chain_match` (`ignored.example.test`): Envoy accepts and dumps it but ignores it, and so must the parser.

Hand-built counterpart: `fixtures/default-chain`.
