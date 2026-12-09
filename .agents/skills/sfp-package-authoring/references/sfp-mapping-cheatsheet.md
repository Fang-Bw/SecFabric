# SFP 包映射规范与高频避坑速查

编写 `connector.yaml`、`operations/*.yaml`、`datasets.yaml`、`capabilities.yaml`、`interfaces.yaml` 与 `tests/cases/*.yaml` 时的精确约束速查。权威定义以仓库源码 `internal/datakind/dict/`、`internal/capability/dict/`、`docs/spec/package-v1.md` 为准。

---

## 1. 标准数据种类（10 个活跃 `datakind`）

公共字段（所有种类自动继承，`internal/datakind/dict/common.yaml`）：
`event_time`(TIME)、`kind`、`data_type`、`severity`(0信息/1低/2中/3高/4危急)、`source_device_id`、`source_device`、`source_vendor`、`source_product`、`host_ip`(IP)、`host_name`、`os_type`、`vendor_type`、`raw`。

| `kind` | 时间语义（D32） | 常见 `data_types` | 高频核心字段 |
|---|---|---|---|
| `alert` | `event`（可时间下推） | `malware`, `brute_force`, `webshell`, `c2`, `exploit`, `lateral_movement`, `privilege_escalation`, `suspicious_process`, `recon`, `data_exfiltration`, `other` | `alert_name`, `rule_name`, `src_ip`, `dst_ip`, `domain`, `pname`, `cmdline`, `description` |
| `event` | `event`（可时间下推） | `process_start`, `login`, `network_connection`, `dns`, `file`, `audit` | `audit` 专用：`operator`, `operator_ip`, `action`(`login`/`logout`/`config_change`/`policy_change`/`user_change`), `object`, `result`(`success`/`failure`), `detail` |
| `metric` | `event`（可时间下推） | 指标子类 | `metric_name`, `dimension`, `dimension_value`, `value`, `unit`, `window_start`, `window_end` |
| `asset` | `state`（`event_time: now`，禁时间下推） | `host`, `process`, `port`, `account`, `software` | `online`, `os_version`, `account_name`, `software_name`, `software_version`, `first_seen`, `last_seen` |
| `vulnerability` | `state`（`event_time: now`，禁时间下推） | `[]`（空数组，`data_type: "''"`） | `cve_id`, `cvss`, `vuln_name`, `fix_status`, `exploitable`, `software_name`, `software_version`, `fixed_version`, `description`, `first_seen`, `last_seen` |
| `baseline` | `state`（`event_time: now`，禁时间下推） | `[]`（空数组，`data_type: "''"`） | `check_item`, `standard`, `result`, `expected`, `actual`, `fix_status`, `description`, `first_seen`, `last_seen` |
| `risk` | `state`（`event_time: now`，禁时间下推） | `weak_password`, `exposure`, `misconfiguration`, `risky_account` | `risk_name`, `account_name`, `service`, `port`, `fix_status`, `description`, `first_seen`, `last_seen` |
| `intel` | `state`（`event_time: now`，禁时间下推） | `ip`, `domain`, `hash`, `url` | IOC 信誉、置信度、标签、来源 |
| `config` | `state`（`event_time: now`，禁时间下推） | `route`, `dns`, `interface`, `vpn`, `object`, `log_forward`, `ntp`, `ha` | `config_type`, `object_name`, `object_id`, `enabled`, `summary`, `attributes` |
| `incident` | `state`（`event_time: now`，禁时间下推） | 工单状态类 | 厂商时间映射至 `created_time`, `updated_time`, `resolved_time` |

---

## 2. 常用标准能力（`internal/capability/dict/`）

- **设备基础只读**：`device.health`（需返回 `status`, `version`, `raw`）、`device.status.read`（返回 `cpu`, `memory`, `disk`, `version`, `license`, `interfaces[]`, `raw`）
- **响应状态只读**：`blocklist.read`、`allowlist.read`、`network.address_group.read`、`network.policy.read`、`waf.site.read`、`waf.rule.read`、`host.isolation.read`
- **网络与主机写能力**：`network.block_ip`、`network.unblock_ip`、`network.address_group.add_member`、`network.address_group.remove_member`、`host.isolate`、`host.release`、`identity.session.kickout`
- **CMDB / ITSM 能力**：`asset.lookup`、`ticket.read`、`ticket.create`、`ticket.update`、`ticket.comment`、`ticket.close`

