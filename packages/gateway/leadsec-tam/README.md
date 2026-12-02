# 网御星云 TAM

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- 白名单添加削弱防护，不绑定能力。黑名单操作没有删除事实，不宣称自动回滚。
- 读取接口从 AddBlacklist/AddWhitelist 的验证步骤提取；每次查询匹配一个 IPv4。

## 验证

`secfabric pkg test packages/gateway/leadsec-tam` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock gateway/leadsec-tam --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

`x-leadsec.blacklist.add` 仅支持永久 IPv4 条目，强制 L2，执行前要求 `interface_verified=true`，保留既有项并验证结果。没有已确认的删除接口，因此明确不可逆；不绑定带 TTL 的 `network.block_ip`。
