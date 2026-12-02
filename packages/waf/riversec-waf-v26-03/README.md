# riversec-waf-v26-03

Riversec WAF 26.03 原生 JSON 接口，token_id / secret.token_value HMAC-SHA256 查询签名；时间戳和 nonce 每次生成。TLS 默认验证，无其他授权默认值。所有策略写入、SSO 凭据签发、集群 rollback 均 raw L2；GET 不等于 readonly。readonly 输入均严格字段白名单。

## 方法映射

29 个非二进制方法映射 30 个可调用原语；其中 UnblockIP 显式拆成替换/清空，前置读取使用 blacklist.get。

| 原方法 | SFP 原语 | 原生请求 |
|---|---|---|
| GetBlacklistStatus | blacklist.status | GET /api/v1/ip_black_list/switch |
| SetBlacklistStatus | blacklist.set_status | POST /api/v1/ip_black_list/switch |
| GetBlacklist | blacklist.get | GET /api/v1/ip_black_list |
| SetBlacklist | blacklist.set | POST /api/v1/ip_black_list |
| AddBlacklistItems | blacklist.add | PUT /api/v1/ip_black_list |
| ClearBlacklist | blacklist.clear | DELETE /api/v1/ip_black_list |
| BlockIP | blacklist.block | PUT /api/v1/ip_black_list |
| UnblockIP | blacklist.unblock_replace | POST /api/v1/ip_black_list |
| UnblockIP | blacklist.unblock_clear | DELETE /api/v1/ip_black_list |
| ListProtectedSites | sites.list | GET /api/v1/protected_sites |
| CreateProtectedSite | sites.create | POST /api/v1/protected_sites |
| GetProtectedSite | sites.get | GET /api/v1/protected_sites/{id} |
| UpdateProtectedSite | sites.update | PUT /api/v1/protected_sites/{id} |
| DeleteProtectedSite | sites.delete | DELETE /api/v1/protected_sites/{id} |
| BatchUpdateProtectedSites | sites.batch_update | PUT /api/v1/batch_protected_sites |
| GetSSOToken | cluster.sso | GET /api/v1/rcm/sso_token |
| GetClusterInfo | cluster.info | GET /api/v1/rcm/cluster_info |
| RollbackCluster | cluster.rollback | GET /api/v1/rcm/rollback |
| GetEditorStatus | editor.status | GET /api/v1/ubbv2/manual_rule/switch |
| SetEditorStatus | editor.set_status | POST /api/v1/ubbv2/manual_rule/switch |
| UpdateWebRule | rules.web | POST /api/v1/ubbv2/manual_rule/web |
| UpdateAppRule | rules.app | POST /api/v1/ubbv2/manual_rule/app |
| GetRuleStatus | rules.status | GET /api/v1/ubbv2/rule/switch |
| SetRuleStatus | rules.set_status | POST /api/v1/ubbv2/rule/switch |
| UploadResourceFile | resources.upload | POST /api/v1/ubbv2/resource_file |
| ListAPIs | apis.list | GET /api/v1/abd/api |
| AddAPI | apis.add | POST /api/v1/abd/api |
| DeleteAPI | apis.delete | DELETE /api/v1/abd/api |
| IgnoreAPI | apis.ignore | PUT /api/v1/abd/ignore_api |
| SetAPIOnlineStatus | apis.set_online | POST /api/v1/abd/api_online |

UnblockIP 不自动读改写：调用者先 blacklist.get、计算并保留所有其他成员，再选择 blacklist.unblock_replace（非空 remaining_items）或 blacklist.unblock_clear（确需清空）。无并发控制、所有权或自动回滚保证，未绑定 network.unblock_ip。BlockIP 仅执行原生增量 PUT；added_number <= 0 或 invalid_ip 非空会失败关闭，未执行原 wrapper 对既有条目的验证读取；请显式 blacklist.get 复核。SetBlacklist 是完整替换，不绑定受治理 block 能力。

CreateProtectedSite 输入使用原生 snake_case；UpdateProtectedSite 使用 {id, config}，config 仅传显式字段，不补空字符串、false 或默认值；batch 限 site_list 及三个原生配置字段。嵌套策略保留原生对象，未声称兼容额外未列字段。id 仅字母数字下划线横线；不支持其他厂商标识符字符。SSO 只返回 success，丢弃新签发的 URL/token；不能用作交付 SSO 凭据的 API。所有原生写入输出 success（create site 仅返回 id），所有读保留原生响应；不声称完整 RPC 输出等价。资源文件是真实 JSON 上传，file_content 限 2621440 Unicode 字符（最坏 10 MiB UTF-8），文件名比参考更严格。AddAPI 不接受 -1 省略哨兵；请省略可选数字字段。

只读能力 x-riversec.sites.read 是全局站点列表，原生无分页，不声明事件/设备日志数据集。Demo 以新鲜 token_value 和 fake token_id、空站点列表执行真实签名读取，无预置业务故事数据或验证断言。

## 不支持的方法

| 原生方法 | sourceRef | 原因 |
|---|---|---|
| UpgradeCluster | `octobus@fe5f59b:services/riversec__waf_26-03#UpgradeCluster` | 原生 application/octet-stream 二进制升级包无法由当前 SFP 编码表示；无操作或归类条目 |

Facts: `octobus@fe5f59b:services/riversec__waf_26-03#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/riversec-waf-v26-03` and the local `tools/octobus-parity` command. Read fields follow the documented native projection; mutation credentials are suppressed. Parity reports retain RPC and workflow differences.

连接地址必须是 HTTP(S) origin（可选端口），不支持用户名、密码、查询串、片段或路径前缀。只接受明确成功的原生响应：Venus JSON code=0（写入亦接受文本 success），Riversec err_no=0；其他缺省或未识别响应失败关闭。

参考对比中的原生差异保留在 report：AddAPI 未传 manual_tags 时补 []；file_content 与参考 wrapper 一致去除首尾空白（内部空白保留）；站点 upstream 原生字段不添加参考运行时泄漏的 $typeName。签名覆盖本次实际 JSON 字节，map 键排序与参考插入顺序可能不同。nonce/签名及 RPC 投影、解封请求数量差异均不掩盖，保持 octobus-impl，不宣称等价或真机兼容。
