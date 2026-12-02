# 实验室验证 / Laboratory verification

真实二进制与受治理变更 / Real binary and governed changes. D40: 全阶段通过的写绑定登记为 device；不可逆能力验证成功后登记并标明不可回滚。Passing write bindings receive device evidence; irreversible bindings require successful verification and retain their irreversible label. Evidence is bound to current executable definitions.

| Package | Package version | Product version | Capability | Plan | Apply | Verify | Rollback | Reason |
|---|---|---|---|---|---|---|---|---|
| glpi-v11 | 1.0.3 | 11.0.11 | ticket.create | ok | ok | ok | ok |  |
| glpi-v11 | 1.0.3 | 11.0.11 | ticket.update | ok | ok | ok | ok |  |
| glpi-v11 | 1.0.3 | 11.0.11 | ticket.comment | ok | ok | ok | not_applicable | irreversible |
| glpi-v11 | 1.0.3 | 11.0.11 | ticket.close | ok | ok | ok | not_applicable | irreversible |
| itop-itsm-v3 | 1.0.2 | 3.2.2 | ticket.create | ok | ok | ok | not_applicable | irreversible |
| itop-itsm-v3 | 1.0.2 | 3.2.2 | ticket.update | ok | ok | ok | ok |  |
| itop-itsm-v3 | 1.0.2 | 3.2.2 | ticket.comment | ok | ok | ok | not_applicable | irreversible |
| itop-itsm-v3 | 1.0.2 | 3.2.2 | ticket.close | ok | ok | ok | not_applicable | irreversible |
| zentao-v1 | 1.0.4 | 21.7.9 | ticket.create | ok | ok | ok | ok |  |
| zentao-v1 | 1.0.4 | 21.7.9 | ticket.update | ok | ok | ok | ok |  |
| zentao-v1 | 1.0.4 | 21.7.9 | ticket.close | ok | ok | ok | ok |  |
| blueking-itsm | 1.0.2 | unavailable | ticket.create | not_run | not_run | not_run | not_run | instance_unavailable |

| Package | Setup | Readonly suite | Cleanup | Reason |
|---|---|---|---|---|
| glpi-v11 | ok | ok | compensated |  |
| itop-itsm-v3 | ok | ok | closed |  |
| zentao-v1 | ok | failed | compensated |  |
| blueking-itsm | not_run | not_run | not_applicable | instance_unavailable |

## blueking-cmdb-v3 — 部分验证 / Partial verification

CMDB API 层已在 3.13.7 验证，网关认证层未验证 / CMDB API layer verified on 3.13.7; gateway authentication is unverified. These proxy results never promote device evidence.

| Target | Executed | Success | Failure |
|---|---|---|---|
| businesses.list | true | true |  |
| dataset:hosts | true | true |  |
| dataset:businesses | true | true |  |
| capability:device.health | true | true |  |
| capability:asset.lookup | false | true | dependency_empty |
| hosts.list | true | true |  |
| hosts.topology | true | true |  |
