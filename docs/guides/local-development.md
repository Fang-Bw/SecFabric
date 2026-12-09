# 本地构建与运行指南

本文汇总从源码在本地构建、启动和联调 SecFabric 的完整流程，涵盖 **Linux / macOS**、**Windows WSL2**、**前后端分离热更新** 与 **Docker** 四种本地运行方式，以及常见环境问题的排查方法。

> 若仅需下载预编译发布包体验功能演练，请参阅 [中文快速开始](quickstart.zh-CN.md)。生产环境加固配置请参阅 [生产部署指南](deployment.md)。

---

## 1. 运行平台与前置要求

### 1.1 支持的操作系统

SecFabric 官方支持在 **Linux**、**macOS**、**Windows WSL2** 及 **Docker** 环境中构建和运行。

**不支持在原生 Windows（PowerShell / CMD，`GOOS=windows`）下直接编译运行**，原因有两处底层安全约束：
1. **包文件硬链接检查**：`internal/pkgspec/files.go` 使用 POSIX `syscall.Stat_t` 拦截硬链接文件，在 `windows` 目标下编译会报 `undefined: syscall.Stat_t`。
2. **主密钥文件权限校验**：`internal/secret/secret.go` 强制要求本地主密钥文件 `master.key` 具备严格的 `0600` 权限位，而 Windows NTFS 文件系统默认不满足 POSIX `0600` 权限语义。

在 Windows 开发机上运行本项目时，请使用 **WSL2（推荐 Ubuntu 22.04/24.04）** 或 **Docker**。

### 1.2 工具链版本要求

| 工具 | 版本要求 | 用途说明 |
|---|---|---|
| **Go** | **1.24.x** | 必需。`go.mod` 固定 `go 1.24.0`，执行 Go 命令时须设置 `GOTOOLCHAIN=local`，禁止自动切换到其他工具链版本 |
| **Node.js & npm** | **Node 22.x** 及配套 npm | 修改 `web/` 前端源码、执行 `make build` / `make web` 或运行前端测试时必需 |
| **Make** | GNU Make | 执行 `Makefile` 中的构建与检查目标 |
| **Python 3** | Python 3.12+ | 执行 `make check`、`make oapi`、`make release` 等辅助校验脚本时使用 |
| **goctl** | **1.9.2** | 仅在修改 `internal/app/restful/api/*.api` 重新生成 REST 代码时需要 |

> **说明**：仓库已内嵌构建好的前端静态资源（`internal/webui/dist/`）与内置设备包归档（`packages/catalog.zip`）。如果未修改前端源码，仅凭 **Go 1.24.x** 即可直接编译出包含完整 Web 控制台的单二进制程序。

### 1.3 在 Linux / WSL2 中安装 Go 1.24

- **方式 A：通过官方归档精确安装指定补丁版本（推荐，不依赖 `snapd`）**
  ```bash
  # 国内网络可使用 golang.google.cn 镜像；海外网络可替换为 go.dev
  curl -fsSLO https://golang.google.cn/dl/go1.24.4.linux-amd64.tar.gz
  sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.24.4.linux-amd64.tar.gz
  rm go1.24.4.linux-amd64.tar.gz

  echo 'export PATH="/usr/local/go/bin:$PATH"' >> ~/.bashrc
  export PATH="/usr/local/go/bin:$PATH"
  go version
  ```
- **方式 B：通过 Snap 安装 1.24 稳定通道**
  > 注意：Snap 通过 `--channel` 指定版本轨道，不能写成 `sudo snap install go 1.24.4`。
  ```bash
  sudo snap install go --channel=1.24/stable --classic
  # 若此前已通过 snap 安装过其他版本，改用：
  # sudo snap refresh go --channel=1.24/stable --classic
  export PATH="/snap/bin:$PATH"
  go version
  ```

---

## 2. 本地启动方式

### 方式一：Linux / macOS 原生构建启动

在仓库根目录执行完整构建（重新编译前端并生成单二进制 `bin/secfabric`）：

```bash
export GOTOOLCHAIN=local
npm --prefix web ci
make build
./bin/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

若未修改 `web/` 前端代码，希望跳过 `npm` 直接快速编译后端：

```bash
export GOTOOLCHAIN=local
CGO_ENABLED=0 go build -trimpath -o bin/secfabric .
./bin/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

### 方式二：Windows WSL2 构建启动

