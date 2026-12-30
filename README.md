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

```
Nobu14 Stabilizer.exe           交互式菜单
Nobu14 Stabilizer.exe apply     等待启动器，然后写入稳定设置
Nobu14 Stabilizer.exe clean     恢复原始的全局设置
Nobu14 Stabilizer.exe status    显示当前设置
Nobu14 Stabilizer.exe version   打印版本
Nobu14 Stabilizer.exe all       先 clean，再 apply
```

工作流：

1. 在 Steam 中点击 **Play**，等待启动器出现。
2. 运行 `Nobu14 Stabilizer.exe apply`（或双击后按 Enter，默认选项 1），等待
   `SUCCESS`。
3. 启动游戏，它会以 1920×1080 窗口模式启动。
4. 可选：开始选单加载后，进入 **开始选单 → 各种设定 → 环境设定 → 视窗模式 →
   全视窗**，即可切全屏游玩且不崩溃。

工具可以在 Steam 启动前先打开；它会最多等待启动器 180 秒。启动器每次启动都会
重置显示值，因此每次开游戏都要重复第 2 步，游戏内选择的全视窗也会在下次启动
时丢失。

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

```
Nobu14 Stabilizer.exe           interactive menu
Nobu14 Stabilizer.exe apply     wait for launcher, then write stable settings
Nobu14 Stabilizer.exe clean     restore original machine-wide settings
Nobu14 Stabilizer.exe status    show current settings
Nobu14 Stabilizer.exe version   print version
Nobu14 Stabilizer.exe all       clean, then apply
```

Workflow:

1. Click **Play** in Steam and wait for the launcher.
2. Run `Nobu14 Stabilizer.exe apply` (or double-click and press Enter — option 1
   is the default), wait for `SUCCESS`.
3. Start the game; it launches windowed at 1920x1080.
4. Optional: after the start menu loads, navigate to **Start Menu → Settings →
   Display Settings → Window Mode → Full Window** to play in fullscreen safely.

The tool can be started before Steam; it waits up to 180 s for the launcher. The
launcher resets display values on every start, so step 2 must be repeated each
session and the in-game Full Window choice is lost on the next launch.

### Further reference

Build, test, CI, layout, and background details live in
[.agents/agents.md](.agents/agents.md); the Windows distribution and signing
procedure lives in
[.agents/skills/distribution/SKILL.md](.agents/skills/distribution/SKILL.md);
contribution and report templates live in
[CONTRIBUTING.md](CONTRIBUTING.md).