---

## 3. 高频踩坑与精确解法

### 坑 1：CEL 三元表达式与 `null` 混用报错
- **报错**：`found no matching overload for '_?_:_' applied to '(bool, string, null)'`（或 `(bool, google.protobuf.Timestamp, null)`）
- **原因**：`string(...)`、`timestamp(...)` 等函数有明确静态返回类型，直接和 `null` 放入 `? :` 会触发 CEL 类型检查失败。
- **解法**：将两个分支显式包裹 `dyn(...)`：
  ```cel
  has(steps.status.data.cert_endtime) && steps.status.data.cert_endtime != ''
    ? dyn(string(steps.status.data.cert_endtime))
    : dyn(null)
  ```

### 坑 2：数据集离线测试 `expect.rows` 失败
- **报错**：`normalized dataset rows do not match expect.rows`
- **原因**：`internal/pkgtest/datasets.go` 使用 `sameJSON(rows, c.Expect.Rows)` 做**全字段严格比对**（非子集匹配），且状态类数据集的 `event_time: now` 依赖运行时当前时间。
- **解法**：
  1. 在状态类数据集测试用例顶层添加 `"now": "2026-01-01T00:00:00Z"` 锁定测试时钟；
  2. `expect.rows` 必须完整列出该 dataset `map` 中声明的**每一个字段**及其精确类型/值（包括 `data_type: ""`、`severity`、`last_seen` 与 `x-<vendor>.*`）。

### 坑 3：两层嵌套响应或依赖前置 ID 的只读接口怎么做成数据集？
- **场景**：如漏扫系统需先调任务列表取最新 `task_id`，再按 `task_id` 拉取主机列表并展开嵌套的 `targets[].vuln_detail[]`。
- **解法**：在 `operations/*.yaml` 定义 `compose` 只读组合操作（见 `docs/spec/readonly-composition.md`）：
  - 用 `steps` 串行拉取前置接口与目标接口，配合 `skipIf` 支持“设备配置了固定 `task_id` 时跳过列表查询，未配置时自动拉最新已完成任务”；
  - 在 `compose.items` 中用 CEL 列表推导 + `.flatten()` 将多层嵌套数组拍平为单条记录，再交给 `datasets.yaml` 做标准映射。
  - 注意边界：`compose` 最多 16 步、禁止嵌套递归、每个子结果上限 5,000 条且不可截断。

### 坑 4：`interfaces.yaml` 校验不通过
对照 `internal/pkgspec/interfaces.go`：
- `device.status.read` 绑定的操作：`class: "device-status"`, `target: "device.status.read"`；
- `event/audit` 数据集引用的操作：`class: "audit"`, `target: "event/audit"`（**不要写 `class: "dataset"`**）；
- `config` / `metric` 数据集引用的操作：`class` 对应写 `"config"` / `"metric"`；
- 其他数据集：`class: "dataset"`, `target: "<dataset-id>"`；
- 未映射的普通只读操作：`class: "raw"`（**禁止填 `target`**）；
- 凭据/不支持的危险操作：`class: "hidden"`（**禁止填 `target`**，且不可被任何 dataset 或 binding 引用）。

### 坑 5：CEL 阶段变量隔离与脱敏红线
- `secret.*` 严禁出现在 `response`、`datasets.yaml` `map`、`capabilities.yaml` `output`、`verify.assert` 与 `probe` 中（编译期直接拦截）。
- `resp` 仅在 HTTP 响应映射与登录提取阶段可见；`verify.assert`、`probe.assert` 与离线用例 `expect.assert` 中必须使用 `result`（如 `result.data.version`）。
- 包内任何弱口令扫描结果禁止将明文口令字段映射进标准列或 `description`。
