# 第一次查询、响应与回滚

[English](quickstart.md)

本教程只访问本机三台防火墙模拟器，不需要真实设备或外部服务。

## 启动

在仓库根目录执行；需 Go 1.24.x、Node 22.17.1、npm 与 Make：

```sh
export GOTOOLCHAIN=local
npm --prefix web ci
make build
./bin/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

首次构建会下载依赖，后续只需二进制与配置。模拟器和演示包已嵌入二进制。

本地生成四平台发布包并验证当前平台：

```sh
make release VERSION=0.1.0
make release-smoke VERSION=0.1.0
```

从 `dist/` 选取 `secfabric_0.1.0_<os>_<arch>.tar.gz`：系统为 `linux` 或
`darwin`，架构为 `amd64` 或 `arm64`。核对 `checksums.txt` 中 SHA-256 后解压，执行：

```sh
./secfabric version
./secfabric demo
```

程序会查找二进制旁的 `secfabric.yaml`，因此可从仓库外运行。
`DataDir: ./data` 相对于当前工作目录；也可显式传入 `--config`。
这里不假定已有公开发布的下载链接。

Docker 方式同样在本地构建：

```sh
docker build -f deploy/docker/Dockerfile -t secfabric:local .
# Explicitly expose the listener inside this container; publish only to host loopback.
sed -e 's/^Host: .*/Host: 0.0.0.0/' -e 's|^DataDir: .*|DataDir: /data|' \
  internal/app/restful/etc/secfabric.yaml > secfabric-docker.yaml
docker run --rm --name secfabric-demo -p 127.0.0.1:8080:8080 \
  -v secfabric-demo:/data \
  -v "$PWD/secfabric-docker.yaml:/etc/secfabric/secfabric.yaml:ro" secfabric:local \
  demo --config /etc/secfabric/secfabric.yaml
