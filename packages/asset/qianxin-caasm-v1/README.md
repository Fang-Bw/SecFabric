# 奇安信 CAASM v1

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- 返回记录未给出稳定字段 schema，保留原始列表；不根据实体名称推测资产、漏洞或风险字段。签名格式已独立实现，但现有 parity 工具没有 CAASM 签名重算规则，保持 octobus-impl。

## 验证

`secfabric pkg test packages/asset/qianxin-caasm-v1` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock asset/qianxin-caasm-v1 --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

集合包络缺少统一字段证据，保留原始 JSON，不推断 items/total 或自动翻页。上游分页参数由调用方按具体接口传入。
