<p align="center">
  <img src="./desktop/assets/icon.png" width="108" height="108" alt="SVNHistoryToGit App Icon" />
</p>

<h1 align="center">SVNHistoryToGit</h1>

<p align="center">
  <strong>Native Windows desktop tool for lossless migration of SVN commit history, branches, and tags into Git</strong><br />
  Built with <strong>Go native UI (<code>MyGo</code>) + Rust migration engine (history reconstruction / commit-by-commit verification / OS keyring auth)</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Windows%20x64-0078D4?style=flat-square" alt="Windows x64" />
  <a href="https://github.com/edisonluc/SVNHistoryToGit/tree/v0.3.0"><img src="https://img.shields.io/badge/Version-v0.3.0-584BC8?style=flat-square" alt="SVNHistoryToGit v0.3.0" /></a>
  <img src="https://img.shields.io/badge/UI-Go%20%2B%20MyGo-00ADD8?style=flat-square" alt="Go + MyGo" />
  <img src="https://img.shields.io/badge/Core-Rust%202021-DEA584?style=flat-square" alt="Rust Core" />
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-30D158?style=flat-square" alt="MIT License" /></a>
</p>

<p align="center">
  <a href="./README.md">简体中文</a> · English
</p>

> [!NOTE]
> **Non-Destructive Publishing & No `git svn` Required**
> 1. **Safe import into existing repositories**: Your destination Git repository can be empty or already contain active branches such as `main`. Select an existing target branch to merge the SVN mainline and retain both histories. File conflicts stop publication. Optional branches and tags require unused names.
> 2. **Works natively with modern Git for Windows**: Official Git for Windows builds (`2.54+`) removed `git svn`. SVNHistoryToGit uses its own Rust history-reconstruction engine and requires only standard `svn` and `git` CLI tools on `PATH`.

---

## Overview

Migrating a long-lived **Subversion (SVN)** project to **Git** on Windows often runs into friction: modern Git for Windows no longer ships `git svn`, manual CLI scripts and `authors.txt` files are error-prone, nested subprojects under `trunk` or renamed directories can lose ancestry, and pushing into a shared Git repository risks disturbing existing branches.

**SVNHistoryToGit** packages SVN history extraction, author identity mapping, Git LFS conversion, and post-push remote verification into a clean **four-step native Windows wizard** (the desktop interface is in Chinese; the guide below includes the exact on-screen labels alongside English translations):

- **Visual directory selection & pinned manifest**: Connect to SVN and pick a standard project, a subproject under `trunk`, or a standalone branch from the tree. The review page pins an SVN revision and lists every `SVN path ➔ Git ref (refs/heads/* or refs/tags/*)` before anything runs;
- **Rust history reconstruction & triple verification**: Traces SVN copy and rename ancestry while preserving the repository `UUID`, historical path, revision number, and original commit timestamps; verifies the full commit chain and file tree byte-for-byte locally before pushing, then reads back remote refs via `git ls-remote` to confirm delivery;
- **Built-in team workspaces**: Includes a cross-project **Author Library**, an OS-backed **Credential Library** stored in Windows Credential Manager, and **Task History** with stage logs and one-click retry/recovery.

---

## Interface Preview

| 1. Select SVN Project | 2. Choose Git Target & Branch | 3. Pin Revision & Review Manifest |
| :---: | :---: | :---: |
| <img src="./assets/screenshots/01-svn-project.png" width="265" alt="SVN project selection and directory tree" /> | <img src="./assets/screenshots/02-git-target.png" width="265" alt="Git clone URL and target branch" /> | <img src="./assets/screenshots/03-review.png" width="265" alt="Migration scope and publication manifest" /> |

| 4. Verified Delivery Result | 5. Shared Author Library | 6. Task History & Recovery |
| :---: | :---: | :---: |
| <img src="./assets/screenshots/04-result.png" width="265" alt="Completed migration and verified Git refs" /> | <img src="./assets/screenshots/05-author-library.png" width="265" alt="Shared author mapping library" /> | <img src="./assets/screenshots/06-task-history.png" width="265" alt="Task history and execution details" /> |

---

## Key Features

