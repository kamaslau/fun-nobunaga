# Nobu14 Stabilizer

[![License: AGPL-3.0](https://img.shields.io/github/license/kamaslau/fun-nobunaga)](LICENSE)
[![Platform: Windows](https://img.shields.io/badge/platform-Windows-0078D6?logo=windows&logoColor=white)](https://www.microsoft.com/windows)
[![Language: Go](https://img.shields.io/badge/language-Go-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Release size](https://img.shields.io/badge/release%20size-2.73%20MB-blue)](https://github.com/kamaslau/fun-nobunaga/releases/latest)
[![Release](https://img.shields.io/github/v/release/kamaslau/fun-nobunaga)](https://github.com/kamaslau/fun-nobunaga/releases)
[![Last commit](https://img.shields.io/github/last-commit/kamaslau/fun-nobunaga)](https://github.com/kamaslau/fun-nobunaga/commits/main)

**[中文](#中文)** · **[English](#english)**

![Nobunaga's Ambition: Souzou](docs/images/steam-souzou-header.jpg)
![Nobunaga's Ambition: Souzou Power Up Kit](docs/images/steam-power-up-kit-header.jpg)

## 中文

### 解决什么问题

《信长之野望 14：创造 威力加强版》（Nobunaga's Ambition: Souzou with Power Up
Kit，Steam 应用 292990，[游戏商店页](https://store.steampowered.com/app/292990/NOBUNAGAS_AMBITION_Souzou/)，[威力加强版商店页](https://store.steampowered.com/app/344120/Nobunagas_Ambition_Souzou_Power_Up_Kit/)）在**全屏启动时会崩溃**：进入 CG 转 3D 的过程中，在
`NOBU14PK.exe+0x7a73a` 发生空指针写入（`0xC0000005`）。只要游戏在菜单界面之后
手动切换为全屏，就可以稳定运行，因此崩溃只发生在“启动即全屏”这一条路径上。

本项目是一个**单文件、零依赖的 Windows 小工具**，用于在每次启动时自动写入一组
经过验证的窗口显示配置，使游戏以窗口模式 1920×1080 启动，绕开这个启动崩溃。
它只依赖 Go 标准库，无需安装任何运行时。

### 使用方法

1. **下载最新版本**：前往
   [GitHub Releases](https://github.com/kamaslau/fun-nobunaga/releases/latest)，
   在 Assets 中下载最新的免安装可执行程序 `Nobu14 Stabilizer.exe`。它是单文件
   工具，下载后即可使用，无需安装任何运行时。
2. **双击运行**：把 `Nobu14 Stabilizer.exe` 放到任意目录，在文件管理器中直接
   双击。程序会打开交互式菜单，默认选中选项 1（`apply`），直接按 Enter 确认，
   等待输出 `SUCCESS` 即完成设置。

由于双击后工具会最多等待启动器 180 秒，两种使用顺序都可以：

- **先点 Steam 的 Play**，等启动器出现后再双击并按 Enter；
- 或者**先双击按 Enter**，工具进入等待状态后再启动游戏，180 秒内出现启动器即可。

若系统弹出用户账户控制（UAC）或 SmartScreen 提示，确认文件来源可信后再放行。

#### 命令行模式

命令行模式适合需要精确控制、自动化执行或查看状态等场景。可用命令如下：

```
Nobu14 Stabilizer.exe           交互式菜单
Nobu14 Stabilizer.exe apply     等待启动器，然后写入稳定设置
Nobu14 Stabilizer.exe clean     恢复原始的全局设置
Nobu14 Stabilizer.exe status    显示当前设置
Nobu14 Stabilizer.exe version   打印版本
Nobu14 Stabilizer.exe all       先 clean，再 apply
Nobu14 Stabilizer.exe --game <path>  指定 NOBU14PK.exe 路径
```

未指定 `--game` 时，工具会按 `NOBU14_GAME_PATH`、Steam 库、默认安装路径的顺序自动查找 `NOBU14PK.exe`。

> **注意（PowerShell）**：文件名含空格（`Nobu14 Stabilizer.exe`）。在
> PowerShell 中调用时，必须用引号包裹整个文件名，并配合 `&` 调用符或使用完整
> 路径，例如：
>
> ```powershell
> # 在 dist 目录下调用
> & ".\Nobu14 Stabilizer.exe" version
>
> # 或在任意目录使用完整路径
> & "C:\Users\kamas\Apps\fun-nobunaga\dist\Nobu14 Stabilizer.exe" version
> ```
>
> 若省略引号，PowerShell 会把 `Nobu14` 拆出来当作命令名，报“术语 'Nobu14' 不会
> 被识别为 cmdlet、函数、脚本文件或可执行程序的名称”。另外 PowerShell 默认不从
> 当前目录搜索可执行文件，相对路径需带 `.\` 前缀。

工作流：

1. 在 Steam 中点击 **Play**，等待启动器出现。
2. 运行 `Nobu14 Stabilizer.exe apply`，等待 `SUCCESS`。
3. 启动游戏，它会以 1920×1080 窗口模式启动。
4. 可选：开始选单加载后，进入 **开始选单 → 各种设定 → 环境设定 → 视窗模式 →
   全视窗**，即可切全屏游玩且不崩溃。

### 更多参考

构建、测试、CI、项目结构、背景信息见 [.agents/agents.md](.agents/agents.md)；
Windows 分发与签名流程见
[.agents/skills/distribution/SKILL.md](.agents/skills/distribution/SKILL.md)；
贡献与问题报告模板见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## English

### Problem solved

Nobunaga's Ambition: Souzou with Power Up Kit (Steam app 292990, [game store
page](https://store.steampowered.com/app/292990/NOBUNAGAS_AMBITION_Souzou/),
[Power Up Kit store page](https://store.steampowered.com/app/344120/Nobunagas_Ambition_Souzou_Power_Up_Kit/))
**crashes when it starts in fullscreen**: during the CG-to-3D hand-off, a NULL
write occurs at `NOBU14PK.exe+0x7a73a` (`0xC0000005`). Switching to fullscreen
manually after the menu loads runs stably, so the crash only affects the "start
in fullscreen" path.

This project is a **single-file, zero-dependency Windows utility** that writes a
set of verified windowed display settings on every launch, starting the game in
windowed mode at 1920x1080 and avoiding that startup crash. It uses only the Go
standard library and requires no runtime.

### Usage

1. **Download the latest version**: go to the
   [GitHub Releases](https://github.com/kamaslau/fun-nobunaga/releases/latest) page
   and download the latest portable executable `Nobu14 Stabilizer.exe` from Assets.
   It is a single-file tool and needs no runtime to run.
2. **Run by double-click**: place `Nobu14 Stabilizer.exe` in any directory and
   double-click it in the file manager. The program opens the interactive menu with
   option 1 (`apply`) selected by default; press Enter to confirm and wait for
   `SUCCESS`.

Since the tool waits up to 180 s for the launcher after it starts, either order works:

- **Click Steam's Play first**, wait for the launcher, then double-click and press
  Enter;
- or **double-click and press Enter first**, let the tool enter its wait state, then
  start the game — the launcher will be picked up within 180 s.

If a User Account Control (UAC) or SmartScreen prompt appears, confirm the file
source is trusted before allowing it to run.

#### Command-line mode

Command-line mode is for scenarios that need precise control, automation, or status
checks. Available commands:

```
Nobu14 Stabilizer.exe           interactive menu
Nobu14 Stabilizer.exe apply     wait for launcher, then write stable settings
Nobu14 Stabilizer.exe clean     restore original machine-wide settings
Nobu14 Stabilizer.exe status    show current settings
Nobu14 Stabilizer.exe version   print version
Nobu14 Stabilizer.exe all       clean, then apply
Nobu14 Stabilizer.exe --game <path>  override NOBU14PK.exe path
```

Without `--game`, the tool locates `NOBU14PK.exe` in order: `NOBU14_GAME_PATH`,
Steam libraries, then the default install path.

> **Note (PowerShell)**: the filename contains a space (`Nobu14 Stabilizer.exe`).
> In PowerShell, always quote the entire filename and use the `&` call operator or a
> full path, for example:
>
> ```powershell
> # Invoke from the dist directory
> & ".\Nobu14 Stabilizer.exe" version
>
> # Or use the full path from any directory
> & "C:\Users\kamas\Apps\fun-nobunaga\dist\Nobu14 Stabilizer.exe" version
> ```
>
> Without quotes, PowerShell splits `Nobu14` into a command name and reports that
> the term 'Nobu14' is not recognized as a cmdlet, function, script file, or
> executable. PowerShell also does not search the current directory for executables
> by default, so relative paths need the `.\` prefix.

Workflow:

1. Click **Play** in Steam and wait for the launcher.
2. Run `Nobu14 Stabilizer.exe apply`, wait for `SUCCESS`.
3. Start the game; it launches windowed at 1920x1080.
4. Optional: after the start menu loads, navigate to **Start Menu → Settings →
   Display Settings → Window Mode → Full Window** to play in fullscreen safely.

### Further reference

Build, test, CI, layout, and background details live in
[.agents/agents.md](.agents/agents.md); the Windows distribution and signing
procedure lives in
[.agents/skills/distribution/SKILL.md](.agents/skills/distribution/SKILL.md);
contribution and report templates live in
[CONTRIBUTING.md](CONTRIBUTING.md).
