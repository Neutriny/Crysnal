# Crysnal 开发规划

> 最后更新：2026-11-26
>
> 已确认决策：**单用户**、**Windows 优先（控制台统一 UTF-8）**、规划阶段不动手写代码。

## 一、项目现状

| 部分 | 状态 |
| --- | --- |
| 后端 | `main.go` 为模板代码，`go.mod` 无依赖，`internal/` 未创建，从零开始 |
| 前端 | 侧边栏布局已完成，路由骨架齐全：仪表盘、实例列表/创建、隧道列表、账户设置、关于；页面为空壳 |
| 技术栈 | Go 1.27 + Vue 3 + Naive UI + Pinia + UnoCSS，vite-plus 工具链，pnpm 包管理 |

整体判断：前端壳子已就绪，主要工作在后端，然后前后端对接。

## 二、产品定位

单机/单节点 Minecraft 服务端管理面板（类似 MCSManager 单节点版、MSLX）。

核心场景：**本机开服 → 多实例管理 → Web 控制台 → 配置/文件管理 → frp 内网穿透**。

术语：**实例**指面板管理的一个 Minecraft 服务端（一个目录 + 一个 Java 进程 + 一套配置与端口），代码、API、UI 一律用「实例」；「服务端」只用于特指 MC 服务端本体（服务端核心 jar、下载源），不指代被管理的对象，也不与实例混用。

## 三、功能分期

### MVP（v0.1）—— 能开服、能管服

- 实例 CRUD：创建（核心 jar、内存、端口、JVM 参数）、启动/停止/重启/删除
- 进程管理：Go 托管 Java 子进程，stdin 命令注入，stdout/stderr 实时采集
- Web 控制台：WebSocket 实时日志 + 发送命令
- `server.properties` 可视化编辑、EULA 确认流程
- 单用户登录鉴权

### v0.2 —— 降低开服门槛

- 核心下载（已实现）：Vanilla / Paper / Purpur 版本清单与直链下载（官方源）；Spigot 需 BuildTools，暂只支持本地文件
- Java 管理（已实现）：按主版本从 Adoptium 下载 Eclipse Temurin（依次尝试兰州大学、清华 TUNA 镜像，均不可用时回退 GitHub）并共享安装；本机 JDK 检测已有
- 文件管理器：浏览/编辑/上传/下载（限定实例目录内）
- 备份与计划任务：定时重启、定时备份、定时执行命令

### v0.3 —— 完善生态

- frp 隧道管理（内嵌 frpc 进程，对接现有「隧道列表」页面）
- 玩家管理：白名单/封禁/OP（控制台命令或 RCON）
- 历史性能监控图表

## 四、后端设计

### 技术选型

| 用途 | 选择 | 理由 |
| --- | --- | --- |
| HTTP 路由 | `chi` | 轻量、兼容标准库，适合嵌入 SPA |
| WebSocket | `coder/websocket` | 维护活跃（gorilla 已归档） |
| 存储 | SQLite（`CrysnalData/Configs/panel.sqlite`，`modernc.org/sqlite` 纯 Go 驱动，WAL + 单写连接） | 单进程、数据量小；不依赖 CGO，仍可 `CGO_ENABLED=0` 编译 |
| 日志 | `log/slog` | 标准库够用 |
| 配置 | TOML（仅面板自身配置） | 管理员手写、需要注释；实例记录存 SQLite |
| 计划任务 | `robfig/cron/v3` | v0.2 引入 |

### 模块划分

遵循 AGENTS.md：业务代码放 `internal/<domain>/`，不往 `main` 包堆逻辑。

