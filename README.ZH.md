# ttt 简体中文版（个人 fork）

基于上游 ttt v1.9.0（MIT）的本地汉化构建，**不修改原 ttt.exe**。

## 使用

    ttt-zh          # 中文版
    ttt             # 原版（英文）

- 二进制：`C:\Users\lzhl\scoop\apps\ttt\current\ttt-zh.exe`
- 入口：`C:\Users\lzhl\scoop\shims\ttt-zh`（scoop shim）
- 源码：`C:\Users\lzhl\ttt-zh-src`（git 仓库，含 1 个汉化 commit）
- Go 工具链：`C:\Users\lzhl\tools\go`（便携版 1.25.4）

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

## 未汉化（有意留白，属 A2 范围）

- 对话框正文长句、欢迎页文案
- 设置对话框内的大段说明文字
- LSP / Git / 插件返回的动态消息与错误
- 文件类型名、语言标签

## 原理

- 新增 `internal/i18n`：`T()` 精确查表，缺 key 回落英文（动态内容如文件名、分支名原样通过）。
- 在渲染汇聚点挂接，改 10 个文件覆盖大面积 UI：
  - `ui/contextmenu_widget.go`（所有右键/菜单下拉）
  - `widgets/dialog.go`（对话框标题与按钮）
  - `ui/selectdialog_widget.go` + `palette_help.go`（命令面板）
  - `command/registry.go`（新增 `Display` 字段，保留英文 `Title` 用于搜索）
  - `app/widgets.go`（菜单栏、面板标签）
  - `app/eventloop.go`（状态栏）
  - `ui/menubar_widget.go`（改用 `textwidth` 计算宽度，修复中文双宽字符重叠）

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
