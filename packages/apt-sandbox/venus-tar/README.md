# Venus TAR

This native package retains all 12 RPC descriptors from
`octobus@fe5f59b:services/venus__tar`, with all 12 interfaces confirmed.
Only protocol facts were extracted from the reference implementation, tests and
mock. The package and mock are independently authored; no source or protobuf
files from the reference are included. The recorded gateway evidence grade is `octobus-request`: mapped requests match, while RPC string wrappers differ from native outputs.

Configure `base_url`, `username`, encrypted `password`, and the operator-supplied
`check_code`. Authentication first fetches `/tar/user/checkCode` for its context
key, then submits the login form and retains the returned bearer token and
session cookie. It does not infer the challenge answer from image bytes. TLS
verification defaults to true. This package uses the evidenced `/tar` prefix;
custom prefixes and pre-issued token/cookie shortcuts are not exposed.

| Mapping | Evidence and limit |
| --- | --- |
| `assets` | Current `asset/host` rows from `records[].assetName`; maps `host_name` and preserves the raw record. `event_time` is the collection time (D32). |
| `device.health` | Authenticated current-user read; returns successful connection state without exposing the login token. |
| `x-venus.alarms.total.read` | The scalar alarm total as `count`; no occurrence time or individual alerts are invented. |

The asset endpoint is a single requested page. The source proves the response
`records`/`total` envelope, but not a page-size/next-page contract. Consequently
this package does not claim exhaustive asset inventory; `total` remains visible
on raw operation results and `body` can carry vendor-specific query input.

The complete matrix is `interfaces.yaml`. Session-only `Login` and `HealthCheck`
are hidden and implemented through connector authentication. Generic `Request`
is hidden to prevent arbitrary dispatch from bypassing hidden endpoints or the
mutation pipeline. `Logout` is a raw mutation despite its HTTP GET verb, because
it invalidates authentication state. No write capability is bound. Remaining
dashboard, event-log, asset-detail and PCAP queries are raw. In particular,
`ListEventLogs` proves an event name but no occurrence-time field, so it is not
misrepresented as a timestamped alert dataset.

The 15 offline cases include complete golden asset rows, empty records, alarm
counts and every RPC descriptor. Generated request-shape cases carry the
`generated` tag. Go tests in the IPS fixture directory run the real executor
against this independent TAR mock and check the challenge/login sequence,
invalid credentials, asset mapping and D32 time. The simulator uses generated
asset names and contains no story IP/domain targets.

All three mapped operations have independently authored parity fixtures.
Reference output wraps vendor JSON in a string plus request ID; the SFP result
retains parsed vendor JSON. This difference is left visible for the real gateway
run. No vendor/live-device calls or new dependencies were required.

```sh
secfabric pkg test packages/apt-sandbox/venus-tar
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/ids-ips/venus/ips-v6079
```

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## M1 mock coverage / M1 模拟覆盖


`device.health` now supplies every required standard output field. Unknown firmware remains an empty string; `raw` uses the existing operation projection (the Tianqing login projection contains only the authenticated flag). No firmware value or additional device field is inferred.

健康输出补齐标准必填字段；未知版本使用空字符串，不编造固件。天清登录只暴露原有脱敏认证标记。