```text
internal/
  config/    # 面板配置：端口、数据目录、密钥
  server/    # HTTP 装配、路由、中间件、SPA embed
  instance/  # 实例领域：模型、校验、SQLite 存储、HTTP 接口
  process/   # 进程托管：启停、stdin/stdout、日志环形缓冲、事件总线
  fetch/     # HTTP 客户端与下载落盘：超时、大小/哈希校验
  core/      # 服务端核心：版本清单、下载器
  java/      # Java 检测、下载后的安装/归位与版本校验
  user/      # 单用户与鉴权
  storage/   # 数据目录布局（CrysnalData/Configs、JDK、instances）；panel.sqlite 也放在 Configs 下
  task/      # 计划任务（v0.2）
  frp/       # frpc 托管（v0.3）
```

### 关键设计点

1. **实例状态机**：`Stopped → Starting → Running → Stopping → Stopped`，异常退出 → `Crashed`。停止优先发 `stop` 命令优雅关服，超时（如 30s）再强杀。
2. **日志分发**：每实例「日志文件 + 内存环形缓冲（最近 N 行）+ 发布订阅」。WS 新连接先回放缓冲再实时推送，进程输出与 WS 推送解耦。
3. **跨平台进程管理（Windows 优先）**：Windows 无 SIGTERM，强杀用 `taskkill /PID <pid> /T /F` 杀进程树（Java 可能派生子进程）。
4. **控制台编码统一 UTF-8**：
   - JVM 参数：`-Dfile.encoding=UTF-8 -Dstdout.encoding=UTF-8 -Dstderr.encoding=UTF-8`（JDK 18+ 默认 UTF-8，旧版靠参数强制）。
   - Go 侧读子进程 stdout/stderr 按 UTF-8 处理，不做 GBK 转码。
   - 若调用 PowerShell（下载核心、查询进程等），脚本首行固定：

     ```powershell
     $OutputEncoding = [console]::InputEncoding = [console]::OutputEncoding = [Text.UTF8Encoding]::UTF8
     ```

5. **面板重启后的状态恢复**：MVP 简单标记为 Stopped，后续可支持按 PID 重新 attach。
6. **安全**：登录态用 session token（WS 鉴权用 query token）；文件管理严格限制在实例目录内防目录穿越；端口冲突检测。
7. **路径**：使用 `filepath`。数据根目录固定为面板目录下的 `CrysnalData`（相对进程工作目录，整体可迁移）：实例默认目录 `CrysnalData/instances/<PublicID>`、数据库 `CrysnalData/Configs/panel.sqlite`、面板下载的 Java `CrysnalData/JDK/<主版本>/bin/java(.exe)`。默认值由后端 API 返回并落成绝对路径，前端只做展示、不自行拼接。实例名需校验 Windows 非法字符与保留名，创建时检查目标盘剩余空间，允许用户改到其他盘。
8. **存储分层**：实例记录存 SQLite `servers` 表，单连接（`SetMaxOpenConns(1)`）+ `busy_timeout` + WAL，单个面板进程是唯一写者；实例名在未删除记录中大小写不敏感唯一（部分唯一索引）。删除用 `deleted_at` 软删除，创建失败的 `installing` 占位行直接 DELETE。`server.properties`、`eula.txt` 等 MC 自有文件保持原格式、只做键值编辑，不二次序列化；运行状态（pid、启动时间）只存内存，不落盘。
9. **面板下载的 Java 共享**：按主版本号存一份（如 `CrysnalData/JDK/21`），多实例共用；下载器解压到临时目录后剥掉压缩包自带的单一顶层目录（如 `jdk-21.0.5+11/`）再归位，路径因此确定，登记在实例的 `java_bin` 列里，以后调整目录布局不影响已建实例。创建实例时，`download` 来源会在写库前同步下载核心 jar 与 Java（等 JDK 装好并校验通过），`detected`/`custom` 来源则必须仍然可执行；任一在线下载失败都不会留下实例记录。创建期间前端带 `X-Download-Id` 发起请求，并轮询 `GET /api/downloads/progress?id=`：低于 100 KiB/s 持续 5 秒或 8 秒无进度显示 warning，下载失败显示 error，成功显示 success；进度只存内存，完成后保留 1 分钟。

