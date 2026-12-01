# ecds-mixed

Listener `mixed`: a network RBAC filter from ECDS, then an inline HCM whose Lua filter `ecds.found` comes from ECDS and has an entry. Envoy writes two `EcdsConfigDump` sections. The parser does not count network subscriptions, so it cannot tell which section is HTTP and leaves `ecds.found` unresolved, with a warning (phase 11 finding F1). No hand-built counterpart.
