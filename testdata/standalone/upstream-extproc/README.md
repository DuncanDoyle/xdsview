# upstream-extproc

Listener `listener~8080` (LDS) with an ext_proc filter and a router whose `upstream_http_filters` are upstream ext_proc and the codec; route config `listener~8080` from a file (RDS), where one route disables ext_proc per route. Names follow kgateway's, but no control plane is involved.

Hand-built counterpart: `fixtures/upstream-extproc`.
