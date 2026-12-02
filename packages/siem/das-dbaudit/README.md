# 安恒数据库审计

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- CreateIPFilter: 请求体为 application/x-www-form-urlencoded，已使用 R13g form 编码；不绑定可能削弱审计的过滤规则。
- 原生资源查询使用明确上游参数，不复现参考实现按本地时区计算相对时间的便捷参数。
- 固定参考服务依赖 services/scripts/dbaudit-openapi.js；运行器若未包含该依赖，报告保留运行失败。

## 验证

`secfabric pkg test packages/siem/das-dbaudit` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock siem/das-dbaudit --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

## R13g 收尾

CreateIPFilter 已用 `encoding: form` 实现，认证参数与 data JSON 字符串位于表单。该接口保持 raw，不绑定响应能力。此前“表单无法表达”的限制已解除；R13h 已支持参考侧相对脚本准备；历史查询 fixture 显式提供 resource_type、自定义时间范围与 interval，与 SFP 原生输入对应。动态 accessTime/accessSign 及 RPC 输出包装仍逐项比较，不忽略签名。