当仓库存放在 Windows 盘符挂载路径（如 `/mnt/c/...` 或 `/mnt/d/...`，即 WSL `drvfs` 文件系统）时，直接将数据目录 `./data` 建在挂载盘上会遇到两个问题：
1. `drvfs` 默认不支持 `chmod 0600`，导致生成的 `data/master.key` 因权限不为 `0600` 而拒绝加载；
2. 跨文件系统运行 SQLite WAL 的文件锁延迟明显高于 WSL 原生 `ext4` 文件系统。

推荐以下两种做法之一：

#### 做法 A（推荐长期开发）：将配置中的 `DataDir` 指向 WSL 原生目录

```bash
# path 如 /mnt/d/remote-work/xdr/self/SecFabric
cd /mnt/d/path/to/SecFabric
export GOTOOLCHAIN=local

# 1. 编译二进制到 WSL 原生文件系统
CGO_ENABLED=0 go build -o /tmp/secfabric .

# 2. 生成一份本地运行配置，将 DataDir 指向 WSL 原生目录（支持 0600 master.key 自动生成与持久化）
sed 's|^DataDir: .*|DataDir: /tmp/secfabric-data|' \
  internal/app/restful/etc/secfabric.yaml > /tmp/secfabric-local.yaml

# 3. 启动服务
/tmp/secfabric demo --config /tmp/secfabric-local.yaml
```

#### 做法 B（临时体验）：通过 `SF_MASTER_KEY` 环境变量提供主密钥

当设置了 `SF_MASTER_KEY`（Base64 编码的 32 字节密钥）时，服务直接使用该密钥而不再读写 `master.key` 文件：

```bash
cd /mnt/d/path/to/SecFabric
export GOTOOLCHAIN=local
CGO_ENABLED=0 go build -o /tmp/secfabric .

# 注意：若后续重启仍需解密已入库的设备凭据，请固定保存该密钥值而非每次随机生成
export SF_MASTER_KEY="$(head -c 32 /dev/urandom | base64)"
/tmp/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

### 方式三：前后端分离热更新联调（修改前端代码时）

`web/vite.config.ts` 已配置开发代理，会将 `/api` 与 `/oapi` 请求自动转发至 `http://127.0.0.1:8080`。

1. **终端 1：启动后端服务**（`demo` 或 `serve` 模式均可，保持监听 `127.0.0.1:8080`）：
   ```bash
   export GOTOOLCHAIN=local
   go run . demo --config internal/app/restful/etc/secfabric.yaml
   ```
2. **终端 2：启动 Vite 前端热更新服务**：
   ```bash
   npm --prefix web ci
   npm --prefix web run dev
   ```
   浏览器打开 Vite 输出的本地开发地址（通常为 `http://localhost:5173`）即可实时预览前端改动。
3. **联调完毕同步嵌入产物**：提交或打包单二进制前，执行 `make web` 将最新构建产物同步至 `internal/webui/dist/`。

### 方式四：Docker 容器本地运行

在仓库根目录构建本地镜像（基于非 root `distroless/static-debian12`）：

```bash
docker build -f deploy/docker/Dockerfile -t secfabric:local .

# 容器内需监听 0.0.0.0，宿主机侧仅发布到 127.0.0.1:8080
sed -e 's/^Host: .*/Host: 0.0.0.0/' -e 's|^DataDir: .*|DataDir: /data|' \
  internal/app/restful/etc/secfabric.yaml > secfabric-docker.yaml

docker run --rm --name secfabric-demo -p 127.0.0.1:8080:8080 \
  -v secfabric-demo:/data \
  -v "$PWD/secfabric-docker.yaml:/etc/secfabric/secfabric.yaml:ro" secfabric:local \
  demo --config /etc/secfabric/secfabric.yaml
```

容器镜像不含 Shell，可通过内置子命令执行健康检查：

```bash
docker exec secfabric-demo /secfabric healthcheck
```

---

## 3. 运行模式与常用参数对比

SecFabric 提供三种主要服务运行形态，均默认读取 `internal/app/restful/etc/secfabric.yaml`（默认监听 `127.0.0.1:8080`，内置纯 Go SQLite，启动时自动执行数据库迁移）：

| 启动子命令 | 适用场景 | 启动内容与行为 |
|---|---|---|
| `secfabric demo` | **首次体验与功能评估** | 自动安装内置演示包，并在本机回环随机端口启动 5 类模拟安全数据源（HIDS、EDR、漏扫、NDR、情报）、演示 CMDB/ITSM 及 3 台模拟防火墙（其中第 3 台默认模拟故障以展示部分失败处理）。 |
| `secfabric demo --vendors` | **多厂商联动响应演练** | 在基础 `demo` 之上，额外从内置目录安装并启动多厂商 Mock 集群（含雷池 WAF、深信服 AF/aTrust、奇安信 SecGate3600、火绒 EDR、微步 OneSIG、华为云 WAF 等）。注意：同一 `DataDir` 后续重启应继续携带 `--vendors`。 |
| `secfabric serve` | **纯净开发调试 / 生产运行** | 仅启动平台核心服务与 Web 控制台（默认自动安装 `builtin` 基础包），**不启动**任何模拟设备或模拟数据源，适合导入自定义 SFP 包或连接真实设备联调。 |