### 数据模型草案（单用户）

- `CrysnalData/Configs/panel.sqlite`：实例数据库（SQLite + WAL）；`servers` 表一行对应一个实例，打开时自动建表，不需要手工迁移。

  只写「启动服务端真正需要的字段」：向导里的选择过程（核心是在线还是本地、
  Java 是面板下载还是扫到的那一份）在创建时就被解析成结果，不落库。
  列名与 API 返回的 snake_case 字段一致。

  建表语句（与 `internal/instance/store.go` 的 `schemaStatements` 一致）：

  ```sql
  CREATE TABLE IF NOT EXISTS servers (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id     TEXT    NOT NULL UNIQUE,
    name          TEXT    NOT NULL,
    status        TEXT    NOT NULL DEFAULT 'installing'
                  CHECK (status IN ('installing','stopped','starting','running','stopping','crashed','deleting')),
    edition       TEXT    CHECK (edition IS NULL OR edition = 'java'),
    version       TEXT    NOT NULL DEFAULT '',
    jar_path      TEXT    NOT NULL DEFAULT '',
    java_bin      TEXT    NOT NULL DEFAULT '',
    java_args     TEXT    NOT NULL DEFAULT '',
    game_port     INTEGER NOT NULL DEFAULT 25565,
    rcon_port     INTEGER,
    instance_dir  TEXT    NOT NULL,
    auto_start    INTEGER NOT NULL DEFAULT 0 CHECK (auto_start IN (0,1)),
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL,
    deleted_at    TEXT,
    core_type     TEXT    NOT NULL DEFAULT '',
    memory_min_mb INTEGER NOT NULL DEFAULT 512,
    memory_max_mb INTEGER NOT NULL DEFAULT 1024
  );

  CREATE UNIQUE INDEX IF NOT EXISTS idx_servers_name
    ON servers(name COLLATE NOCASE) WHERE deleted_at IS NULL;
  ```

  字段说明：

  | 列 | 类型 | 说明 |
  | --- | --- | --- |
  | `id` | INTEGER | 自增内部编号，从 1 开始；删除后的编号不复用 |
  | `public_id` | TEXT | 对外公开的随机标识，16 字节随机数的 32 位小写十六进制；只生成一次，改名、换目录都不变；默认实例目录名也用它 |
  | `name` | TEXT | 实例显示名；未删除记录之间大小写不敏感唯一（部分唯一索引） |
  | `status` | TEXT | 状态机取值；创建时先写 `installing`，成功后改为 `stopped` |
  | `edition` | TEXT | 目前固定 `java`；NULL 表示尚未确定 |
  | `version` | TEXT | Minecraft 版本，如 `1.21.4`；本地核心可能为空 |
  | `jar_path` | TEXT | 相对 `instance_dir` 的核心 jar 路径；在线核心为 `server.jar`，本地核心在目录外时以 `..` 开头 |
  | `java_bin` | TEXT | java 可执行文件绝对路径（面板下载的在 `CrysnalData/JDK/<主版本>/bin/`） |
  | `java_args` | TEXT | 额外 JVM 参数，空格分隔逐个传给 java；JVM 预设不单独落库，只解析到这里 |
  | `game_port` | INTEGER | 游戏端口，默认 `25565` |
  | `rcon_port` | INTEGER | RCON 控制台端口；NULL 表示未启用。日常控制台走 stdin 管道，RCON 属于可选功能，后续在实例设置里按需开启（连同 `rcon_password_enc`）；老库打开时自动 `ALTER TABLE` 补列 |
  | `instance_dir` | TEXT | 实例目录绝对路径，默认 `CrysnalData/instances/<public_id>` |
  | `auto_start` | INTEGER | 是否随面板自启（0/1） |
  | `created_at` / `updated_at` | TEXT | 时间戳，RFC 3339 Nano、UTC（末尾 `Z`） |
  | `deleted_at` | TEXT | 软删除时间；NULL 表示未删除 |
  | `core_type` | TEXT | 核心类型（`paper`/`vanilla`/`purpur` 等）；本地核心可能为空 |
  | `memory_min_mb` / `memory_max_mb` | INTEGER | 堆内存，单位 MB |

