<p align="center">
  <img src="./desktop/assets/icon.png" width="108" height="108" alt="SVNHistoryToGit App Icon" />
</p>

<h1 align="center">SVNHistoryToGit</h1>

<p align="center">
  <strong>面向工程团队与开发者的 Windows 原生 SVN 提交历史与分支标签无损迁移工具</strong><br />
  基于 <strong>Go 原生界面（<code>MyGo</code>） + Rust 迁移核心（历史重建 / 逐提交校验 / 本机安全凭据）</strong> 协同构建
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Windows%20x64-0078D4?style=flat-square" alt="Windows x64" />
  <a href="https://github.com/edisonluc/SVNHistoryToGit/tree/v0.3.0"><img src="https://img.shields.io/badge/Version-v0.3.0-584BC8?style=flat-square" alt="SVNHistoryToGit v0.3.0" /></a>
  <img src="https://img.shields.io/badge/UI-Go%20%2B%20MyGo-00ADD8?style=flat-square" alt="Go + MyGo" />
  <img src="https://img.shields.io/badge/Core-Rust%202021-DEA584?style=flat-square" alt="Rust Core" />
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-30D158?style=flat-square" alt="MIT License" /></a>
</p>

<p align="center">
  简体中文 · <a href="./README.en.md">English</a>
</p>

> [!NOTE]
> **安全合入与免 `git svn` 依赖说明**
> 1. **非破坏式增量合入**：目标 Git 仓库既可以是空仓库，也可以是已有 `main` 等业务分支的活跃仓库。选择已有目标分支（如 `main`）时，向导会合并 SVN 主线并保留双方历史。文件冲突会在推送前列出。可选分支和标签仍需使用新名称。
> 2. **原生适配新版 Git 环境**：自 Git for Windows `2.54` 起官方已移除 `git svn` 组件；本工具桌面端采用自研 Rust 历史重建引擎，本机只需常规 `svn` 与 `git` 命令行即可完成完整历史迁移。

---

## 项目简介

在工程实践中，将沉淀多年的 **Subversion（SVN）** 项目迁入 **Git** 往往面临诸多阻碍：新版 Git for Windows 已移除 `git svn`，手工拼装命令行参数与 `authors.txt` 繁琐易错；遇到 `trunk` 下嵌套子项目、目录改名或分支复制时容易丢失祖先历史；更令人担忧的是，向已有代码的 Git 仓库推送时稍有不慎就可能污染现有分支。

**SVNHistoryToGit** 将 SVN 历史提取、作者身份映射、大文件 LFS 转换与远端完整性复核浓缩进一个直观的 **Windows 原生四步向导**：

- **可视化目录点选，发布清单先审后推**：连接 SVN 后直接在目录树点选标准项目、`trunk` 下子项目或独立分支，确认页自动锁定 SVN 修订号并逐条列出 `SVN 路径 ➔ Git 引用（refs/heads/* 或 refs/tags/*）`；
- **Rust 引擎逐提交重建与三重核验**：自动追溯 SVN 复制与改名祖先历史，完整保留仓库 `UUID`、历史路径、修订号与原始提交时间；本地完成**提交链校验 + 全量文件逐字节比对**后才执行推送，并在推送后通过 `git ls-remote` **逐项回读复核远端引用**；
- **团队级工作台配套开箱即用**：内置跨项目复用的 **全局作者库**、接入 **Windows 凭据管理器** 的零明文落盘 **凭据库**，以及支持阶段日志查看与断点恢复的 **任务历史**。

---

## 界面与功能预览

| 1. 选择 SVN 项目 | 2. 指定 Git 目标分支 | 3. 锁定修订与核对清单 |
| :---: | :---: | :---: |
| <img src="./assets/screenshots/01-svn-project.png" width="265" alt="选择 SVN 项目与目录树" /> | <img src="./assets/screenshots/02-git-target.png" width="265" alt="指定 Git 克隆地址与目标分支" /> | <img src="./assets/screenshots/03-review.png" width="265" alt="确认迁移范围与本次发布清单" /> |

| 4. 迁移完成与远端复核 | 5. 跨项目共享作者库 | 6. 任务历史与断点恢复 |
| :---: | :---: | :---: |
| <img src="./assets/screenshots/04-result.png" width="265" alt="迁移结果与已交付引用核验" /> | <img src="./assets/screenshots/05-author-library.png" width="265" alt="全局作者映射库" /> | <img src="./assets/screenshots/06-task-history.png" width="265" alt="任务历史与执行记录" /> |

---

## 核心特性

