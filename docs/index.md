# SecFabric 文档中心

**面向 AI Agent 与安全运营的统一安全数据整理与受治理响应控制中心**

企业安全设备高度分散——防火墙、WAF、EDR、HIDS、NDR、SIEM、漏扫、CMDB、工单系统厂商众多，接口协议与字段口径千差万别。**SecFabric** 用自定义的声明式 **SFP（SecFabric Package）** 协议，把分散的安全设备整合为 AI 能理解、能安全调用的统一中间层：

- **统一安全数据整理（Data Fabric）**：10 类标准安全数据 Schema + 156 个内置设备包目录 + 跨源联邦检索与 CMDB 归属补齐。
- **受治理响应控制中心（Response & Ticketing）**：29 项标准能力 + 保护清单与护栏 + L0/L1/L2 分级审批 + 回读验证与 TTL 自动回滚 + 规则化 ITSM 派单 + 防篡改审计链。
- **AI Agent 灵活接入**：通过最小权限 API Token 与动态 OpenAPI 3.1（`/oapi/v1`），**Codex、DSH、Claude Code、ZCode** 等主流 AI Agent 只要接入「统一数据 + 受治理响应」，即可安全完成 AI 安全运营闭环。

![SecFabric 控制台概览](images/overview-zh-light.png)

---

## 快速导航

| 主题 | 推荐入口 | 适合读者 |
|---|---|---|
| **5 分钟上手体验** | [中文快速开始](guides/quickstart.zh-CN.md) · [English Quick Start](guides/quickstart.md) · [攻击调查演练](guides/data-search.md) | 初次评估与本地 Demo 体验 |
| **AI Agent 与 OAPI 集成** | [AI Agent 接入指南](guides/ai-agent.md) · [OAPI 参考指南](guides/oapi.md) · [错误码表](api/error-codes.md) | 将 Codex / DSH / Claude Code / ZCode 或 SOAR 接入 SecFabric |
| **156 设备包目录** | [设备包清单](catalog/packages.md) · [厂商覆盖](catalog/vendors.md) · [数据集清单](catalog/datasets.md) · [能力绑定](catalog/capabilities.md) | 查阅目标安全设备/CMDB/ITSM 的支持状态与验证级别 |
| **SFP 协议与包开发** | [SFP v1 规范](spec/package-v1.md) · [包开发指南](guides/package-authoring.md) · [真机测试指南](live-testing.md) | 编写或修正真实安全设备的 SFP 适配包 |
| **生产部署与工程规范** | [部署指南](guides/deployment.md) · [开发规范](guides/development-standards.md) · [总体架构与路线图](architecture/overview-and-roadmap.md) | 生产环境部署、安全加固与代码贡献 |

---

## 真机验证现状与社区共建

!!! warning "诚恳说明：欢迎真机实测与反馈"
    SecFabric 当前内置 **156 个标准 SFP 设备包**（覆盖 65 家厂商、19 个分类），全部通过声明式校验、离线契约用例、Mock 审计与请求等价检查。但其中相当一部分设备数据源由开源项目的协议事实转换而来，**目前缺少广泛的真实设备接入验证**（仅 8 个包已完成实验室/真机环境验证，详见 [真机验证记录](catalog/lab-verification.md)）。

    在生产环境启用写能力前，请先通过 `./secfabric pkg test --live` 核对目标固件行为。欢迎在 [GitHub Issues](https://github.com/JimWen/SecFabric/issues) 反馈真实设备差异、提交脱敏响应样本或贡献设备包 PR！

## 致谢

衷心感谢 **微步在线（ThreatBook）[flocks](https://github.com/AgentFlocks/flocks)** 与 **长亭科技（Chaitin）[OctoBus](https://github.com/chaitin/OctoBus)** 两个开源项目。SecFabric 中部分设备接入数据源与接口参数事实原始参考了这两个项目；仓库内所有设备包均按 Clean-Room 原则独立重写为单层标准 SFP v1 包，仅保留 `sourceRef` / `sources` 来源标注，不包含其源码或原文文件。
