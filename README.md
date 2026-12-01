<p align="center">
  <img src="docs/banner.png" alt="Crysnal">
</p>

<h1 align="center">Crysnal</h1>

<p align="center">开源、免费的 Minecraft 服务器管理面板</p>

<p align="center">
  <img alt="Go" src="https://shieldcn.dev/badge/Go-1.27-FFFFFF.svg?variant=branded&brand=go&size=default&mode=light">
  <img alt="Vue.js" src="https://shieldcn.dev/badge/Vue.js-3-FFFFFF.svg?variant=branded&brand=vuedotjs&size=default&mode=light">
  <img alt="TypeScript" src="https://shieldcn.dev/badge/TypeScript-7-FFFFFF.svg?variant=branded&brand=typescript&size=default&gradient=667eea%2C764ba2&logoColor=fff&mode=light">
  <img alt="pnpm" src="https://shieldcn.dev/badge/pnpm-12-FFFFFF.svg?variant=branded&brand=pnpm&size=default&gradient=ff6b6b%2Cfeca57&logoColor=fff&mode=light">
</p>
<p align="center">
<img alt="License" src="https://shieldcn.dev/group/github/stars/Neutriny/Crysnal+github/license/Neutriny/Crysnal+github/realese/Neutriny/Crysnal+github/dt/Neutriny/Crysnal.svg&size=default&mode=light">
</p>