1. **Flexible SVN Layout Detection & Subproject Extraction**
   - Automatically recognizes standard `trunk / branches / tags` layouts and lists optional branches and tags for selection.
   - **Subprojects & standalone branches (`v0.2.1+`)**: Select a subproject nested under `trunk`, an individual SVN branch, or a subproject inside a branch directly in the directory tree. For non-standard repositories, expand **自定义目录布局** (Custom layout) to set a relative mainline path (or leave it empty to use the selected folder itself).
   - Detects `svn:externals` properties and warns on the review page so external repositories can be migrated separately.

2. **Rust History Reconstruction & Triple Integrity Verification**
   - **Accurate ancestry replay**: Rebuilds the Git commit graph bottom-up from the pinned SVN peg revision, following directory copies and renames while preserving commit messages, author timestamps, and `svn-revision` / `svn-source` / `svn-date` commit headers. SVN copy-based tags are converted into annotated Git tags carrying copy metadata.
   - **Local dual check + remote read-back**: Walks actual Git refs without using replay caches to verify every commit signature/message and compare every versioned file's bytes plus `svn:executable` / `svn:special` (symlink) modes; after pushing, runs `git ls-remote` to verify remote branch and peeled tag SHAs item by item.

3. **Zero-Overwrite Publishing & Resumable Tasks**
   - **Safe merge into active repos**: Records the target branch tip at confirmation and publishes the merge only if the remote still points to that commit.
   - **Process file locks & checkpoint recovery**: Each run executes in an isolated working directory guarded by an OS file lock. If network access or permissions interrupt pushing or remote verification, open the run from **任务历史** (Task history) and click **重试推送** (Retry push) or **重新核对远端** (Recheck remote) without repeating SVN conversion.

4. **Glob File Exclusions & Native Git LFS Support**
   - Exclude unwanted build artifacts or temporary files on the **规则** (Rules) tab using one `glob` pattern per line (e.g., `*.tmp`, `bin/**`).
   - Enable **Git LFS** with a custom size threshold (`MiB`): the engine streams `SHA-256` digests, populates `.git/lfs/objects`, generates properly escaped `.gitattributes` rules and LFS pointer files, and uploads LFS objects during push.

5. **Shared Author Library & Zero-Plaintext Credential Vault**
   - **Author Library (`作者库`)**: Reuses `Git Name <email>` mappings across projects by SVN username. Supports bulk **导入 authors.txt** (`alice = Alice Chen <alice@example.org>`) as well as single-run overrides on the review page via **作者 ➔ 查看本次作者 ➔ 仅修改本次 ➔ 应用到本次**.
   - **Credential Library (`凭据库`)**: Manages **SVN accounts**, **Git HTTP(S) tokens**, and **Git SSH private key paths (with passphrases)**. Secrets live in **Windows Credential Manager** and are supplied at runtime through an ephemeral `127.0.0.1` loopback `AskPass` server (`<2ms`), never written to config files or passed on command lines.

6. **Toolchain Diagnostics & Headless CLI**
   - **Diagnostics (`工具诊断`)**: Checks `svn`, `git`, `git-lfs`, and optional CLI tools with version detection, installation hints, and copyable verification commands.
   - **Standalone CLI (`svn-history-to-git-cli`)**: Supports headless diagnostics (`doctor`), `TOML / JSON` config-driven migration and delta sync (`migrate`), and `Markdown / JSON / HTML` audit report export (`export-report`).

---

## Quick Start Guide

### 1. Prerequisites & Installation

1. **Install CLI tools**: Install Git and Subversion command-line tools on Windows and verify both in PowerShell:
   ```powershell
   git --version
   svn --version --quiet
   ```
   - If you use **TortoiseSVN**, enable **Command line client tools** in its installer and ensure its `bin` folder is on `PATH`. If you plan to enable Git LFS, also verify `git lfs version`.
