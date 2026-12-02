# 指掌易 MBS

独立编写的 Apache-2.0 原生 SFP 包。只提取 OctoBus fe5f59b 的接口事实，未复制其代码、proto 或文字。

## 范围与限制

- AddUser: 该接口携带 3DES 密码密文；本批次不实现凭据变更与密文透传。
- UpdUserPwd: 该接口携带 3DES 密码密文；本批次不实现凭据变更与密文透传。
- ForceOffline 按用户 ID 执行，固定来源没有会话 ID 与在线状态查询，不绑定 identity.session.kickout；用户状态／删除／密码修改均不作为弱化防护能力提供。
- 原生批量状态／删除仅支持明确 userIds，不提供条件批量模式。

## 验证

`secfabric pkg test packages/identity/zhizhangyi-mbs` 执行离线请求和数据集黄金用例。`tests/parity` 保存独立编写的本地比较输入与真实运行报告；mock 和 parity 不代表真机验收。

## Mock 使用

通过 `secfabric mock identity/zhizhangyi-mbs --listen 127.0.0.1:0` 启动本地合成设备，将启动时输出的 Credential 填入 `credential`。带用户名的包使用 `fixture-user`。需要额外 app key、组织或项目字段时参见 `tests/cases/contracts.yaml` 中显式标注为 fake/fixture 的配置。仅模拟接口契约，不代表真实设备兼容性。

## 数据与限制

状态数据集的 `event_time` 为采集时刻，事件数据集保留发生时间。只在已有字段事实处生成数据集；原始接口不推断标准字段。分页有最大页数限制，执行器会报告截断。

用户列表对外 page 从 1 起，转换为上游从 0 起的 index，并为每页重算正文签名。密码变更/新增账号因 3DES 密码传输未实现而隐藏。
