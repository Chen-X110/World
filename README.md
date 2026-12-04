# 世界OL · 原生 iOS / Windows 重写工程 (`E:\Project\World`)

## 目录说明
- `E:\Project\World\tools\`：便携版 Go 1.27.4 / Git / JRE 21 / jadx 1.5.7（全放 E 盘，不污染系统与 C 盘）
- `E:\Project\World\src\`：Go (Ebitengine Metal/DirectX) + 极薄 iOS Swift 壳 + GitHub Actions 自动打包工作流
- `E:\Project\World\src\assets_pack\`：官方包 v37.1 全套视听美术资源 + 34 个 base 兜底动画 + base 全量离线 `bundle/` 与 `gm/`
- `E:\Project\World\src\mods\rules.json`：个人二开覆盖配置
- `E:\Project\World\dist\worldol-desktop.exe`：Windows 原生 DirectX 60FPS 调试端（可双击 `E:\Project\World\run-desktop.bat` 运行）

## 云端编译原生 ARM64 `.ipa`（供 Sideloadly 安装）
1. 在 GitHub 上新建一个**私有仓库**（例如 `worldol-native-ios`）。
2. 在 PowerShell 中执行（不向任何第三方提供密码，使用 GitHub 网页登录或个人 Token）：
```powershell
. E:\Project\World\tools\env.ps1
cd E:\Project\World\src
git remote add origin https://github.com/<你的GitHub用户名>/<仓库名>.git
git push -u origin main
```
3. 打开 GitHub 仓库的 **Actions** 页，等待 `Build Native iOS IPA`（约 3~5 分钟）变绿，在页面底部的 **Artifacts** 下载 `WorldOL-Native-iOS-IPA`，解压后拖进 **Sideloadly** 即可装入 iPhone 体验原生 60FPS Metal 画面！
