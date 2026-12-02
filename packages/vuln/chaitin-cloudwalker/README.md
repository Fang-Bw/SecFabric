# 长亭 CloudWalker

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- 集群名称、CNVD、CNNVD 的参考实现需要列表与逐项详情联查；SFP v1 不支持该动态工作流，本包不暴露这些过滤参数。

## 验证

`secfabric pkg test packages/vuln/chaitin-cloudwalker` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock vuln/chaitin-cloudwalker --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

未实现 CNVD/CNNVD 和集群名称的逐条详情补查；只接收原生查询字段。