`demo` 模式可选参数：
- `--devices <N>`：本机模拟防火墙数量（`1`–`1000`，默认 `3`）。
- `--fault-device <idx>`：指定第几台模拟防火墙处于不可达故障态（从 `1` 开始计数，默认 `3`；设为 `0` 关闭故障注入）。
- `--data-sources=<true|false>`：是否启动 5 类模拟安全数据源（默认 `true`）。

此外，若编写自定义 SFP 包时需要单独启动某个厂商的内置 Mock 上游用于调试（完整 `<mock-id>` 清单见 [Mock 清单](../catalog/mocks.md)），可执行：

```bash
./bin/secfabric mock firewall/qianxin-secgate3600-v3-6-6-0
```

---

## 4. 首次登录、初始密码与主密钥规则

1. **访问控制台**：浏览器打开 <http://127.0.0.1:8080>（前后端分离开发时打开 Vite 端口）。
2. **获取初始密码**：
   - 默认管理员用户名为 `admin`。
   - **仅在空数据库首次初始化时**，终端会输出一次随机生成的初始密码：
     ```text
     Initial admin password (shown once): <随机密码>
     ```
   - 也可在首次初始化前通过环境变量 `SF_BOOTSTRAP_ADMIN_PASSWORD` 预设初始密码（若数据库已存在管理员，该环境变量不会覆盖已有密码）。
   - 使用初始密码登录后，系统会要求立即修改密码。
3. **重置 / 恢复管理员访问**：
   若忘记密码或未记录首次终端打印的密码，可使用相同配置文件创建新的本地恢复管理员账号：
   ```bash
   ./bin/secfabric admin create --username recovery --config internal/app/restful/etc/secfabric.yaml
   ```
4. **主密钥加载优先级**：
   平台用于加密设备 `secret` 凭据的 AES-256-GCM 主密钥按以下顺序加载：
   1. 环境变量 `SF_MASTER_KEY`（Base64 编码的 32 字节密钥）；
   2. 环境变量 `SF_MASTER_KEY_FILE` 指定的文件路径（要求常规文件且权限为 `0600`）；
   3. `<DataDir>/master.key`（不存在时自动原子生成，权限要求 `0600`）。
   > 更换主密钥会导致数据库中已加密保存的设备凭据无法解密。

---

## 5. 常见问题排查

| 现象 / 报错信息 | 原因 | 解决方法 |
|---|---|---|
| `internal/pkgspec/files.go: undefined: syscall.Stat_t` | 在原生 Windows（`GOOS=windows`）环境下直接执行了 `go build` / `go run` | 切换到 **WSL2**、Linux、macOS 或 Docker 环境编译运行 |
| `master key file must be a regular file with mode 0600` | `master.key` 权限不是 `0600`（常见于 WSL 挂载的 `/mnt/c`、`/mnt/d` NTFS 分区） | 将配置中的 `DataDir` 改为 WSL 原生路径（如 `/tmp/secfabric-data`），或设置 `SF_MASTER_KEY` 环境变量，或在 Linux 分区执行 `chmod 0600 <DataDir>/master.key` |
| `error: cannot install "go", "1.24.4": invalid instance name` | Snap 安装命令将版本号当成了第二个包名 | 改用 `sudo snap install go --channel=1.24/stable --classic`，或使用本文 §1.3 的官方压缩包安装方式 |
| 启动成功但终端未打印 `Initial admin password` | 当前 `DataDir` 下的 SQLite 数据库在之前启动时已完成初始化 | 使用此前设置的密码登录；若遗忘密码，执行 `secfabric admin create --username recovery` 创建恢复账号，或在本地纯测试环境下删除测试 `DataDir` 重新初始化 |
| `bind: address already in use`（`8080` 端口被占用） | 本机已有进程占用 `8080` 端口 | 修改所传配置文件中的 `Port` 字段（若同时使用 Vite 热更新，同步调整 `web/vite.config.ts` 中的代理端口） |
| 登录接口返回 `429 Too Many Requests` 或账号锁定 | 触发了登录速率限制或连续失败锁定（默认连续失败 10 次锁定 15 分钟） | 按响应头 `Retry-After` 等待后再试 |
