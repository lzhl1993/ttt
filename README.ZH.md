# ttt 简体中文版（非官方衍生版）

上游项目：[eugenioenko/ttt](https://github.com/eugenioenko/ttt)（MIT）。本仓库是 v1.9.0 的简体中文衍生版，
与上游作者无隶属关系，改动清单见 [NOTICE](NOTICE)。

构建产物与上游**并行安装、互不影响**：中文版可执行文件名为 `ttt-zh`。

## 安装

### 下载预编译版本（推荐）

从 [Releases](https://github.com/lzhl1993/ttt/releases) 取对应平台的文件：

| 平台 | 文件 |
| --- | --- |
| Windows x64 | `ttt-zh-windows-amd64.exe` |
| Windows ARM64 | `ttt-zh-windows-arm64.exe` |
| Linux x64 | `ttt-zh-linux-amd64` |
| Linux ARM64 | `ttt-zh-linux-arm64` |
| macOS Intel | `ttt-zh-darwin-amd64` |
| macOS Apple Silicon | `ttt-zh-darwin-arm64` |

Linux / macOS 一行安装：

```sh
ver=1.9.0-zh
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m); case $arch in x86_64) arch=amd64;; aarch64|arm64) arch=arm64;; esac
mkdir -p ~/.local/bin
curl -fL "https://github.com/lzhl1993/ttt/releases/download/v${ver}/ttt-zh-${os}-${arch}" -o ~/.local/bin/ttt-zh
chmod +x ~/.local/bin/ttt-zh
```

校验：

```sh
curl -fLO https://github.com/lzhl1993/ttt/releases/latest/download/checksums-zh.txt
sha256sum -c checksums-zh.txt --ignore-missing
```

### 从源码构建

```sh
git clone https://github.com/lzhl1993/ttt.git
cd ttt && git checkout zh
./build-zh.sh          # 需要 Go 1.25
./ttt-zh.exe --version # ttt v1.9.0-zh
```

### 与上游共存

中文版可执行文件名为 `ttt-zh`，与上游的 `ttt` **互不冲突**，可同时安装：

    ttt-zh          # 中文版
    ttt             # 原版（英文，需另行安装）

Windows + scoop 场景下，把 `ttt-zh.exe` 放到 `scoop\apps\ttt\current\`，再在 `scoop\shims\` 放一个指向它的 shim 即可（`scoop update ttt` 只覆盖 `ttt.exe`，不会动 `ttt-zh.exe`）。

## 已汉化范围

| 区域 | 状态 |
|---|---|
| 菜单栏（文件/编辑/选择/视图/选项/帮助） | ✅ |
| 菜单下拉项、子菜单（含选项/差异/Git 文件） | ✅ |
| 右键菜单、标签页右键菜单 | ✅ |
| 命令面板标题 + 拼音/英文双向搜索 | ✅ |
| 命令面板帮助条目与描述 | ✅ |
| 对话框标题与按钮 | ✅ |
| 侧边栏/底部面板标签（资源管理器、查找、更改、终端…） | ✅ |
| 状态栏（行/列、空格/制表符、光标数） | ✅ |
| 快捷键帮助对话框标题 | ✅ |
| 设置标签页（6 个分类 + 全部字段/分区/枚举选项/按钮） | ✅ |
| 快捷键窗口（列表、底部按钮、搜索占位符、按键提示） | ✅ |
| 关于对话框（标题、版本/网站/GitHub 行） | ✅ |
| 欢迎页（命令、收藏/最近分区、"第 N–M 项，共 K 项"、底部提示） | ✅ |
| 确认对话框正文（保存/删除/覆盖/放弃等模板句） | ✅ |
| 侧边栏空态（无更改、无符号、无结果、无输出、无问题） | ✅ |
| 搜索面板占位符（查找/替换/包含/排除） | ✅ |
| 插件面板（精选/已安装/搜索插件/加载中） | ✅ |

## 未汉化（有意留白）

- LSP / Git / 插件返回的动态消息与错误正文（来自外部工具，如 `err.Error()`）
- 集成终端里的 shell 输出与提示符
- 主题名、语言/文件类型名、快捷键名称
- diff 状态提示里的工具原文（如 `xxx has merge conflicts; diff closed`）
- 第三方插件注册的命令标题（插件自己带的英文）

## 原理

- 新增 `internal/i18n`：`T()` 精确查表，缺 key 回落英文（动态内容如文件名、分支名原样通过）。
- 在渲染汇聚点挂接，改 10 个文件覆盖大面积 UI：
  - `ui/contextmenu_widget.go`（所有右键/菜单下拉）
  - `widgets/dialog.go`（对话框标题与按钮）
  - `ui/selectdialog_widget.go` + `palette_help.go`（命令面板）
  - `command/registry.go`（新增 `Display` 字段，保留英文 `Title` 用于搜索）
  - `app/widgets.go`（菜单栏、面板标签）
  - `app/eventloop.go`（状态栏）
  - `app/settings_view.go`（设置页字段/分区/枚举/状态）
  - `ui/keybindings_widget.go`（快捷键窗口）
  - `widgets/keyvaluelist.go`（关于框、帮助表）
  - `app/welcome.go` + `ui/welcome_view.go`（欢迎页）
  - `widgets/tree.go`（空态文本）
  - `ui/menubar_widget.go`、`widgets/dialog.go`、`ui/keybindings_widget.go`、`widgets/tree.go`
    改用 `textwidth` 计算宽度，修复中文双宽字符重叠/截断

## 主题

除内置主题外，编译时额外打包了 **63 个从 opencode 移植的主题**（`internal/config/themes/oc-*.json`），
在「切换主题」里搜索 `oc-` 即可看到，例如：

| 名称 | 说明 |
|---|---|
| `oc-opencode` / `oc-opencode-light` | opencode 默认主题（深/浅） |
| `oc-tokyonight` / `-light` | Tokyo Night |
| `oc-catppuccin`、`-frappe`、`-macchiato` | Catppuccin 系列 |
| `oc-gruvbox`、`oc-nord`、`oc-one-dark`、`oc-dracula`、`oc-solarized`、`oc-kanagawa`、`oc-everforest`、`oc-github`、`oc-monokai`、`oc-rosepine`、`oc-matrix`、`oc-synthwave84`、`oc-zenburn`、`oc-vercel` 等 | 均带 light 变体 |

主题由 `scripts/opencode-themes.py` 从 opencode 二进制中提取后转换成 ttt 格式：

    python scripts/opencode-themes.py <输出目录>

注意：ttt 自带测试要求主题**不得设置** `terminal.background`（保持终端透明），脚本已处理。

## 构建参数（重要）

界面语言通过链接期变量控制，默认是**英文**，与上游完全一致（上游测试因此可以原样通过）：

    go build ./cmd/ttt                                   # 英文
    go build -ldflags "-X github.com/eugenioenko/ttt/internal/i18n.Lang=zh-CN" ./cmd/ttt   # 中文

`./build-zh.sh` 已自动带上该参数，产出 `ttt-zh.exe`。
运行时可用环境变量覆盖：`TTT_LANG=zh-CN ttt-zh`。

## 重新构建

    cd C:\Users\lzhl\ttt-zh-src
    ./build-zh.sh
    cp ttt-zh.exe C:/Users/lzhl/scoop/apps/ttt/current/ttt-zh.exe

## 上游升级

    cd C:\Users\lzhl\ttt-zh-src
    git fetch --tags && git checkout <新版本tag> && git cherry-pick <汉化commit>
    ./build-zh.sh

若上游改动导致冲突，主要冲突点：`command.Command` 结构体、命令面板过滤、菜单栏宽度计算。

## 注意

`scoop update ttt` 只覆盖 `ttt.exe`，`ttt-zh.exe` 与 shim 会保留，但版本会与新 `ttt.exe` 脱节，升级后需按上文重新构建。