1. **灵活的 SVN 目录识别与子项目独立提取**
   - 自动识别标准 `trunk / branches / tags` 仓库结构，列出可选分支与标签供按需勾选。
   - **原生支持子项目与单分支迁移（v0.2.1+）**：支持在目录树中直接选中 **`trunk` 下的子项目、某个独立 SVN 分支，或分支下嵌套的子项目** 进行单独迁移；非标准仓库也可展开 **自定义目录布局** 指定相对主线路径（留空则将所选目录直接作为主线）。
   - 自动扫描 `svn:externals` 外部引用并在确认页提示单独迁移，避免遗漏外部依赖。

2. **Rust 原生历史重建与三重完整性核验**
   - **精确追溯祖先历史**：基于锁定的 SVN 修订号（Peg Revision）自底向上重建 Git 提交图，自动跨目录复制与重命名追溯历史，完整保留提交说明与原始时间戳，并在提交对象头写入 `svn-revision`、`svn-source` 与 `svn-date` 审计元数据；对 SVN 复制生成的标签自动创建带来源信息的附注标签（Annotated Tag）。
   - **本地双检 + 远端回读复核**：转换完成后脱离内存缓存独立遍历 Git 引用，逐条核对提交链签名与消息，并逐文件比对内容字节及 `svn:executable` / `svn:special`（符号链接）权限模式；推送完成后调用 `git ls-remote` 回读远端分支与剥离标签（Peeled Tag）SHA，确保远端落盘结果 100% 一致。

3. **零覆盖安全推送与断点续传恢复**
   - **已有仓库安全合入**：推送前预检目标仓库全部已有分支与标签，锁定目标分支的提交号。仅当远端仍位于确认的提交时才发布合并结果。
   - **文件锁隔离与中断恢复**：每个迁移任务拥有独立工作区与操作系统级文件锁；若因网络波动或权限问题导致推送或远端核对中断，可从 **任务历史** 打开原任务直接执行 **重试推送** 或 **重新核对远端**，无需重跑耗时的 SVN 历史转换。

4. **Glob 文件过滤与原生 Git LFS 大文件支持**
   - 在确认页打开 **规则**，可按每行一条 `glob` 规则（如 `*.tmp`、`bin/**`）排除无需入库的历史构建产物或临时文件。
   - 支持一键启用 **Git LFS** 并设置大文件阈值（`MiB`）：转换阶段流式计算 `SHA-256` 摘要、自动写入本地 LFS 对象存储并生成精确转义的 `.gitattributes` 与指针文件，推送时自动上传大文件对象。

5. **跨项目共享作者库与系统级安全凭据库**
   - **作者库**：按 SVN 用户名在所有项目间自动复用 `Git 姓名 <邮箱>` 映射，支持一键批量 **导入 `authors.txt`**（每行格式：`alice = Alice Chen <alice@example.org>`），亦可在确认页点击 **作者 ➔ 查看本次作者 ➔ 仅修改本次 ➔ 应用到本次** 针对单次任务覆盖身份。
   - **凭据库**：支持管理 **SVN 账号密码**、**Git HTTP(S) 访问令牌** 与 **Git SSH 私钥路径（含私钥口令）**。密码与令牌加密存入 **Windows 凭据管理器**，运行时通过本机 `127.0.0.1` 随机端口瞬时回环 `AskPass` 服务（`<2ms`）注入认证，绝不明文落盘或出现在命令行参数中。

6. **内置工具链诊断与独立无头 CLI**
   - **工具诊断**：一键检测 `svn`、`git`、`git-lfs` 等本机工具版本与可用性，异常项提供针对性修复建议与可复制验证命令。
   - **独立命令行（`svn-history-to-git-cli`）**：支持环境自检（`doctor`）、基于 `TOML / JSON` 配置的自动化迁移与增量同步（`migrate`）以及导出 `Markdown / JSON / HTML` 迁移审计报告（`export-report`）。

---

## 快速上手指南

### 1. 环境准备与安装运行

1. **准备命令行工具**：在 Windows 上安装 Git 与 Subversion 命令行客户端，打开 PowerShell 确认以下命令均可输出版本号：
   ```powershell
   git --version
   svn --version --quiet
   ```
   - 若已安装 **TortoiseSVN**，可在其安装程序中勾选 **Command line client tools** 并确认 `bin` 目录已加入 `PATH`；若需启用 Git LFS，请同时确认 `git lfs version` 可用。
