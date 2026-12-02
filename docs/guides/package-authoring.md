# Write your first device package

An SFP package describes a device API with YAML/JSON and bounded CEL expressions.
It contains no executable adapter code. This walkthrough adapts the complete
local firewall example, follows a read operation through its connector and
capability binding, then verifies the package offline and imports it.

Use a built binary from [quick start](quickstart.md). Commands below run from the
repository root. In an extracted release, use `./secfabric` instead of
`./bin/secfabric`; the archive also includes `packages/` and the generated catalog inventories.

## Start from a working package

```sh
sf_package_dir=$(mktemp -d "${TMPDIR:-/tmp}/secfabric-package.XXXXXX")
cp -R packages/demo/demo-firewall "$sf_package_dir/first-firewall"
python3 - "$sf_package_dir/first-firewall/package.yaml" <<'PY'
from pathlib import Path
import re
import sys
path = Path(sys.argv[1])
manifest = path.read_text().replace("name: demo-firewall", "name: first-firewall", 1)
path.write_text(re.sub(r"(?m)^  version: .*$", "  version: 1.0.0", manifest, count=1))
PY
```

The files are:

```text
first-firewall/
  package.yaml                  Identity, version, license and compatibility
  connector.yaml                Transport, credentials, authentication, templates
  operations/firewall.yaml      Vendor API calls and response mappings
  capabilities.yaml             Standard capability → operation steps
  tests/probe.yaml              Device health/version probe
  tests/cases/firewall.yaml      Ordered offline HTTP fixtures and assertions
```

`package.yaml` uses `apiVersion: secfabric.io/v1`, `kind: Package`, package name
`first-firewall`, and initial version `1.0.0`. Retain its Apache-2.0 attribution while
learning. Before distributing a real adapter, set truthful vendor/product,
maintainer, license and source metadata. Imported name/version pairs are immutable;
change the version when changing their contents.

## Version every content change

New packages start at `1.0.0`. Whenever an existing package's installed content
changes, increment its version before running `make catalog` (a compatible fix
normally increments the patch version). This includes README, tests, fixtures,
verification reports and catalog metadata, as well as executable definitions.
Update version references in examples and tests at the same time. Device firmware
versions in `productVersions` are separate from the SFP package version.

`make catalog` checks the tracked `packages/versions.lock` before writing the
catalog. Each JSON record contains `name`, `version` and `digest`. The digest is
the loader's SHA-256 over flattened installed files, exactly as used by directory
and archive imports: sorted relative file name, a NUL byte, then file contents.
The ZIP container's byte hash is not the package digest.

- Same name/version and changed digest: generation fails and preserves the lock
  and existing catalog. Increment the version; never rewrite or delete history
  to bypass the check.
- A new package or higher version appends a record. Existing versions remain.
- Removing a package removes it from the generated catalog but keeps its lock
  records; reusing a removed name/version with changed content still fails.
  An entirely empty catalog is rejected without erasing the lock.
- `make check` verifies the lock and archive against sources. The read-only
  `GOTOOLCHAIN=local go run ./tools/catalogbundle -check` command also checks drift.

Review and include the lock alongside package changes and generated catalogs.
After merging parallel batches, keep the union of historical records and rerun
`make catalog`; resolve conflicting content by publishing a higher version.
An installed name/version cannot be replaced: `SF_PACKAGE_CONFLICT` means the
author must publish a new version, which users can install before explicitly
switching existing devices to it.

## Describe the connector

The example's `connector.yaml` derives its device origin from configuration:

```yaml
transport: http
http:
  baseURL: '${config.base_url}'
  tlsVerify: '${default(config.tls_verify, true)}'
  timeout: 5s
  headers: { Accept: application/json }
  rateLimit: { rps: 100, burst: 100 }
  maxConcurrency: 4
  maxResponseBytes: 2MiB
```

The `credentials` JSON Schema describes the configuration form. Fields marked
`x-sf-secret: true`, such as `password`, are stored encrypted and accessed only
through `secret.password`. Non-secret fields use `config`, such as `base_url` and
`username`. Never place a real credential in package files.

