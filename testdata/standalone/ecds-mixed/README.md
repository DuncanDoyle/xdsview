# ecds-mixed

Listener `mixed`: a network RBAC filter from ECDS, then an inline HCM whose Lua filter `ecds.found` comes from ECDS and has an entry. Envoy writes two `EcdsConfigDump` sections, HTTP first, then network. The parser counts the network subscription, maps both sections and gives `ecds.found` its entry (phase 11 finding F1, fixed in 11.1). No hand-built counterpart.
