# ThreatBook claudsandbox-v3

Independent Apache-2.0 implementation based on `octobus@fe5f59b:services/threatbook__claudsandbox_v3`. No reference source or fixture text is vendored.

UploadFile is retained as hidden, fail-closed inventory only: SFP v1 cannot encode multipart file bodies. Its input is unsatisfiable and no upload is issued. GetFileReport and GetMultiEnginesReport are functional.

`sandbox_type` is optional for the connector and file-report dataset. Without a nonempty configured or input value, the query omits that parameter. A nonempty operation/capability input overrides the configured environment; otherwise the configured value is used. Explicit values must name a vendor-supported environment, such as `ubuntu_1704_x64` or `centos_7_x64`. These rules follow [CN-TB-FILE](https://x.threatbook.com/apiDocs/file/report).

Configure `base_url`, TLS verification, and secret `api_key`. The independent mock requires the credential supplied by its host. IOC lookups use `ioc_value eq` pushdown; inventory datasets only declare supported filters. State datasets use collection time (`event_time: now`).

Run `bin/secfabric pkg validate packages/apt-sandbox/threatbook-claudsandbox-v3` and `bin/secfabric pkg test packages/apt-sandbox/threatbook-claudsandbox-v3`. Parity fixtures cover every mapped operation; `tests/parity/report.json` records real runtime comparison, including any output projection differences. No real vendor device was contacted.

## Unbound and unavailable methods

| Method | Disposition |
|---|---|
| UploadFile | Hidden: unsupported multipart transport. |

## Verification

`octobus-impl`: The package level is retained because this correction reviewed only the file-report operation. Its parameters, summary mapping, dataset, interface classification and capability binding now use `vendor-docs` evidence from CN-TB-FILE. Other operations retain their original evidence. The historical reference report RPCs failed protobuf Value serialization; no runtime equivalence or real-device verification is claimed.
