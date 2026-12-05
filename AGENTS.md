# 世界OL（WorldOL）原生 60FPS 重写开发铁律

本项目位于 `E:\Project\World\src`（完整工作目录 `E:\Project\World\`），目标是用 Go + Ebiten 原生重写 ARM64 iOS（Metal）与 Windows（DirectX）60FPS 端，实现与 `base.apk.1.1` 及官版 100% 视觉与玩法还原，同时提供可热配的 `mods/` 二开架构。

## 必须遵守的 5 条核心约束

1. **源码级 1:1 翻译，严禁凭印象脑补**
   - 修改或实现任何界面、渲染、布局、动画、数值公式或交互逻辑前，**必须先查阅** `E:\Project\World\reverse\dex_src\sources\com\hz\` 对应的反编译 Java 源码（如 `GameMap.java`、`WorldMap.java`、`UIHandler.java`、`UIAction.java`、`GContainer.java`、`GameSprite.java`、`Battle.java`、`PlayerLayer.java`）。
   - 严格对照源码中的 `.ui` 文件 ID、控件事件号（`EventType`）、控件显隐条件与计算公式翻译到 Go；**禁止自创通用弹窗、禁止猜测坐标与颜色**。

2. **全量界面走官版 `.ui` 引擎（LiveUI）**
   - 所有功能界面必须直接加载 `assets_pack/ui/*.ui` 原文件与 `assets_pack/common/` 原图，通过 `pkg/client/renderer/live_ui.go` 渲染与命中事件。
   - 二级交互统一走官版弹窗栈（`14.ui` 二次确认、`15.ui` 富文本详情、`16.ui` 快捷选项菜单），并保持三级 HiDPI 文字分层渲染（世界层 → 主 UI 层 → 二级弹窗层）避免文字穿透；支持真实垂直滚动条与 `/cRRGGBB.../p` 富文本变色。

3. **严禁写死演示假数据**
   - 物品、装备、任务、技能、怪物、宠物、商店、称号、日常与世界地图全部直接从 `E:\Project\World\src\assets_pack\bundle\data\releases\2026.11.29.1\` 读取真实官方 JSON/二进制数据表，玩家状态统一持久化至 `saves/save.json`。

4. **交付前必须视觉截图验收 + 编译测试全绿**
   - 每次涉及 UI、地图、NPC、动画或渲染的改动，提交前必须：
     1. 通过真实渲染截出原生端画面 PNG 并用 `read_file` 肉眼核对（检查无重叠、无穿字、无残缺、无黑块）；
     2. 必要时通过只读 ADB 截取 MuMu 中运行的 `base.apk.1.1` 同屏画面进行双图并排对比；
     3. 运行 `go test ./pkg/...`、`go build -o E:\Project\World\dist\worldol-desktop.exe ./cmd/desktop` 与 `go build ./mobile` 全部通过后再提交。

5. **逐模块 100% 闭环 & 路径与合规边界**
   - 按模块逐个打穿（含全部子标签页、二级弹窗与真实数据闭环），禁止摊大饼做半成品外壳。
   - 所有源码、便携工具链（`E:\Project\World\tools\env.ps1`）、临时脚本与构建产物均保持在 `E:\Project\World\` 下，绝不污染 C 盘。
   - 原始 APK 只读不修改；绝不尝试破解或绕过官方 v37.1 加密 PNG（`AF 1B B1 FA` DRM）。
