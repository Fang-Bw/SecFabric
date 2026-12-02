# demo-intel

SFP package version: `1.0.3`.

Apache-2.0 authored simulator package. Start with `secfabric mock intel --listen 127.0.0.1:0 --seed 42`. Supply the generated credential and URL when adding a device.

Data is deterministic per seed and UTC hour; only reserved external addresses and `.example` domains are used. Authentication: apikey. Pagination: cursor.

Run `secfabric pkg test packages/demo/demo-intel` for normalization and input translation fixtures. These fixtures use obvious fake credentials.
