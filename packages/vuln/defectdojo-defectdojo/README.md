# DefectDojo 漏洞管理

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- ImportScan: 参考接口使用 multipart 文件上传；R13g 支持 JSON 与 URL 编码表单，仍不支持 multipart，保持隐藏且不调用网络。
- ReimportScan: 参考接口使用 multipart 文件上传；R13g 支持 JSON 与 URL 编码表单，仍不支持 multipart，保持隐藏且不调用网络。

## 验证

`secfabric pkg test packages/vuln/defectdojo-defectdojo` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock vuln/defectdojo-defectdojo --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

## R13h 参考运行限制

固定参考 SDK 0.6.1 后，ListProducts、ListEngagements、ListFindings 均已请求本地录制端，但参考响应仍报 protobuf Value oneof 编码错误。fixture 保留真实结构中的 next/previous null；不删除 null 或过滤输出来制造等价。GetFinding 可完成比对，完整输出差异见报告。