The copied session authentication logs in at `/api/v1/login`, extracts
`resp.body.data.token`, applies it as the `SESSIONID` cookie, and recognizes both
HTTP 401 and an HTTP-200 body with `code: 401` as session expiry. The executor
coordinates concurrent logins and bounded re-login retries. Other supported
strategies are none, basic, bearer, apikey and sign; use the
[authentication specification](../spec/package-v1.md#authentication) for their exact shapes.

A reusable template maps the vendor's response envelope:

```yaml
templates:
  json_api:
    method: GET
    response:
      success: resp.status == 200 && resp.body.code == 0
      error: { code: 'string(resp.body.code)', message: resp.body.message }
      data: resp.body.data
```

`resp` is the raw HTTP response and exists in response/authentication mapping.
It is not the variable used by probe, offline or verification assertions.

## Encode request bodies and legacy authentication

For an optional API key, declare `request.optionalHeaders: [apiKey]` and render
the value with `headers: {apiKey: "${default(secret.api_key, '')}"}`. A declared
header whose value evaluates to empty string or null is omitted before signing.
Names are case-insensitive. Templates can declare `optionalHeaders` beside
`headers`; an operation inherits the list or replaces it, and `[]` clears it.
This also covers common connector headers; it does not suppress authentication
headers added later. Undeclared headers retain existing behavior, and whitespace,
false, and zero do not trigger omission. See the [header rules](../spec/package-v1.md#optional-request-headers).
Optional empty User-Agent and Accept-Encoding also suppress automatic transport
defaults for that request, without changing other operations.

Omit `request.encoding` for JSON, or choose `form`, `xml`, or `text`. Templates
can set `encoding` beside `method` and `body`; operations inherit it and can
explicitly return to JSON. Session login and preflight requests use the same
field. For example, a form RPC template can preserve ordered repeated values:

```yaml
templates:
  form_rpc:
    method: POST
    path: /rpc
    encoding: form
    body:
      Action: '${op.params.action}'
      Page: '${input.page}'
      Tag: [edge, 'a b']
```

With action `ListRules` and page `1`, the bytes are
`Action=ListRules&Page=1&Tag=edge&Tag=a+b`. Form keys are sorted, arrays become
repeated keys, nulls are omitted, and nested containers are rejected. If the
upstream expects a JSON string in a field, write `${jsonCompact(input.filter)}`.
For body pagination, declare `pagination.in: body` and explicitly map the page
fields from `input`. Numeric identifiers outside the exact JSON number range
should remain strings.

An XML body uses literal markup and escapes interpolated values:

```yaml
request:
  method: POST
  path: /query
  encoding: xml
  headers: {Content-Type: application/yang-data+xml}
  body: '<query name="${input.name}"><limit>${input.limit}</limit></query>'
```

`input.name: 'a&b'` becomes `name="a&amp;b"`. Do not pre-escape input, interpolate
raw markup, or use a whole-body `$expr` for XML; even a complete `${input.xml}`
string is escaped. `text` sends a UTF-8 string directly. Explicit Content-Type
headers override encoding defaults. Multipart and raw binary uploads are not
supported: never declare a callable operation for them. Omit them or keep a
`class: hidden` placeholder, and list each native method (source reference +
reason) in the README's unsupported-methods table.

The following synthetic session demonstrates AES-CBC form authentication. Adapt
only to an observed upstream contract; declare `aes_key` and `password` as
`x-sf-secret: true` credential fields and never supply their values in the package.

```yaml
auth:
  type: session
  session:
    before:
      - method: GET
        path: /auth/challenge
        extract: {iv: 'base64Decode(resp.body.iv)'}
    login:
      method: POST
      path: /auth/login
      encoding: form
      body:
        username: '${config.username}'
        password: "${aesCBCEncryptBase64(secret.aes_key, auth.iv, secret.password, 'pkcs7')}"
      extract: {token: resp.body.token}
    apply:
      headers: {Authorization: 'Bearer ${auth.token}'}
    reloginWhen: resp.status == 401
```

AES key and IV arguments must directly reference `secret` or `auth` fields.
They must contain 16/24/32 and 16 bytes respectively, with no implicit decoding.
Plaintext is capped at 64 KiB; each call costs 10,000 CEL units. Omitting padding
selects `pkcs7`; `zero` pads only an incomplete block and leaves empty input
empty. `aesCBCEncryptHex` emits lowercase hex instead of base64. See the
[function rules](../spec/package-v1.md#functions-and-limits) for source restrictions
and golden vectors. For devices that require HMAC-MD5, use key-first
`hmacMD5Hex(secret.signing_key, request.bodyText)` or `hmacMD5Base64(...)` in
`sign.headers` (or `session.apply.sign.headers`). `request.bodyText` is always the
actual encoded body sent on that page, including form and XML bodies.

## Conditional session acquisition and rate limits

For one connector supporting both Basic and OAuth, `auth.session.skipIf` is an
authentication-stage CEL predicate (for example `config.auth_mode == 'basic'`).
When true, the executor skips every preflight and login request, provides empty
`auth` values and still evaluates `apply`; select a Basic header in that branch.
When false, the existing cached session and singleflight login behavior applies.
Gate `reloginWhen` on the OAuth mode too. Do not reference `auth.token` in the
Basic branch. Invalid predicates fail before an upstream request.

Idempotent operations retry HTTP 429 and server errors up to two times. A valid
`Retry-After` delay in seconds or HTTP-date sets the minimum wait; missing or
invalid values use exponential backoff. The connector HTTP timeout bounds each attempt and each retry wait; a shorter caller deadline also cancels them.
Non-idempotent requests and token acquisition are never transport-retried.

## Add an operation

The first entry in `operations/firewall.yaml` is a read-only vendor operation:

```yaml
operations:
  - id: system.info
    title: { en: System information, zh: 系统信息 }
    kind: readonly
    risk: L0
    idempotent: true
    input: { type: object }
    output: { type: object }
    request: { template: json_api, path: /api/v1/system/info }
```

For a real API, change the path and response mappings together and update the
fixtures. Keep request paths relative to the configured device origin. The
executor rejects attempts to escape that origin. Mark `idempotent: true` only
when retrying cannot duplicate a side effect. Raw mutation operations cannot be
invoked through the read-only direct-invocation API.

The example also includes paginated list/get/add/remove operations. Pagination
is executor-managed; do not implement it with loops or executable scripts.

## Bind a common capability

The matching binding in `capabilities.yaml` maps `device.health` onto that
operation and converts its output into the common contract:

```yaml
bindings:
  - capability: device.health
    steps:
      - { id: info, operation: system.info, input: {} }
    output:
      status: ok
      version: '${steps.info.data.version}'
      raw: '${steps.info.data}'
```

The standard dictionary supplies capability schemas. For vendor-only behavior,
use a definition named `x-<vendor>.*` in `capabilities.yaml`; its prefix must match
`metadata.vendor`, and conflicting schemas for the same capability are rejected.
The public OAPI exposes these complete schemas under its input-normalization
extension and output contracts. Input defaults run before capability validation;
see [the integration guide](oapi.md#capability-input-validation) for the distinction
between a raw HTTP request and normalized capability input.

Writes need more than an operation. The copied `network.block_ip` binding takes
a snapshot, checks for an existing address, conditionally adds it, verifies
`result.data.exists`, and declares a compensating remove step. Its rollback
skips removal when the address already existed. This preserves prior state rather
than blindly undoing an operation owned by someone else.

Device mutations default to L2. Verification and rollback can qualify a binding for L1,
but platform guardrails still decide the actual risk. Every custom write input
must annotate its target fields with `x-sf-target` (`ip`, `cidr`, `ip-or-cidr`,
`domain`, `host` or `opaque`). These annotations drive protected-target checks and
network-width policy; `opaque` targets force L2. See the
[target annotation rules](../spec/package-v1.md#target-annotations-and-network-width-d16).

## Bind collaboration capabilities

The built-in `ticket.*` mutations use `effect: collaboration`. Package authors
bind them normally and do not declare an effect themselves; custom capability
definitions cannot opt into this exemption. They need no `x-sf-target` and have
no TTL. Reasons, rate limits, batch limits, idempotency, audit and notifications
still apply. They default to L1, including explicitly irreversible comments.
See [D37](../spec/package-v1.md#collaboration-effects-d37).

`incident` is a state data kind. Map `event_time: now` and vendor timestamps to
`created_time`, `updated_time` and `resolved_time`. Declare vendor-time filter
pushdown on those fields; do not use the event-time window to exclude current
tickets. Retain unknown status and priority values in `status_raw` and
`priority_raw` without inventing standard enum values.

## Write offline cases

Cases describe exact HTTP expectations with obviously fake credentials. The
copied `system info` case first expects a login and then an authenticated GET.
A shortened standalone example is:

```yaml
cases:
  - name: system info
    operation: system.info
    config: { base_url: 'http://mock', username: demo }
    secret: { password: fake-demo-password }
    input: {}
    mock:
      - match:
          method: POST
          path: /api/v1/login
          bodyJSON: { username: demo, password: fake-demo-password }
        respond: { status: 200, body: { code: 0, data: { token: fake-session } } }
      - match:
          method: GET
          path: /api/v1/system/info
          cookies: { SESSIONID: fake-session }
        respond: { status: 200, body: { code: 0, data: { version: 1.0.0-demo } } }
    expect: { success: true, assert: "result.data.version == '1.0.0-demo'" }
```

Use `result` for mapped operation results in assertions, probes and verification.
Capability steps use `cap` for capability input and `steps` for previous results.
`secret` is forbidden in output mappings. CEL is validated with stage-specific
variables and a bounded cost; an unknown stage variable fails validation.

The runner starts an isolated local mock and forces the device transport to it.
An unmatched request or unconsumed expected rule fails the case. Include negative
authentication, response errors, pagination, verification failure and rollback
cases as the adapter grows. Generated request-shape cases do not establish
business correctness and remain labeled `generated`.

## Validate, test, pack and import

```sh
./bin/secfabric pkg validate "$sf_package_dir/first-firewall"
./bin/secfabric pkg test "$sf_package_dir/first-firewall"
./bin/secfabric pkg pack "$sf_package_dir/first-firewall" \
  -o "$sf_package_dir/first-firewall.sfpkg"
./bin/secfabric pkg validate "$sf_package_dir/first-firewall.sfpkg"
```

The unchanged example with its renamed identity produces zero errors/warnings
and seven passing cases, including capability verification and rollback. Pack
refuses to overwrite an existing destination. Use `--json` for validation/test
reports or `--case 'system info'` to run one case.

Import through **Packages → Import**, or directly into your configured metadata
store:

```sh
./bin/secfabric pkg import "$sf_package_dir/first-firewall.sfpkg" \
  --config internal/app/restful/etc/secfabric.yaml
```

CLI import applies the configured metadata migrations and, by default, runs the
offline cases. It does not start the demo simulator or create a device. In the
console, create a device using the new package and its intended endpoint, then
run the connection probe and read-only queries. Validate firmware behavior and
recovery on a controlled real device before enabling mutations.

The tested demo package and simulator are a local learning environment. They are
not a compatibility claim for a vendor appliance. For the full format, limits and
error reference, use the [SFP specification](../spec/package-v1.md) and
[live capability dictionary endpoint](oapi.md#routes-and-contract).

## Maintain a converted package

Device packages use a single standard SFP directory. Keep the manifest, connector,
operations, datasets, capabilities and tests together; do not publish source
plugins, generated conversion reports or separate source/override layers.

The offline reference converter is a development tool. Supply a separately
extracted fixed reference archive and convert into a new directory. Review its
synthetic request tests, authentication and response mappings before incorporating
changes into an authored package. `--force` replaces the entire output directory
only after validation and offline tests pass. Keep reviewed edits in version
control and compare regenerated output in a separate temporary directory.

`convert flocks <archive-plugin-directory> -o <new-package-directory>` produces
only standard package files. Optional `--report <path>` writes statistics and
source coordinates outside the package, either outside the repository or under
`docs/conversion/`. New titles and credential hints are generated by secfabric;
reference UI prose and test payloads are not copied. Record interface evidence in
`sourceRef` and `sources`. The loader still accepts historical layered packages
for compatibility with already installed versions and old package archives.

Repository catalog entries add `catalog` to the manifest: category, vendor and
product identities/titles, tier, source evidence, verification, optional mock, and
tags. Existing SFP manifests without this section remain valid. Keep verification
claims grounded in evidence; an offline fixture is not vendor device certification.
Run `make catalog` after editing catalog packages to update the public inventories.

## 只读接口归类与迁移

仓库内目录包的 `interfaces.yaml` 为每个 `readonly` 操作提供一条归类；外部 SFP v1 包可省略此文件或只声明部分分类。文件受 `docs/spec/schemas/interfaces.schema.json` 约束，未知字段、重复操作、无效来源和不存在的目标会阻止导入。在同一份标准包中维护归类与人工确认结果；重新转换时在另一个目录生成并逐项复核。

```yaml
interfaces:
  - operation: events.list
    class: dataset
    target: security-events
    fieldSource: vendor-docs
    status: confirmed
    note: 已逐字段核对厂商响应定义。
  - operation: credential.get
    class: hidden
    fieldSource: vendor-docs
    status: confirmed
    note: 返回认证凭据，禁止作为查询操作暴露。
```

`class` 可选 `dataset`、`capability`、`device-status`、`config`、`metric`、`audit`、`raw`、`hidden`。能力类的 `target` 必须是本包实际绑定、且引用该操作的只读能力；`device-status` 的目标固定为 `device.status.read`。数据集类可以使用数据集 ID、种类或 `kind/subtype`，但必须对应实际引用该操作的数据集；`config`、`metric`、`audit` 分别对应 `config`、`metric`、`event/audit`。`raw` 和 `hidden` 不填写 `target`。

`fieldSource` 接受 `device`、`vendor-docs`、`octobus-parity`、`octobus-request`、`octobus-impl`、`flocks`、`first-party`、`none`。演示包与自有 mock 的字段契约使用 `first-party`；这表示我方定义接口，不表示真实设备或厂商验证。数据集与能力绑定可分别声明可选的 `fieldSource`，旧包省略时保持兼容；已有映射不能显式声明 `none`。`none` 仅表示没有字段来源，原始操作可保留，但应先取得证据再建立映射。不能把请求定义或静态转换当作运行验证。

```bash
./bin/secfabric pkg classify path/to/package
./bin/secfabric pkg classify path/to/package --suggest
./bin/secfabric pkg validate path/to/package --json
```

`classify` 输出 JSON：只读操作总数、各类数量、未归类列表、隐藏列表、归类覆盖率和人工确认覆盖率。`--suggest` 额外输出 `suggestions`，不修改文件；所有建议都保持 `status: suggested`。没有实现目标的数据操作仍建议为 `raw`，`note` 说明待确认的类别，避免引用不存在的数据集。可以将建议整理为 `interfaces: [...]`，核对后逐条改为 `confirmed`。不能把 100% 归类覆盖率解释为 100% 人工确认。

`hidden` 无论处于 `suggested` 还是 `confirmed`，都不会出现在可调用的原始操作列表，并在执行器认证、网络请求之前被拒绝。普通 API 和 OAPI 对其返回与不存在操作一致的 404；能力的步骤、快照、校验、回滚和数据集都不得引用隐藏操作。生成的敏感操作离线用例改为验证 `SF_OPERATION_NOT_FOUND`，不再向 mock 发送凭据接口请求。

`interfaces.yaml` 是 SFP v1 的可选扩展。外部包缺少清单或只归类部分只读操作时仍可校验、打包和导入；未归类操作保留为原始只读操作，导入结果与包详情的 `unclassifiedCount` 显示其数量。已安装的旧包可继续执行和查询，无需迁移或切换版本。已声明的分类仍接受完整 schema、引用与 hidden 校验。仓库内目录包必须完整归类，由 `make catalog` 和自动化测试强制检查。原 `cloud_config` 数据集必须迁移到 `config`，加载器返回明确的种类迁移错误。



## 数据种类与只读状态能力（R11b）

设备运行状态绑定 `device.status.read`，输出 `cpu` / `memory` / `disk`（百分比）、`sessions`、`uptime`（秒）、`version`、`license`、`ha` 和 `interfaces[]`。只映射设备实际提供的字段；这与用于连通性探测的 `device.health` 不同。内置 schema 中的 `x-sf-title` 与 `x-sf-order` 提供双语字段名和显示顺序。

响应状态使用 `allowlist.read`、`network.address_group.read`、`network.policy.read`、`waf.site.read`、`waf.rule.read`、`host.isolation.read`；返回包含 `items` 的对象，每项保留 `raw`。输入查询条件与输出字段见能力字典，演示防火墙展示前三项的绑定和实际响应。

配置使用 `kind: config`，子类支持 `route`、`dns`、`interface`、`vpn`、`object`、`log_forward`、`ntp`、`ha`。`attributes` 保留结构化配置，`event_time` 使用采集或修改时间。旧预留种类 `cloud_config` 已移除，验证时明确要求迁移到 `config`。指标使用 `kind: metric`，包括 `metric_name`、维度、数值、单位和窗口时间；`event_time` 等于 `window_end`。设备管理审计使用 `kind: event`、`data_types: [audit]`，保留操作人、IP、动作、对象、结果和详情。

`packages/demo/demo-firewall/datasets.yaml` 提供路由、对象、日志外发、Top 源 IP、流量趋势和管理员审计样例；对应的 `tests/cases/datasets.yaml` 展示时间下推及归一化黄金用例。字段与默认列的完整定义见 [数据字典](../spec/data-kinds-v1.md)。

## 注册与运行 mock（R11b）

厂商处理器放到 `internal/mock/vendors/<category>/<package>/`，实现 `http.Handler`，由宿主控制监听地址与生命周期。复用 `internal/mock/protocol` 的认证、分页和 JSON 错误工具；共用虚拟环境由 `internal/mock/vendors/demo/datasources.World(seed)` 提供，不依赖请求顺序或当前时间。

在 `internal/mock/registry.go` 的 `entries` 添加一项 `registration`：`Definition.ID` 必须等于包的 `catalog.mock`，`build` 将 `mock.Options` 转成处理器。元数据的 `Auth`、`Pagination`、`Capabilities`、`Datasets` 描述实际覆盖范围，`make catalog` 会生成 mock 清单。注册表接受任意分类路径，不要求 `demo/` 前缀。

公共认证工具覆盖 API key 请求头 / 查询参数、Basic、登录 token、cookie 会话、HMAC 和 JSON-RPC token。`protocol.Auth` 验证认证，`Login` 验证受长度限制的登录 JSON；端点自行决定响应结构和会话生命周期。`protocol.Signature` 对指定载荷计算 HMAC-SHA256，示例 NDR 使用路径和原始查询串。JSON-RPC 使用正文 `auth` 字段且认证后恢复正文。分页工具覆盖 `page/size`、`offset/limit`、`cursor`、`search_after`，返回经过边界保护的起止位置、总数和后续位置；厂商处理器负责响应字段名。

```bash
./bin/secfabric mock demo/demo-firewall --listen 127.0.0.1:0 --seed 42
./bin/secfabric mock demo/demo-hids --fault rate-limit
```

命令仅监听 loopback，打印随机端口及一次性演示凭据，Ctrl+C 会关闭服务。故障模式为 `none`、`error`（HTTP 503）、`rate-limit`（HTTP 429 与 Retry-After）、`delay`（可取消的 2 秒延迟）、`disconnect`（断开连接）。同一服务可用 `SetFault` 切换故障，全部注册项共享这些模式。旧 `hids` / `edr` 等命令参数仍可作为 demo ID 的别名。

测试优先覆盖认证拒绝、分页连续性、同种子确定性、时间半开区间以及故障取消；再通过真实 SFP 执行器跑包的操作、能力和数据集用例。不要通过 mock 直接绕过执行器测试映射逻辑。



### OctoBus parity 用例

参见 [本地 parity 工具说明](../../tools/octobus-parity/README.md)。在包的 `tests/parity/*.json` 中独立编写用例，包含 `reference`（服务、Connect 方法、输入及假凭据）、`sfp`（操作与等价输入）、`upstream`（确定性响应路由）、`masks`（带原因的标量 JSON Pointer）；事实出处用 `octobus@<commit>:services/<service>#<Method>`。

设置 `OCTOBUS_REFERENCE` 指向只读参考检出，并按本机规则设置 Go 1.24 与 `/tmp/secfabric-*` 的 `TMPDIR`。若参考服务需要更高版本 Go，设置 `OCTOBUS_GO` / `OCTOBUS_GOROOT` 为获准的参考专用编译器及其匹配目录；仅参考副本构建使用它们，secfabric 执行器仍使用 Go 1.24。参考运行所需 Node/npm 与 `protoc` 放入 `PATH`，缺失工具只安装到获准临时目录或缓存，不全局安装。运行：

```sh
GOTOOLCHAIN=local go run ./tools/octobus-parity -logs .cache/parity \
  packages/waf/chaitin-safeline-v1-0-0 \
  packages/firewall/sangfor-af-v8-0-85
```

macOS 参考网关、CLI 及后代进程强制经系统 `sandbox-exec` 隔离；其他平台尚未实现等价隔离时直接报错，不启动参考进程。策略使用带 IP 过滤的总拒绝规则，允许 macOS `localhost` 匹配的本机地址，再分别拒绝固定的 8080–8083；该匹配器也包含本机网卡地址，因此不是“只允许回环地址”。用例和环境变量不能关闭隔离或移除受保护端口。运行前单独准备依赖缓存，运行期强制 npm/Go 离线并清除代理变量，缓存缺失时失败。

准备阶段使用 `GOTOOLCHAIN=local GOFLAGS=-p=2 go run ./tools/octobus-parity -prepare-deps -npm-cache "$TMPDIR/npm-cache" <包目录...>`，再给比对命令传同一个 `-npm-cache`。只下载 fixture 的 `reference.runtimeDependencies` 固定版本及其 npm 依赖，禁用安装脚本。临时副本可把已有 registry 范围固定到声明版本，不能覆盖不同的精确版本；`workspace:` 依赖改为副本内的本地路径（install-links 确保安装成实体目录），适用的工作区运行/开发依赖也使用 fixture 固定版本，忽略带旧 registry URL 的 lockfile，安装及 build 脚本仍受离线沙箱约束。npm 不自动选择 peer 版本（legacy-peer-deps），需要的 peer 也必须显式固定并准备；缺失或不兼容依赖仍会导致构建/运行失败。目录外的相对 JavaScript 模块保留布局复制到临时 bundle，拒绝逃逸、软链接和缺失文件。on-demand 服务不发出 `instance stop`。

自定义地址字段用 `reference.endpointBindings` 声明，例如 `{"waf_base_url":"url","indexerEndpoint":"hostport"}`，只改写声明字段；`host` 形式只提供主机名。空对象关闭旧字段推断，未提供该属性则兼容旧 fixture；不能与 `endpointFormat` 混用。硬编码外部地址无法通过配置替换时保持 unavailable，不解除沙箱。

参考 RPC 输入经导入的 descriptor 按 proto3 JSON 编码：普通字段 null 视为未设置，缺省值省略，64 位整数保持精度，`google.protobuf.Value` 的 null 保留；未知字段与类型不匹配在调用前失败。该处理不能修复参考响应里的无效 Value oneof，必须保留真实错误。后续输入可用 `{"$setup":"/0/sessionToken"}` 引用本用例先前 setup 输出；使用 JSON Pointer，拒绝不存在的值、未来步骤、通配符和错误转义。动态值仅在内存中代入，比较后从观察值及日志脱敏，不改写用例标识或判定。完整 Answer 示例见工具说明。

R13g 复核发现旧策略的端口排除不生效，已修正策略并增加自建随机端口 P/Q 的真实子进程及后代进程对照测试，覆盖 P 经回环、localhost 名称、本机网卡地址均被拒、Q 可达。端口排除机制必须用自建监听器验证；不得连接或探测 8080–8083，也不得使用真实厂商地址做预检。详见工具说明中的隔离测试。

工具只在 `$TMPDIR/secfabric-octobus-*` 副本构建和运行参考网关，连接随机回环端口，完成后停止自己创建的进程并删除副本。同一记录型上游依次接收参考 Connect RPC 和 SFP 执行器请求；完整比较 method/path/query/语义头/body，以及参考完整 JSON 输出与 SFP `Result.Data`。掩码不能隐藏缺失字段、类型变化或整个容器。`tests/parity/report.json` 保存真实结论；非零退出可表示差异、执行错误或 blocked。禁止把自有 Connect 测试服务器通过或单侧夹具通过写成 OctoBus 等价通过，也不自动提升 catalog 验证级别。

R11b 复核已使用参考专用 Go 1.26.2 构建网关，真实运行雷池 4 个与 AF 3 个用例。修正雷池成员增删的数值 `id` / `targets` 请求体后，七例仍有完整报告记录的头字段、默认值或响应结构差异；两包保持 `flocks`，没有等价通过声明。Sangfor 参考是 8.0.35R1，当前对照包为 8.0.85；创建请求包装与分页等差异须补充目标固件证据，不直接改写 8.0.85 协议。报告分别记录两套 Go 版本、参考检出前后摘要及用例限制。所有用例与响应由本项目独立编写，参考代码、proto、SDK 和依赖均不进入本仓库。


### Catalog presentation and compressed embedding

Catalog cards use the localized `catalog.vendor.title`, `catalog.product.title`, and
`metadata.productVersions`; `metadata.version` identifies the immutable SFP release.
Keep firmware/API versions precise so users can distinguish adapters for the same
product. A content change requires a new package version. Source and verification
are separate evidence labels; do not raise verification from offline tests alone.

`make catalog` deterministically builds `packages/catalog.zip`, then regenerates
`packages/catalog.json` and `docs/catalog/*`. The archive contains standard
package files and expands each requested package in memory. Historical package
names remain recognized through the catalog's explicit predecessor mapping.
Installation uses the regular validated import pipeline.
Run `GOTOOLCHAIN=local go run ./tools/catalogbundle -check` to check archive
drift and `GOTOOLCHAIN=local go test ./packages` for flattened-content equivalence
and the package-count budget described below.


## Independent batches and scaffolding (R13d)

Run from the repository root:

```sh
./bin/secfabric pkg scaffold --category hids --vendor example --product agent --version 5.1 --octobus example__agent
```

`--version` names the product version; the new package starts at version `0.1.0`.
The command creates empty interfaces, operations, datasets, capabilities and offline
case templates, a parity fixture, README, vendor mock stub and a dedicated
`internal/mock/registry_<category>_<package>.go` calling `Register` in `init()`.
It refuses existing destinations and symlink parents. Templates are deliberately
unverified (`none`), and need implementation before validation and catalog inclusion.
`--octobus` writes only a `octobus@<commit>:services/<service>#` prefix and comparison
configuration; it never opens a reference checkout or copies its content.

Follow [the parallel contract](../rounds/parallel-contract.md): own a category/vendor
batch in an isolated worktree, add only its packages/mocks/cases/reports/README and
batch Playwright config, and register through its own file. Propose shared dictionary,
framework or SFP changes in the report. Do not edit shared registration lists or
other batches. The integrator regenerates `make catalog` after merging. Use random
ports and isolated `TMPDIR`, limit concurrent batch Go builds with `GOFLAGS=-p=2`,
and leave performance benchmarking to the integrator.

## Dataset time, configuration and deadlines (D32)

The dictionary exposes `time_semantics`. Event kinds (`alert`, `event`, `metric`)
retain occurrence-time windows. State kinds (`asset`, `vulnerability`, `risk`,
`baseline`, `config`, `intel`) must map `event_time: now`, use `time.field: event_time`,
and omit time-window pushdown. Map vendor discovery/update facts into `first_seen`,
`last_seen`, and `updated_time`; leave unavailable values null instead of inventing
vendor timestamps. State queries collect current inventory even when a saved query
contains an old event window. Explicit field filters still apply. The console shows
“Current state (collection time)” and offers first/last-seen range filters.

```yaml
datasets:
  - id: baseline-results
    kind: baseline
    operation: baseline.results
    requiresConfig: [baseline_task_id]
    time: {field: event_time}
    limits: {maxRows: 5000, timeout: 25s}
    map:
      event_time: now
      data_type: "''"
      first_seen: "default(r.created_at, null)"
```

`requiresConfig` lists existing non-secret connector fields. Missing/blank values
produce `unconfigured` and a list of field names before any dataset HTTP call.
`limits.timeout` is a positive Go duration; runtime caps it at the total search
timeout and the caller's remaining deadline. Without it, the deployment's default
per-source timeout applies. The connector's HTTP timeout remains a separate ceiling.
The executor waits for device rate tokens within the call deadline and retains the
configured rate and device concurrency limits.

HTTP 401/403 produce `SF_UPSTREAM_FORBIDDEN`, 404 produces
`SF_UPSTREAM_NOT_FOUND` (`unsupported`), and 5xx produces
`SF_UPSTREAM_UNAVAILABLE`. Search source states distinguish timeouts and failures.
`unconfigured` and `unsupported` do not make a search partial; real failures,
normalization errors and truncation still do. Never include upstream bodies or
credentials in these diagnostics.

## Request verification and catalog budgets (D31)

`octobus-parity` requires full semantic equality for every mapped operation.
`octobus-request` permits recorded output differences only: every mapped operation's
complete ordered request sequence must match, including setup, login, pagination,
verify and rollback operations. Signature normalization requires independently
validated proofs. Parity `sfp.setup` can list `{operation, input}` calls before the
main operation; the comparison retains their requests in order. Missing cases,
reference errors or invalid signatures cannot earn request verification.

```sh
GOTOOLCHAIN=local go run ./tools/octobus-parity --reassess packages/<category>/<package>
make catalog
```

Reassessment uses existing local reports without contacting the reference and
records `requestEqual`, `allMappedRequestsEqual` and the computed verification.
It preserves each output difference and does not turn a failed full-output parity
report green. `vendor-docs` and live evidence remain independent of this level.

Catalog ZIP total bytes must not exceed **40 KiB × package count + 64 KiB**.
Each package's compressed file payloads must stay within **128 KiB**. The total
includes ZIP metadata; per-package payload excludes it. Generation and tests enforce
both limits. Any future adjustment requires an explicit report, not a silent bump.

## Demo device opt-in

A registered mock is available to the mock CLI without joining `demo --vendors`.
Opt in from your batch's own `internal/mock/registry_<batch>.go` by supplying a
`DemoDeviceSpec` on its `Definition`. The catalog package must have tier `optional`
and its `mock` must match the registered ID. Do not edit the central registry or
use a catalog tag to exclude a package from the demo.

```go
Register(Definition{
    ID: "intel/example-intel",
    Demo: &DemoDeviceSpec{
        Name: func(p *pkgspec.Package) string {
            return p.Metadata.DisplayName["en"] + " (mock)"
        },
        Credentials: func(p *pkgspec.Package, address, credential string) (map[string]any, map[string]any) {
            return map[string]any{"base_url": address}, map[string]any{"api_key": credential}
        },
        Labels: map[string]string{"site": "example-intel-demo"},
        Probe: true,
    },
}, buildExampleMock)
```

Match the configuration and secret fields to your package schema and mock. The
framework supplies a fresh random credential for each simulator on each startup;
never embed real credentials. Builders must return fresh maps. Use the supplied
package to distinguish variants sharing the same mock. Stable, distinct names
preserve device IDs on restart. `secfabric.demo=true` and the catalog vendor label
are reserved for the framework; the default `site` is `vendor-demo`, and a spec
can choose its own scenario site. Existing response stories use a fixed known
fleet, so a new mock does not silently join an unrelated containment workflow.

Set `Probe: true` only when the declared read-only probe works with these values.
The generic vendor-demo tests automatically create every opted-in catalog device,
verify its labels and execute its probe when supported, on SQLite and PostgreSQL.
A package without a readable probe can explicitly declare `Probe: false`; this
neither executes a mutation as a probe nor claims that a probe succeeded. Omit
`Demo` entirely when no useful self-contained demonstration is available.

Do not edit shared tests to change global package, device, category or capability
counts. Keep new behavior in your batch tests and report framework blockers.
Run `make catalog` locally to verify package/version integrity; the merging owner
regenerates catalog JSON, ZIP and generated inventories after preserving the
union of all `versions.lock` history. Never resolve generated-file conflicts by
hand or replace a previously published digest.

Before parity runs, set `TMPDIR` to your isolated batch directory. The tool uses
`$TMPDIR/secfabric-octobus-*` and cleans it on success or failure. An unavailable
`TMPDIR` is an error; it does not fall back to a shared hardcoded location.

## Register catalog vendors and display names

`packages/vendors.yaml` is the publishing registry. Before adding a repository
package, register the canonical vendor ID, Chinese and English display titles,
group, positive rank, and local evidence coordinates in `sourceRefs`. Read pinned
reference metadata only to establish identity; write descriptions independently.
When the corporate identity is uncertain, keep the attested English identifier
and record the uncertainty in `identityNote` for review.

Copy the registered ID and titles exactly into `catalog.vendor`. `make catalog`
rejects an unregistered ID or conflicting title before updating the archive or
version lock. This check applies to repository publication; external imports and
previously installed packages do not need to appear in the registry.

- Domestic vendor titles use `中文（English）`, for example `奇安信（QiAnXin）`.
  Foreign vendors and open source projects use their official names, such as
  `Elastic` and `JumpServer`.
- Product titles contain the Chinese product name followed by its English name,
  without repeating the vendor or firmware version: `天眼 SkyEye`,
  `下一代防火墙 AF`, `堡垒机 JumpServer`. Use only the English name when no
  Chinese product name is established. `metadata.displayName` adds the known
  product version, such as `下一代防火墙 AF v8.0.85`.
- Keep product compatibility in `metadata.productVersions`; an unknown firmware
  version is not replaced by the SFP release version. The console omits unknown
  version placeholders from product headings and labels unknown versions as
  not specified; the API and manifest retain compatibility metadata. Package technical names, source coordinates and custom capability IDs
  remain independent of catalog naming.
- Groups appear in this order: `security` (安全厂商), `cloud` (云厂商),
  `open-source` (开源与通用数据源), `operations` (运维与流程（CMDB / ITSM）),
  `intelligence` (公共情报服务), and `demo` (内置演示). Within a group, lower vendor rank appears first, then vendor ID,
  product category and package ID. Ranks are maintained editorial priorities,
  not market-share claims. Separate cloud service brands may have their own
  identity; Huawei Cloud CCM/DNS/WAF use `huaweicloud`, while USG uses `huawei`.
- `packages/deferred.yaml` remains a planning backlog. Metadata-only registrations
  are excluded from the API, console and generated inventories. An implemented
  package with raw operations remains installable; migration status is not a catalog tag.

Metadata changes change the package digest: raise the patch version and retain
all previous `versions.lock` records. Run `make catalog` after changing manifests
or the registry; the API, UI and `docs/catalog/` use the same group order.
Dataset names come from the data-kind dictionary; capability names and read/write
kinds come from the package's declared bindings and capability definitions.

## Controlled catalog tags

`catalog.tags` is required when `catalog` is present and may be an empty array. Repository publication accepts only
IDs registered in `packages/tags.yaml`; `make catalog` rejects unknown or repeated
IDs before writing the archive or version lock. Each registry entry requires both
Chinese (`zh`) and English (`en`) display names. The catalog API retains `tags` as
IDs and supplies `tagTitles` from this registry; cards and details use these titles
for the selected language. These publication checks do not restrict historical
packages or external SFP imports.

| ID | 中文显示名 | English display name | Use when |
| --- | --- | --- | --- |
| `cloud-assets` | 云资产 | Cloud assets | The package inventories assets in cloud accounts. |
| `observability` | 可观测性 | Observability | The package queries monitoring metrics, logs or alerting systems. |
| `public-intelligence` | 公共威胁情报 | Public threat intelligence | The package queries publicly available security intelligence. |
| `demo` | 演示数据 | Demo data | The package uses first-party simulated data for demonstrations. |
| `cmdb` | CMDB | CMDB | Configuration item inventory and ownership. |
| `itsm` | ITSM / 工单 | ITSM / Tickets | Service management and ticket workflows. |

Before adding a tag, establish a user-facing distinction not already explained by
the vendor/product title, category, datasets or read/write capability list. Add its
ID and both titles to the registry and this table, then run `make catalog` and the
catalog tests. Do not use batch names, task lists, migration state, protocol or
credential details as tags. For example, `B2-netsec`, `S1-threatbook`, `需求清单`,
`deferred`, `native`, `json-rpc` and `preissued-session` are not allowed. Keep
protocol and authentication instructions in connector metadata and the README.