```

容器无 shell，健康检查可以运行 `docker exec secfabric-demo /secfabric healthcheck`。
命名卷保留数据库与本地主密钥；更换卷名可创建独立演示环境。

## 多厂商联动体验

源码构建后运行 `./bin/secfabric demo --vendors --config <你的演示配置.yaml>`，
发布包运行 `./secfabric demo --vendors --config secfabric.yaml`。
另有实例运行时，请使用独立 `DataDir` 与空闲控制台 `Port`；厂商 mock 一律监听
`127.0.0.1` 随机端口，不访问外部厂商服务。`--data-sources=false`、`--devices`、
`--fault-device` 的含义不变，不会禁用或故障注入新增厂商设备。
再次带此参数启动会复用设备 ID，并轮换 mock 地址与随机密钥。
同一演示库后续仍应带此参数启动；去掉参数不会删除厂商记录，但不会启动其 mock。

九台设备为：雷池 WAF、深信服 AF 8.0.48 / 8.0.85、SecGate3600、火绒 EDR、
aTrust、OneSIG D20250710 / D20260321、华为云 WAF。
可选包从内置目录安装，经过既有校验、离线用例和安装审计。
设备标签包含 `site=vendor-demo` 与目录中的 `vendor` ID；启动摘要列出包版本、验证级别和写能力。

1. 在 **设备接入** 中打开厂商设备，查看 **能力与数据支持** 的风险、验证证据与限制。
2. 在 **防护策略 → 护栏参数** 将本次演示的批量阈值设为 `2`。
   创建另一位有相应设备范围审批权限的用户，并用独立浏览器会话登录；发起人不能自批。
3. 在 **数据查询 → 数据检索** 选择 **告警 / C2**，检索 `dst_ip=203.0.113.66`，
   从匹配行点 **调查 → 封禁 IP**。
4. 选择 `site=vendor-demo` 中支持封禁的七台设备（不含火绒、aTrust），填写原因与 TTL，
   逐设备预览计划。提交后由另一用户审批，检查各设备 verify 结果，再手动回滚。
   `blocklist.read` 可跨这七台设备返回标准结构。
5. 故事 IP `203.0.113.66` 和域名 `c2.attack.example` 不在任何预置黑白名单中。
   检查七台设备实际执行成功，用 `blocklist.read` 在回滚前后确认新增与移除。
   封禁期间另发起一次重复请求可查看逐设备跳过原因及数量；回滚重复请求会保留首个请求的规则，
   回滚原始请求才会移除该规则。
6. 从 **资产 / 账号** 行发起 aTrust 踢下线：计划始终 L2，无 TTL，执行后没有回滚入口。

仅为模拟场景设置雷池托管组 `17`、AF 托管组 `story-deny`、华为项目 `fake-project`
与策略 `fake-policy`。包声明的接口兼容、托管组生效、策略生效确认项在受控 mock 上设为真，
不代表真机验证。公共 mock 密钥 ID 固定，密码、签名密钥和 token 每台每次启动随机生成。
火绒隔离、释放与扫描仅确认任务提交，不证明完成。本体验不会提高包的验证级别。
退出进程后全部 mock 停止。完整限制见[厂商支持矩阵](../catalog/vendors.md)。

## 登录

访问 <http://localhost:8080>，使用 `admin` 和空库首次启动时终端仅打印一次的随机密码，
然后完成强制改密。也可在首次启动前通过进程或容器的密钥环境设置
`SF_BOOTSTRAP_ADMIN_PASSWORD`；该变量不会重置已有管理员密码。

默认配置面向本地 HTTP，`Security.CookieSecure: false`；生产 HTTPS 必须开启安全 Cookie。
顶栏可切换中英文与明暗主题。

## 数据检索与调查

打开 **数据检索 → 实时检索（外部 API）**（`/data-search`），选择 **日志事件 / 进程启动**、
**最近 1 小时**，输入 `host_ip=10.20.0.10 pname=curl`。源状态展示 HIDS 下推与 EDR
本地校验。「调查」菜单可继续查看主机告警、网络连接、情报、资产和漏洞；
从匹配的写能力进入响应向导会预填目标与原因，仍须完成护栏与审批。
完整步骤见[数据检索指南](data-search.md)。

## 查询与响应

1. 在 **设备** 中确认存在 `demo-fw-1`、`demo-fw-2`、`demo-fw-3`。
2. 打开 **查询**，执行 `blocklist.read`，预期 **2 成功 / 1 失败**。
   第三台故意故障，成功设备的结果仍然保留；这也是集成方必须检查 `partial` 的原因。
3. 打开 **响应**，选择 `network.block_ip`，只选 `demo-fw-1`，填写
   `192.0.2.150`、测试原因和 `1h` TTL。
4. 预览确认 **L1**、验证及回滚步骤，提交后查看变更状态 `succeeded`。
5. 查询确认目标存在，再从变更详情 **回滚** 并填写原因；应为 `rolled_back` 且无漂移，
   再次查询确认目标消失。

TTL 到期后由运行中的调度器尝试回滚。L2 默认需要另一位具有审批权限且覆盖完整设备范围的
用户批准。演示重启会复用三条设备元数据，并刷新随机回环地址。

`make release-smoke VERSION=0.1.0` 会解压当前平台归档，在仓库外自动完成上述流程，
检查真实模拟器状态，并在结束时停止服务、清理临时目录。

## 常见问题

- 8080 被占用：修改 YAML 的 `Port`；Docker 可只改宿主机映射为 `8081:8080`。
- 没有打印初始密码：数据库已有管理员；使用原账户，或以相同配置运行
  `secfabric admin create --username recovery` 创建本地恢复账户。
- 登录 429：按 `Retry-After` 等待；默认按 IP 与 IP/账户组合限速，多次账户失败还会触发锁定。
- 主密钥加载失败：保留原密钥并确保文件权限为 `0600`；更换密钥不能解密旧凭证。
- 一台演示设备失败：属于预期，用于验证部分失败不会隐藏成功结果。

下一步可在个人资料中创建 Token，阅读 [OAPI 指南](oapi.md)、
[包开发教程](package-authoring.md)与[生产部署指南](deployment.md)。
