# 奇安信 SecGate3600 Web 接口 / Qi-An-Xin SecGate3600 Web API

包标识 `qianxin-secgate3600-web`，发布版本 `1.0.3`，设备 / API 版本 `unspecified`。本包是独立编写的单层 SFP 包。

Package `qianxin-secgate3600-web` release `1.0.3` provides 3 native operations for device/API version `unspecified`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `device.health`。

数据集 / Datasets: 无；尚无足够字段证据 / none; response field evidence is insufficient。

## 使用边界 / Limits

基于固定提交的接口事实，未经真机固件验证；未绑定写操作及分页限制见 README。

Pinned interface facts; device firmware compatibility is unverified. See README for unbound mutations and pagination limits.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

固件版本未确认；此包仅适配 `/webui` 登录及黑名单接口，与 REST 会话包分别安装。

Firmware is unspecified. This package targets the `/webui` login and deny-list endpoints and is installed separately from the REST package.

## sources

- `octobus@fe5f59b:services/qianxin__fw-secgate3600-http-x` — operation-level `sourceRef` records the method/action.