> [!WARNING]
> Crysnal 仍处于**前期开发阶段**，尚未实现登录鉴权、启动/停止、控制台与文件管理等核心运维功能。请勿直接部署到公网生产环境，详见[安全提示](#安全提示)。

## 项目简介

**Crysnal**，发音为 “_Creesnal_”，由 _**Crystal**_ 和 _**Panel**_ 两个单词组成，取“水晶面板”之意。

它是一款开源、免费的 Minecraft 服务器管理面板，使用 [Go](https://golang.google.cn/) 编写后端、[Vue 3](https://cn.vuejs.org/) 编写前端。前端构建产物通过 Go 的 `embed` 打包进可执行文件，不需要额外安装 Web 服务器或数据库。

## 界面预览

创建实例向导（第 1 步：基本信息）：

<p align="center">
  <img src="docs/screenshot-create.png" alt="创建实例向导" width="100%">
</p>

向导的 7 个步骤：

| 步骤 | 内容 |
| --- | --- |
| 1. 基本信息 | 实例名称、实例目录（留空使用默认目录） |
| 2. 核心文件 | 选择核心类型与版本，或指定本地 jar |
| 3. Java 环境 | 自动下载、检测本机 Java，或手动指定路径 |
| 4. 资源配置 | 初始/最大堆内存、JVM 参数预设与额外参数 |
| 5. 确认信息 | 核对将写入数据库的配置 |
| 6. 创建实例 | 显示下载进度；失败可返回修改或重试 |
| 7. 完成 | 展示实例目录、核心、Java 与内存信息 |

## 功能说明

### 服务端核心

| 核心 | 版本来源 | 在线下载 | 校验 |
| --- | --- | --- | --- |
| Vanilla | Mojang `version_manifest_v2.json` | ✅ | SHA-1 + 文件大小 |
| Paper | PaperMC Fill v3 | ✅ | SHA-256 + 文件大小 |
| Purpur | PurpurMC API v2 | ✅ | MD5 + 文件大小 |
| Spigot | `hub.spigotmc.org/versions/` | ❌ | 官网只提供 BuildTools，需本地构建 |

- 在线下载会把核心保存为实例目录下的 `server.jar`，数据库中的 `jar_path` 记录相对路径。
- Spigot 不提供成品 jar，面板会提示使用“选择本地文件”；你也可以先用 BuildTools 构建，再走本地核心流程。
- 下载器会校验上游返回的哈希与大小，校验失败不会留下半成品文件。

### Java 运行时

- 自动下载 **Eclipse Temurin**，支持主版本 **8 / 11 / 17 / 21 / 25**。
- 下载顺序：**兰州大学镜像 → 清华 TUNA 镜像 → GitHub Releases**。
- 使用 Adoptium API 获取版本、文件名与 SHA-256，下载后校验并解压；同一个主版本只保留一份，放在 `CrysnalData/JDK/<主版本>`，多个实例共享。
- 也可以使用面板检测到的 Java（`JAVA_HOME`、`PATH`、面板 JDK 目录），或手动指定 `java` 可执行文件路径。

### 实例数据

- 实例元数据保存在 SQLite 数据库 `CrysnalData/Configs/panel.sqlite`。
- `servers` 表记录 ID、公开 ID、名称、状态、版本、核心路径、Java 路径与参数、端口、实例目录、自动启动、时间戳等字段。
- 创建时先写入 `installing` 占位行，成功后改为 `stopped`；任一下载步骤失败会删除该占位行，避免留下“僵尸实例”。

### MSL 镜像源

服务端核心下载界面提供 MSL 镜像源选项：

<a href="https://www.mslmc.cn/"><img src="web/src/assets/msl-logo.png" width="64" alt="MSL 开服器"></a>

本服务由 [MSL开服器](https://www.mslmc.cn/) 提供。

## 快速开始

### 环境要求

| 用途 | 版本 |
| --- | --- |
| Go | 1.27+ |
| Node.js | `^22.18.0` 或 `>=24.12.0` |
| pnpm | 12（推荐通过 `packageManager` 自动获取） |
| Taskfile | 可选，用于一键构建 |

### 获取发布版

从 [GitHub Releases](https://github.com/Neutriny/Crysnal/releases) 下载对应平台的二进制文件，放到一个**固定且可写**的目录，然后运行：

```powershell
.\crysnal.exe -addr ":8080"
```

浏览器打开 <http://localhost:8080> 即可。首次使用实例功能时，会在当前工作目录创建 `CrysnalData`。

### 从源码构建

```powershell
git clone https://github.com/Neutriny/Crysnal.git crysnal
cd crysnal
```

安装 Go 与 [Taskfile](https://taskfile.dev/docs/installation#official-package-managers)。Windows 可以用 Winget：

```powershell
winget install GoLang.Go
winget install Task.Task
```

安装前端依赖并构建：

```powershell
cd web
pnpm install
pnpm build
cd ..
```

然后构建并启动：

```powershell
task        # 构建前端 + 拷贝 dist + 编译 Go（CGO_ENABLED=0）
task dev    # 构建完成后启动面板，监听 :8080
```

也可以不用 Taskfile，手动完成：

```powershell
Copy-Item -Recurse -Force web\dist\* internal\server\dist\
$env:CGO_ENABLED = "0"
go build -o crysnal.exe .
.\crysnal.exe -addr ":8080"
```

> [!NOTE]
> 前端构建会依次执行 `type-check` 与 `build-only`。`vp` 由 `vite-plus` 提供，`pnpm install` 后即可通过 pnpm 脚本调用，无需全局安装。

## 使用方式

### 第一次启动

1. 把 `crysnal.exe` 放到一个稳定目录（例如 `C:\Crysnal`），不要放在临时目录。
2. 在该目录执行 `.\crysnal.exe -addr "127.0.0.1:8080"`。仅本机访问时建议绑定 `127.0.0.1`，不要使用 `:8080` 暴露到局域网或公网。
3. 打开 <http://127.0.0.1:8080>，进入「实例管理 → 创建实例」。

### 创建实例

1. **基本信息**：填写实例名称；实例路径留空时使用默认目录。
2. **核心文件**：选择 Vanilla / Paper / Purpur 与版本，或选择本地 jar。Spigot 需先自行构建。
3. **Java 环境**：选择自动下载的 Java 主版本，或使用检测到 / 手动指定的 Java。
4. **资源配置**：设置初始堆、最大堆与 JVM 参数。默认端口为 `25565`，当前版本暂不支持在向导中修改。
5. **确认信息**：核对配置后提交。
6. **创建实例**：等待核心与 Java 下载完成。进度条变慢会显示 warning，失败会显示 error 并允许返回修改或重试。
7. **完成**：记录实例目录与配置信息。

### 数据目录

所有运行时数据都在工作目录的 `CrysnalData` 下：

```text
CrysnalData/
├─ Configs/
│  └─ panel.sqlite          # 实例数据库（SQLite，含 WAL 文件）
├─ JDK/
│  ├─ 8/bin/java.exe
│  ├─ 17/bin/java.exe
│  └─ 21/bin/java.exe       # 按主版本共享
└─ instances/
   └─ <公开 ID>/            # 每个实例一个目录
      ├─ server.jar
      └─ ...                # 服务端运行后生成的文件
```

- 数据库里的 `instance_dir` 是**绝对路径**。整体迁移面板目录后，需要保持原绝对路径，或自行更新数据库中的路径。
- 备份时请连同 `panel.sqlite`、`panel.sqlite-wal`、`panel.sqlite-shm` 一起复制；最稳妥的方式是先停止面板再复制整个 `CrysnalData`。

### 图标

浏览器标签页图标和顶栏品牌标志随构建目标自动切换，由构建时的 `VITE_LOGO` 环境变量选择，未设置时为 `vue`（见 [`web/src/assets/logo.ts`](web/src/assets/logo.ts)）：

| 值 | 构建方式 | 图标 |
| --- | --- | --- |
| `vue`（默认） | `pnpm dev` / `pnpm build`，开发期单独构建前端 | 水晶 + Vue 标志 |
| `go` | `task` / `task dev` 完整构建（Taskfile 已设置） | 水晶 + Go 吉祥物 |
| `default` | 正式发布，GitHub Actions 需设置 `VITE_LOGO=default` | 纯水晶母版 |

## 第三方组件与许可

- 本项目源代码以 **[Mozilla Public License 2.0](LICENSE)** 发布。
- 界面使用 **HarmonyOS Sans SC**（Copyright 2021 Huawei Device Co., Ltd.，HarmonyOS Sans Fonts License Agreement），随前端资源以 woff2 形式分发，许可全文见 [`web/public/fonts/LICENSE.txt`](web/public/fonts/LICENSE.txt)。
- 控制台等宽字体使用 **Crysnal Mono**（由 JetBrains Maple Mono 子集化并重命名，SIL Open Font License 1.1）。
- 其他第三方组件、字体转换说明与合规对应见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

字体不适用 MPL-2.0，请遵守各自的许可证；分发构建产物时不要删除 `dist/fonts/` 下的许可文件。

## 免责声明

Crysnal 是第三方开源项目，与 Mojang Studios、Microsoft、PaperMC、PurpurMC、Eclipse Foundation 均无隶属关系。“Minecraft”是 Mojang Studios 的商标。使用本项目下载、运行服务端所产生的任何后果由使用者自行承担，请遵守 Minecraft EULA 与各上游项目的许可协议。
