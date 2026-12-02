# 腾讯云堡垒机

独立编写的 Apache-2.0 原生 SFP 包。依据 OctoBus fe5f59b 及下列官方手册的接口事实编写，未复制参考实现或手册文字。

## 范围与限制

- TC3 使用真实已发送字节签名；现有 parity 没有 TC3 重算规则，不屏蔽 Authorization 差异。
- `event-login` 仅采集 `Kind=1` 的字符终端（tui）会话；数据检索的开始、结束时间分别下推为 `StartTime`、`EndTime`。GUI、文件传输与数据库会话不包含在此数据集中，避免将非登录行为归入同一数据类型。
- 原始 `listsessions` 操作支持 `start_time` + `kind` 查询；`end_time` 可选。`kind` 的有效值为 `1`（tui）、`2`（gui）、`3`（file）、`4`（数据库）。传入 `id` 则仅按会话 ID 查询，请求省略时间和类型条件。旧 `filters` 输入没有 SearchSession 手册依据，已移除。
- 连接探针使用不需要会话查询条件的 `listusers`。

## 验证

`secfabric pkg test packages/identity/tencent-bh` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

R19 修补版本保留原 `octobus-request` 包级等级；历史 parity 报告来自修补前，不覆盖新增查询分支。其余原始变更操作未完成手册复核，不能据此次局部核对提升整包等级。

本次核对来源（R18 来源清单）：

- [SC-S16：SearchSession](https://cloud.tencent.com/document/product/1025/112711)：查询条件组合、会话类型与列表响应。
- [SC-S17：堡垒机数据结构](https://cloud.tencent.com/document/api/1025/74416)：`User.Id` / `UserName` 与 `SessionResult` 映射字段。

## Mock 使用

通过 `secfabric mock identity/tencent-bh --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

账号的 `account_id` 来自整数 `Id` 的字符串形式；当 `Id` 缺失或为 `null`，保留该账号行并将 `account_id` 设为 `null`，不回退到 `UserId` 或账号名称。会话时间沿用上游 `StartTime`；本补丁不为缺少时区的时间值推断时区。