- `settings`：单用户密码哈希、面板偏好（后续放进同一数据库或 TOML）
- 实例运行时状态不持久化（内存态）
- `tasks` / `backups` / `frp_tunnels`：v0.2 / v0.3 追加，建在 `panel.sqlite` 的独立表里

### API 草案

标注「已实现」的接口当前可用，其余为规划。

```text
POST   /api/auth/login
POST   /api/auth/logout
PUT    /api/auth/password            # 账户设置：修改密码

GET    /api/instances                # 已实现：读取实例列表
POST   /api/instances                # 已实现：创建实例并写入 panel.sqlite
GET    /api/downloads/progress?id=... # 已实现：创建实例时的下载进度轮询
GET    /api/instances/:id            PUT/DELETE /api/instances/:id
POST   /api/instances/:id/start | stop | restart | kill
GET    /api/instances/:id/properties PUT /api/instances/:id/properties

GET    /api/system/info              # 已实现：宿主机内存/系统信息
GET    /api/system/fs/list           # 已实现：目录浏览（文件选择弹窗）
GET    /api/java/list                # 已实现：扫描本机 Java
POST   /api/java/validate            # 已实现：校验自定义 java 路径

GET    /api/cores/versions?type=paper        # 已实现：核心版本清单（vanilla/paper/purpur/spigot）
WS     /api/instances/:id/console?token=...  # 日志回放+推送，接收命令
```

## 五、前端计划

- **API 层**：fetch 封装（统一 baseURL、错误处理、鉴权），Pinia store 管理实例列表与当前实例状态。
- **控制台组件**：引入 `xterm.js` 做终端渲染（Naive UI 无终端组件），接 WebSocket。
- 页面开发顺序：实例列表 → 创建实例（分步表单：选核心 → 基础配置 → EULA）→ 实例详情（控制台 + 属性编辑）→ 仪表盘 → 登录页。
- 路由懒加载 + 登录守卫。
- 「账户设置」= 修改密码 + 基础偏好。
- 遵循 AGENTS.md：路由组件在 `web/src/views`，大驼峰命名、以 `View` 结尾；可复用组件在 `web/src/components`。

## 六、里程碑

| 里程碑 | 内容 | 产出 |
| --- | --- | --- |
| M1 | 后端骨架：`internal/config` + `internal/server` + `internal/instance` + `internal/process` + 控制台 WS | 能用 API 创建实例并启停、看日志 |
| M2 | 前端对接：列表/创建/控制台页面 | 端到端可用的最小开服流程 |
| M3 | 登录鉴权 + 仪表盘 + properties 编辑 | MVP 完成，发布 v0.1 |
| M4 | 核心下载 + Java 管理 | v0.2 核心 |
| M5 | 文件管理 + 备份 + 计划任务 | v0.2 完成 |
| M6 | frp + 玩家管理 | v0.3 |

## 七、风险与对策

| 风险 | 对策 |
| --- | --- |
| Forge/NeoForge 安装流程复杂（需运行 installer） | MVP 只支持已有 jar 启动；核心下载先做 Vanilla/Paper 等直链核心 |
| 国内下载源可用性 | Java 依次尝试兰州大学、清华 TUNA 的 Adoptium 镜像（失败回退 GitHub）；Paper/Purpur/Vanilla 暂用官方 CDN，后续可加 BMCLAPI 镜像切换 |
| 长时间运行的日志量与 WS 背压 | 环形缓冲 + 慢客户端断连策略 |
| Windows 编码问题 | 全链路 UTF-8（见「关键设计点」第 4 条） |
