# 奇安信 SecVSS 3600

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- 预先申请 token 后接入；自动登录流程未作为凭据模式暴露。
- 扫描结果记录内部字段在固定来源中没有定义，保留原始输出，不臆造漏洞字段。扫描任务创建和控制保持原始变更操作，提议后续 vuln.scan.* 标准。

## 验证

`secfabric pkg test packages/vuln/qianxin-vs-secvss3600` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock vuln/qianxin-vs-secvss3600 --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

本包使用预先获取的 Token；设备状态接口按来源无需认证。未提供自动登录。扫描任务是原始操作，不声明标准 vuln.scan 能力。