2. **Download and launch.** Get the Windows x64 archive from [GitHub Releases](https://github.com/edisonluc/SVNHistoryToGit/releases). To produce `SVNHistoryToGit-v0.3.0-windows-amd64.zip` locally, build the `v0.3.0` tag using the instructions below. Extract the archive, keep `SVNHistoryToGit.exe` and `svn-history-to-git-cli.exe` in the same folder, and double-click **`SVNHistoryToGit.exe`**.

### 2. Walk Through a Four-Step Migration

> The screenshots use sample data to show a merge of `FieldNotes/trunk` into an existing `main` and the creation of a separate `stable` branch. Use your own repository URLs. The screenshots reflect the current source tree and may differ from the latest release.

Use the sidebar to switch between the current migration, task history, authors, and credentials. Selecting a recent task opens a preview. Choose **打开任务** (Open task) to enter that run. When the window is narrow or the sidebar is collapsed, navigation moves to the title bar.

1. **Select the SVN project**: Paste the SVN URL into **仓库或项目地址** (Repository or project URL)—expand **SVN 凭据** if authentication is needed—and click **连接** (Connect). Pick the project root in the directory tree (or select a subproject under `trunk`, a single branch, or a nested branch subproject directly), check the mainline path below the tree, and click **下一步 · Git 目标** (Next · Git target).
2. **Choose the Git repository and target branch**. Enter the Git **克隆地址** (clone URL). In **目标分支** (target branch), enter `main` to merge into that branch or an unused name such as `svn-import` to create a separate branch. Optionally fill in **仓库网页（可选）** (Repository website) or select saved **Git 凭据** (Git credentials), then click **检查目标分支并继续** (Check target branch and continue).
3. **Review the publication manifest.** The confirmation page pins the SVN revision and initially selects only the mainline. Select optional branches and tags under **选择迁移范围** (Migration scope). Check each source path and destination ref, including the base commit for an existing branch. Use **作者** (Authors) for overrides, **规则** (Rules) for exclusions and LFS, and **目录** (Directory) to set a working directory. Return to **本次发布清单** (Manifest), resolve any conflicts, and click **开始迁移** (Start migration).
4. **Monitor progress and inspect results.** The timeline tracks conversion, local verification, push, and remote verification. If **已推送，等待核对** (Pushed, awaiting verification) appears after a connection failure, use **重新核对远端** to read back the remote refs without pushing again. Once **迁移完成** (Migration complete) appears, check **已交付的引用** (Published references) for each ref's commit ID, file count, and SVN revision count (refs outside the manifest are listed under **远端其他分支和标签**). Click **打开远端仓库** (Open remote repository) to browse online, or click **复制克隆命令（PowerShell）** (Copy clone command) and run `git log --oneline` locally.

### 3. Build from Source & Run Tests

- **Build prerequisites**: Windows x64 + **Go `1.27.3+`** + **Rust `stable` (MSVC toolchain)** + **Visual Studio Build Tools** (MSVC C++ tools and Windows SDK).
- **Package the desktop app**:
  ```powershell
  .\build-desktop.ps1
  & .\dist\SVNHistoryToGit\SVNHistoryToGit.exe
  ```
  - Writes both executables to `dist/SVNHistoryToGit/` and builds `dist/SVNHistoryToGit-v<version>-windows-<GOARCH>.zip` (pass `-Go` with the full path to `go.exe` if Go is not on `PATH`). When cutting a release, keep the version identical in `Cargo.toml` and `desktop/mygo.json`, update `Cargo.lock`, and publish a GitHub release tagged `vX.Y.Z`.
- **Run automated tests & standalone CLI**:
  ```powershell
  # Integration tests require git, svn, svnadmin, svnlook, svnmucc, and git-lfs on PATH
  cargo test --locked --workspace
  go -C desktop test -buildvcs=false ./...

  # Optional. Render the six desktop screenshots with MyGo and sample data.
  $env:SVN2GIT_SCREENSHOTS = "../assets/screenshots"
  go -C desktop test -count=1 -run '^TestReadmeScreenshots$' .
  Remove-Item Env:SVN2GIT_SCREENSHOTS

  # Standalone CLI (defaults to ./.data; override with --data-dir; fast-import uses svnrdump, legacy/delta mode uses git-svn)
  cargo run --locked -p svn-history-to-git-cli -- --help
  cargo run --locked -p svn-history-to-git-cli -- doctor
  ```

---

## Troubleshooting

| Symptom | What to do |
| --- | --- |
| **Diagnostics reports a missing tool** | Open **工具诊断** (Diagnostics) from the sidebar or the **···** menu in the title bar. Standard desktop runs only need `svn` and `git`; Git LFS also requires `git lfs` and an LFS-capable remote. Follow the hint or copy the check command, then click **重新检测** (Run checks again). Reopen the app from File Explorer if an installer updated `PATH`. |
| **Selected project has no `trunk`** | Verify the selected folder in the tree. For custom layouts, expand **自定义目录布局** (Custom layout) and set **主线路径** (Mainline path) relative to the selected project, or leave it empty to migrate the selected directory itself. |
| **Destination branch or tag already exists** | An existing mainline can receive a merge. If files conflict, import to a new branch and resolve the conflicts manually. Rename or uncheck conflicting optional branches and tags on the review page. |
| **Push failed or remote verification was interrupted** | Open **任务历史** (Task history), select the run, click **打开任务** (Open task), and inspect **阶段日志与任务详情** (Stage logs). Once connectivity or permissions are restored, click **重试推送** (Retry push) or **重新核对远端** (Recheck remote). |

> **SVN vs. Git model notes**: Git does not track empty directories or arbitrary SVN properties. Migrate repositories referenced via `svn:externals` as separate projects.

---

## Project Structure

```text
SVNHistoryToGit/
├── desktop/                                     # Go + MyGo native Windows desktop client
│   ├── main.go                                  # App entry point, window lifecycle, and wizard state orchestration
│   ├── views.go / workspace.go                  # Title bar, workspace navigation, and wizard steps
│   ├── confirm.go / results.go                  # Manifest, authors, file rules, execution, and results
│   ├── authors.go / credentials.go              # Shared author library and host-matched credential manager UI
│   ├── history.go / recovery.go                 # Task history list, draft persistence, and run recovery
│   ├── diagnostics.go / about.go                # Toolchain diagnostics and About dialogs
│   ├── client.go                                # NDJSON desktop protocol client communicating with Rust CLI
│   └── mygo.json                                # Desktop package manifest (name, version, publisher, icon)
├── crates/
│   ├── svn-history-to-git-core/                 # Rust migration, verification, and storage core
│   │   └── src/
│   │       ├── guided/                          # Guided desktop engine (SVN replay, LFS pointers, verification, push)
│   │       ├── credential/                      # Windows Credential Manager vault & <2ms loopback AskPass server
│   │       ├── svn/                             # SVN tree inspector, XML log parser, and dump stream parser
│   │       ├── engine/                          # Standalone CLI fast-import and git-svn compatibility/delta engines
│   │       ├── git_ops/                         # Git ref operations, tree verifier, and audit report exporters
│   │       ├── storage/                         # SQLite task metadata, shared author book, and structured logs
│   │       └── doctor.rs                        # External toolchain probing and remediation hints
│   └── svn-history-to-git-cli/                  # Desktop protocol server & headless CLI (doctor / migrate / export-report)
├── assets/screenshots/                          # Migration wizard and workspace screenshots
├── build-desktop.ps1                            # One-step Windows build and release packaging script
├── Cargo.toml                                   # Rust workspace manifest and unified version
└── LICENSE                                      # MIT License
```

---

## Security & Local Data Storage

- **100% Direct Local Execution**: All SVN reads and Git pushes connect directly from your machine to your repositories—**no relay servers, telemetry, or analytics SDKs**. Saved passwords, tokens, and SSH key passphrases reside in **Windows Credential Manager**, and persisted manifests automatically reject inline secret URL parameters.
- **Data Directory & Upgrade Compatibility**: Desktop history, drafts, and shared authors default to `%APPDATA%\SVNHistoryToGit` (override with `SVN_HISTORY_TO_GIT_DATA_DIR` before launch). When upgrading from `v0.1.0`, an existing `%APPDATA%\SVN2Git` directory (or `SVN2GIT_DATA_DIR`) continues to work automatically if the new default path has not been created yet, with the new variable taking precedence.

---

## License

Released under the **[MIT License](./LICENSE)**:
- ✅ Free for personal, open-source, and commercial or internal enterprise use, modification, and distribution;
- 📄 See [LICENSE](./LICENSE) for the full text.
