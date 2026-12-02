# Huawei DNS v2

Native SFP authored independently from interface facts at `octobus@fe5f59b:services/huawei__dns`. No upstream source, protobuf or fixtures are included.

4 HTTP operations; 2 current-state configuration datasets. All readonly interfaces are confirmed. Collection time is `event_time`; source dates remain in attributes.

Use `tests/smoke.json` for the matching local simulator. Fake credentials are test-only. Run `secfabric pkg validate` and `secfabric pkg test` on this directory.

The isolated reference run established `octobus-request`: all mapped request sequences match; response projection differences remain in `tests/parity/report.json`. A passing offline fixture does not establish vendor compatibility. Generic writes remain unbound when they can change routing, credentials, DNS, or protection. See the B5 gateway report for method and parameter limitations.

Zone and recordset configuration are current state. Generic record creation/deletion remains unbound because managed ownership and recovery policy are not established.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.

## R19 gateway signing / 网关签名

[SC-S19](https://support.huaweicloud.com/devg-apisign/api-sign-algorithm-001.html) applies to these API gateway requests independently of the service version. Signing normalizes path segments and query components using RFC 3986, then adds a trailing slash to the canonical URI. The transmitted path is unchanged. Fixed fake-key/time vectors cover both slash forms, empty bodies, Unicode, reserved characters and query encoding. No cloud API was contacted.

网关签名修复适用于本包；不会更改请求路径或据此宣称设备接口全面兼容。已核对的数据集字段标为 `vendor-docs`，包级验证仍保留原等级；其他字段与未核对操作保留原证据。

The files under `tests/parity` describe the historical reference run. Its exact-path signature is superseded by SC-S19; those reports are not evidence of current signature equality. `TestR19HuaweiCanonicalSignatures` and the strict local mocks validate the corrected algorithm.

Record-set field evidence uses the v2 alliance-region page SC-S22; regional support for the existing `zone_id` filter still requires deployment-specific review.
