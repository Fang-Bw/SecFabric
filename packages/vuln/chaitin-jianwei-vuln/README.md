# 长亭见微漏洞管理

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- 原生 params 使用上游字段名和数值类型，不接受 OctoBus 的 protobuf 包装。JSON-RPC 请求使用独立 HTTP 调用，id 固定为 1 并核对响应 id。
- 来源仅定义可扩展记录结构，未确认完整资产／漏洞字段，因此不臆造数据集。状态修改、删除数据、评分配置和设备配置均不绑定处置能力。

## 验证

`secfabric pkg test packages/vuln/chaitin-jianwei-vuln` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock vuln/chaitin-jianwei-vuln --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

集合包络缺少统一字段证据，保留原始 JSON，不推断 items/total 或自动翻页。上游分页参数由调用方按具体接口传入。

## R13h 参考运行限制

固定 SDK 0.6.1、undici 7.16.0 并显式绑定 baseUrl 后，CreateDevice 仍在参考请求阶段报 upstream request failed，录制端没有收到参考请求；参考封装未暴露内部异常。本例保留 error，不把它当作请求等价，也不改参考实现。其余方法与完整差异见 tests/parity/report.json。
