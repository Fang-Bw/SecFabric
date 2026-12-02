# 洞态 IAST

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- GetVulnSummary: 参考方法同时读取 summary_type 与 summary_level；分解为两个下方原始操作，避免把半份汇总伪装为完整结果。
- Agent 列表只投影非凭据字段，避免采集令牌及同值 alias 暴露；扫描汇总的两次请求拆为两个原始查询。

## 验证

`secfabric pkg test packages/vuln/huoxian-dongtai-iast` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock vuln/huoxian-dongtai-iast --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。