2. **下载并启动桌面端**。前往 [GitHub Releases](https://github.com/edisonluc/SVNHistoryToGit/releases) 下载 Windows x64 压缩包。如需自行生成 `SVNHistoryToGit-v0.3.0-windows-amd64.zip`，请按下文的源码编译步骤构建 `v0.3.0` 标签。解压后保持 `SVNHistoryToGit.exe` 与 `svn-history-to-git-cli.exe` 在同一文件夹内，双击 **`SVNHistoryToGit.exe`** 即可启动。

### 2. 跟着四步向导完成一次迁移

> 六张截图用示例数据演示将 `FieldNotes/trunk` 合入已有的 `main`，同时新建 `stable` 分支。请替换为自己的仓库地址。截图对应本仓库的桌面源码，已发布的安装包界面可能不同。

从侧栏进入 **当前迁移**、**任务历史**、**作者库** 或 **凭据库**。点击 **最近任务** 先预览，点击 **打开任务** 后才进入原任务。折叠侧栏或缩窄窗口后，导航入口移到标题栏。

1. **选择 SVN 项目**：在 **仓库或项目地址** 粘贴 SVN 地址（私有仓库可展开 **SVN 凭据** 选择账号），点击 **连接**。在目录树中选中项目根目录（或直接点选 `trunk` 下的子项目、某个分支或分支内子项目），核对下方显示的主线路径后点击 **下一步 · Git 目标**。
2. **指定 Git 仓库与目标分支**：填入目标 Git 仓库的 **克隆地址**，在 **目标分支** 输入 `main` 可合入已有主线，也可输入新名称（如 `svn-import`）单独导入。如需从结果页一键打开网页端，可填写 **仓库网页（可选）**；私有仓库展开 **Git 凭据** 选择认证条目，点击 **检查目标分支并继续**。
3. **核对本次发布清单**。确认页锁定 SVN 修订，默认只迁移主线。在 **选择迁移范围** 勾选额外分支或标签，逐行核对源路径和目标引用。合入已有分支时会显示基准提交号。打开 **作者** 可检查本次身份映射，**规则** 可配置排除路径和 Git LFS，**目录** 可指定工作目录。返回 **本次发布清单**，处理所有冲突后再点击 **开始迁移**。
4. **查看运行与结果**。时间线显示转换、本地核验、推送和远端核对四个阶段。若显示 **已推送，等待核对**，恢复连接后点击 **重新核对远端**，此操作不会重复推送。看到 **迁移完成** 后，在 **已交付的引用** 中查看每个分支或标签对应的提交 ID、文件数与 SVN 修订数（清单以外的引用列在「远端其他分支和标签」中）。可直接点击 **打开远端仓库** 切换至目标分支浏览代码，或点击 **复制克隆命令（PowerShell）** 在终端克隆后运行 `git log --oneline` 验证历史。

### 3. 从源码编译与运行测试

- **构建环境**：Windows x64 + **Go `1.27.3+`** + **Rust `stable`（MSVC 工具链）** + **Visual Studio Build Tools**（勾选 MSVC C++ 工具与 Windows SDK）。
- **编译打包桌面端**：
  ```powershell
  .\build-desktop.ps1
  & .\dist\SVNHistoryToGit\SVNHistoryToGit.exe
  ```
  - 脚本会将双端可执行文件输出至 `dist/SVNHistoryToGit/`，并生成 `dist/SVNHistoryToGit-v<版本>-windows-<GOARCH>.zip`（若 `go.exe` 未加入 `PATH`，可通过 `-Go` 参数传入完整路径）。发布新版本时需同步更新根目录 `Cargo.toml` 与 `desktop/mygo.json` 的版本号、更新 `Cargo.lock`，并以对应的 `vX.Y.Z` 标签发布 GitHub Release。
- **运行自动化测试与独立 CLI**：
  ```powershell
  # 运行 Rust 核心与 Go 桌面端测试（集成测试需 PATH 中包含 git、svn、svnadmin、svnlook、svnmucc 及 git-lfs）
  cargo test --locked --workspace
  go -C desktop test -buildvcs=false ./...

  # 可选，用 MyGo 和示例数据重新生成六张界面截图
  $env:SVN2GIT_SCREENSHOTS = "../assets/screenshots"
  go -C desktop test -count=1 -run '^TestReadmeScreenshots$' .
  Remove-Item Env:SVN2GIT_SCREENSHOTS

  # 调用独立 CLI（默认数据目录为 ./.data，可通过 --data-dir 指定；在线快导需 svnrdump，兼容与增量模式需 git-svn）
  cargo run --locked -p svn-history-to-git-cli -- --help
  cargo run --locked -p svn-history-to-git-cli -- doctor
  ```

---

## 常见问题与排障

| 遇到的情况 | 处理方式 |
| --- | --- |
| **工具诊断提示缺少组件** | 点击侧栏底部的 **工具诊断**，或从标题栏 **···** 菜单进入，查看所需组件。常规桌面迁移仅需 `svn` 与 `git`；勾选 Git LFS 时还需 `git lfs` 及支持 LFS 的远端。失败条目可查看安装说明并复制检测命令，补装后点 **重新检测**（若安装程序修改了 `PATH`，请从文件资源管理器重新启动应用）。 |
| **所选项目找不到 `trunk`** | 检查是否选中了预期的项目或分支目录。若仓库布局特殊，展开 **自定义目录布局** 填写相对所选项目的 **主线路径**；若要将当前选中目录本身作为主线，将主线路径留空即可。 |
| **目标分支或标签已存在** | 已有目标分支可直接合并。若合并出现文件冲突，可先迁到新分支，再手动解决冲突。可选分支或标签重名时，在确认页修改目标名或取消勾选。 |
| **推送中断或远端核对失败** | 切换至 **任务历史**，选中原任务点击 **打开任务** 并展开 **阶段日志与任务详情**。待网络或远端写入权限恢复后，按页面提示点击 **重试推送**；若已完成推送仅待复核，点击 **重新核对远端**。 |

> **SVN 与 Git 模型差异说明**：Git 不跟踪空目录与常规 SVN 自定义属性；通过 `svn:externals` 引用的外部仓库需作为独立项目分别迁移。

---

## 工程目录结构

```text
SVNHistoryToGit/
├── desktop/                                     # Go + MyGo 原生桌面客户端
│   ├── main.go                                  # 应用入口、窗口生命周期与四步向导状态编排
│   ├── views.go / workspace.go                  # 标题栏、工作区导航和四步向导
│   ├── confirm.go / results.go                  # 清单、作者、规则、执行和结果复核
│   ├── authors.go / credentials.go              # 跨项目共享作者库与按服务器自动匹配的凭据库界面
│   ├── history.go / recovery.go                 # 任务历史记录、向导草稿持久化与中断恢复
│   ├── diagnostics.go / about.go                # 本机工具链诊断弹窗与关于弹窗
│   ├── client.go                                # 与 Rust 守护进程交互的 NDJSON 桌面协议客户端
│   └── mygo.json                                # 桌面端元数据清单（应用名、版本号、发布者与图标）
├── crates/
│   ├── svn-history-to-git-core/                 # Rust 核心迁移、校验与安全存储引擎
│   │   └── src/
│   │       ├── guided/                          # 桌面引导式引擎（SVN 历史重建、LFS 指针转换、三重核验与推送）
│   │       ├── credential/                      # Windows 凭据管理器封装与 <2ms 本机回环 AskPass 认证服务
│   │       ├── svn/                             # SVN 目录树浏览、XML 日志解析与 Dump 流解析器
│   │       ├── engine/                          # 独立 CLI 快速导入（fast-import）与 git-svn 兼容/增量引擎
│   │       ├── git_ops/                         # Git 引用操作、树比对校验器与多格式审计报告导出
│   │       ├── storage/                         # SQLite 任务元数据、全局作者映射与结构化日志存储
│   │       └── doctor.rs                        # 本机外部命令版本探测与修复建议生成
│   └── svn-history-to-git-cli/                  # 桌面协议服务端与独立无头 CLI（doctor / migrate / export-report）
├── assets/screenshots/                          # 桌面迁移向导与配套工作台流程截图
├── build-desktop.ps1                            # Windows 桌面端与 CLI 一键编译打包脚本
├── Cargo.toml                                   # Rust Workspace 根配置与统一版本定义
└── LICENSE                                      # MIT 开源许可协议
```

---

## 安全与本地数据说明

- **100% 纯本机直连与凭据保护**：所有 SVN 历史读取与 Git 推送均由你的电脑直接与目标代码服务器通信，**无任何第三方中转服务器、无任何遥测或追踪代码**。账号密码、HTTPS 令牌与 SSH 私钥口令仅保存在当前系统用户的 **Windows 凭据管理器** 中；持久化任务清单会自动拦截并拒绝任何内联在 URL 中的敏感凭证参数。
- **本地数据存储与旧版兼容**：桌面端任务记录、向导草稿与共享作者库默认存储在 `%APPDATA%\SVNHistoryToGit`，启动前设置环境变量 `SVN_HISTORY_TO_GIT_DATA_DIR` 可指定其他目录。从 `v0.1.0` 升级时，若新版默认目录尚未存在，程序会自动继续使用原有的 `%APPDATA%\SVN2Git`（旧环境变量 `SVN2GIT_DATA_DIR` 依然有效，新变量优先）。

---

## 开源协议（License）

本项目基于 **[MIT License](./LICENSE)** 开源发布：
- ✅ 允许个人与团队自由使用、复制、修改、合并及用于商业或内部工程环境；
- 📄 完整许可条款请参阅仓库根目录下的 [LICENSE](./LICENSE) 文件。
