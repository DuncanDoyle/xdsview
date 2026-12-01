# tcp-proxy

Two listeners from a file (LDS): `tcp_listener` has a TCP proxy chain and no HCM; `http_listener` has a network RBAC filter before its HCM.

Hand-built counterpart: `fixtures/tcp-proxy`.
