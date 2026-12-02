# ThreatBook cloudapi-v3

Independent Apache-2.0 implementation based on `octobus@fe5f59b:services/threatbook__cloudapi_v3`. No reference source or fixture text is vendored.



Configure secret `api_key`; `base_url` defaults to `https://api.threatbook.cn` and can be overridden for an approved proxy or local mock. TLS verification defaults to enabled. The independent mock requires the credential supplied by its host.

IP lookups use `GET /v3/scene/ip_reputation`; `resource` accepts one IP or up to 100 comma-separated IPs. Domain lookups use `GET /v3/domain/query` and accept one domain. Both operations retain the vendor `data` map for capability output and expand its IOC keys into separate dataset records. `ioc_value` comes from that key, and `vendor_type` joins the documented `judgments` array with commas; an absent or empty array produces null. Records are sorted by IOC key for stable batch output. Dataset `ioc_value eq` filters push down a single IOC. State datasets use collection time (`event_time: now`).

Run `bin/secfabric pkg validate packages/intel/threatbook-cloudapi-v3` and `bin/secfabric pkg test packages/intel/threatbook-cloudapi-v3`. Offline cases cover official v3 paths, single and multiple IPs, a domain, absent judgments and upstream errors. The files under `tests/parity/` retain historical reference-runtime evidence; their old request paths do not describe the corrected v3 contract. No real vendor device was contacted.

## Unbound and unavailable methods

| Method | Disposition |
|---|---|
| None | All read methods have confirmed mappings. |

## Verification

`vendor-docs`: Both mapped operations, their query parameters and IOC-keyed response fields were checked against [CN-TB-IP](https://x.threatbook.com/apiDocs/ip/reputation) and [CN-TB-DOMAIN](https://x.threatbook.com/apiDocs/domain/query). The original reference paths and synthetic `resource`/`kind` fields were corrected in 0.1.3. This does not establish real-device verification.
