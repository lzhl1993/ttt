// Package i18n provides a compile-time string table used by the UI layers.
//
// Lookups are case-sensitive and exact; anything missing falls back to the
// original English text so that dynamic content (file names, branches, LSP
// messages) passes through untouched.
package i18n

import (
	"fmt"
	"os"
	"strings"
)

// Lang is the active language. Empty means English, i.e. the upstream default,
// so building without flags (and the upstream test suite) is unaffected.
//
// The Chinese build sets it at link time:
//
//	go build -ldflags "-X github.com/eugenioenko/ttt/internal/i18n.Lang=zh-CN"
//
// TTT_LANG overrides it at runtime.
var Lang = ""

func init() {
	if v := os.Getenv("TTT_LANG"); v != "" {
		Lang = v
	}
}

// Enabled reports whether translations should be applied.
func Enabled() bool { return Lang == "zh-CN" }

// T translates s (menu labels, dialog titles, command titles, panel names).
func T(s string) string {
	if !Enabled() || s == "" {
		return s
	}
	if v, ok := zhCN[s]; ok {
		return v
	}
	// Menu entries are built as "Menu: " + name.
	if rest, ok := strings.CutPrefix(s, "Menu: "); ok {
		return MenuTitle(rest)
	}
	return s
}

// TBtn translates a dialog/menu button label that may carry a "&" mnemonic.
func TBtn(s string) string {
	if !Enabled() {
		return s
	}
	if rest, ok := strings.CutPrefix(s, "&"); ok {
		return "&" + T(rest)
	}
	return T(s)
}

// Message translates a dialog body. Bodies are often assembled with dynamic
// parts (file names, buffer names), so besides exact lookups a few known
// sentence templates are recognized.
func Message(s string) string {
	if !Enabled() {
		return s
	}
	if v, ok := zhCN[s]; ok {
		return v
	}
	type rule struct{ prefix, suffix, format string }
	rules := []rule{
		{"Save changes to ", "?", "是否保存对 %s 的更改？"},
		{"Delete ", "?", "确定删除 %s 吗？"},
		{"Discard unsaved changes to ", "?", "放弃对 %s 的未保存更改？"},
		{"Remove plugin \"", "\"?", "要移除插件 \"%s\" 吗？"},
		{"", " already exists. Replace it?", "%s 已存在，要替换吗？"},
		{"", " is read-only. Overwrite anyway?", "%s 为只读文件，仍要覆盖吗？"},
		{"", " was modified on disk. Overwrite with your version?", "%s 已在磁盘上被修改，要用你的版本覆盖吗？"},
	}
	for _, r := range rules {
		if r.prefix != "" && r.suffix != "" {
			if len(s) > len(r.prefix)+len(r.suffix) && strings.HasPrefix(s, r.prefix) && strings.HasSuffix(s, r.suffix) {
				return fmt.Sprintf(r.format, s[len(r.prefix):len(s)-len(r.suffix)])
			}
			continue
		}
		if r.suffix != "" && strings.HasSuffix(s, r.suffix) && len(s) > len(r.suffix) {
			return fmt.Sprintf(r.format, s[:len(s)-len(r.suffix)])
		}
	}
	return s
}

// MenuTitle builds the palette title for a menu-bar dropdown.
func MenuTitle(name string) string {
	if Enabled() {
		return "菜单：" + name
	}
	return "Menu: " + name
}

var zhCN = map[string]string{ // ---- menu bar ----
	"File": "文件", "Edit": "编辑", "Selection": "选择", "View": "视图",
	"Options": "选项", "Help": "帮助",

	// ---- panels / sidebar ----
	"Terminal": "终端", "Diagnostics": "诊断", "References": "引用", "Output": "输出",
	"Explore": "资源管理器", "Find": "查找", "Changes": "更改", "Outline": "大纲",
	"About": "关于", "Actions": "操作", "Settings": "设置", "Keybindings": "快捷键",

	// ---- file menu ----
	"New File": "新建文件", "Save": "保存", "Save As...": "另存为…",
	"Open Folder": "打开文件夹", "Open Folder…": "打开文件夹…",
	"Add Folder": "添加文件夹", "Open Workspace": "打开工作区",
	"Save Workspace": "保存工作区", "Close Workspace": "关闭工作区",
	"Open PR Diff": "打开 PR 差异", "Quit": "退出",
	"Open File": "打开文件", "Open": "打开", "Close": "关闭", "Close All": "全部关闭",
	"Close Others": "关闭其他", "Close All Saved": "关闭所有已保存",
	"New Folder": "新建文件夹", "New Terminal": "新建终端",
	"Close All Terminals": "关闭所有终端", "Close Panel": "关闭面板",

	// ---- edit menu ----
	"Undo": "撤销", "Redo": "重做", "Cut": "剪切", "Copy": "复制", "Paste": "粘贴",
	"Replace": "替换", "Delete": "删除", "Rename": "重命名", "Install": "安装",
	"Uninstall": "卸载", "Update": "更新", "Update All": "全部更新",
	"Refresh": "刷新", "Apply": "应用", "Cancel": "取消", "Stage": "暂存",
	"Unstage": "取消暂存", "Discard Changes": "放弃更改", "Pull": "拉取",
	"Push": "推送", "Sync": "同步", "Clone Repository…": "克隆仓库…",

	// ---- selection menu ----
	"Select All": "全选", "Add Next Occurrence": "添加下一个匹配",
	"Select All Occurrences": "选择所有匹配", "Undo Last Cursor": "撤销上一个光标",

	// ---- view menu ----
	"Command Palette": "命令面板", "Quick Open": "快速打开",
	"Go to Line": "跳转到行", "Go to File": "跳转到文件",
	"Toggle Sidebar": "切换侧边栏", "Toggle Terminal": "切换终端",
	"Move Panel Left": "面板左移", "Move Panel Right": "面板右移",
	"Dock Bottom": "停靠到底部", "Dock Right": "停靠到右侧",
	"Move Tab Left": "标签左移", "Move Tab Right": "标签右移",

	// ---- options submenu ----
	"Word Wrap": "自动换行", "Word wrap": "自动换行",
	"Line Numbers": "行号", "Line numbers": "行号",
	"Syntax Highlight": "语法高亮", "Syntax highlight": "语法高亮",
	"Git Gutter": "Git 标记栏", "Git gutter": "Git 标记栏",
	"Diff Word Wrap": "差异视图自动换行", "Diff word wrap": "差异视图自动换行",
	"Diff mode": "差异模式", "Diff context": "差异上下文",
	"Diff View": "差异视图", "Diff Views": "差异视图",
	"Split": "分栏", "Unified": "统一", "Compact": "紧凑",
	"Changes Only": "仅更改", "Full File": "完整文件",
	"High Contrast": "高对比度", "High contrast diffs": "高对比度差异",
	"Emphasize Collapsed Rows":      "强调折叠行",
	"Emphasize collapsed diff rows": "强调折叠的差异行",
	"Diff gutter highlight":         "差异标记栏高亮",
	"Diff gutter signs":             "差异标记栏符号",
	"Diff scrollbar git marks":      "差异滚动条 Git 标记",
	"Colored Gutter Numbers":        "彩色行号", "Colored Gutter Signs": "彩色标记",
	"Colored diff gutter numbers": "彩色差异行号",
	"Colored diff gutter signs":   "彩色差异标记",
	"Gutter Highlight":            "标记栏高亮", "Gutter Signs": "标记栏符号",
	"Gutter Style": "标记栏样式", "Gutter style": "标记栏样式",
	"Scrollbar Git Marks": "滚动条 Git 标记", "Scrollbar git marks": "滚动条 Git 标记",
	"Scrollbar glyphs":  "滚动条字形",
	"Dim staged colors": "弱化已暂存颜色", "Git status colors": "Git 状态颜色",
	"Show trailing newline":    "显示行尾换行符",
	"Trim trailing whitespace": "删除行尾空白",
	"Insert final newline":     "插入末尾换行",
	"Format on save":           "保存时格式化", "Format Document (LSP)": "格式化文档 (LSP)",
	"Format Document (External)":           "格式化文档 (外部)",
	"Format Document (External Formatter)": "格式化文档 (外部格式化器)",
	"Format Selection":                     "格式化选区",
	"Tab size":                             "制表符宽度", "Insert spaces": "插入空格",
	"Auto Indent": "自动缩进", "Auto indent": "自动缩进",
	"Auto Dedent": "自动取消缩进", "Auto dedent": "自动取消缩进",
	"Bracket Colors": "括号配色", "Bracket pair colors": "括号配对配色",
	"Cursor style": "光标样式", "Bar (steady)": "竖线（常亮）",
	"Bar (blinking)": "竖线（闪烁）", "Block (steady)": "方块（常亮）",
	"Block (blinking)": "方块（闪烁）", "Underline (steady)": "下划线（常亮）",
	"Underline (blinking)": "下划线（闪烁）",
	"Border Style":         "边框样式", "Border style": "边框样式",
	"Theme": "主题", "Icons": "图标", "File Icons": "文件图标", "Font Icons": "字体图标",
	"Nerd Font": "Nerd 字体", "Legacy Computing": "传统字符", "None": "无",
	"Spaces": "空格", "Tabs": "制表符", "Shell": "Shell", "List": "列表", "Tree": "树形",
	"File view": "文件视图", "Git Files": "Git 文件", "Blocks": "方块", "Chevron: collapsed": "箭头：折叠",
	"Chevron: expanded": "箭头：展开",
	"Menu bar":          "菜单栏", "Menu Bar": "菜单栏",
	"Indentation": "缩进", "Source": "源", "Base": "基准",
	"Hidden files": "隐藏文件", "Git-ignored files": "Git 忽略的文件",
	"Reveal active file":          "定位当前文件",
	"Recent folder history":       "最近文件夹记录",
	"Welcome page in home folder": "在主目录显示欢迎页",
	"Show Save All & Quit button": "显示“全部保存并退出”按钮",
	"Debug mode":                  "调试模式", "Enable plugins": "启用插件",
	"Enable completion": "启用补全", "Suggest as you type": "输入时提示",
	"Signature help": "签名帮助", "Transparent BG": "透明背景",
	"Transparent background": "透明背景", "Focus editor on open": "打开时聚焦编辑器",
	"Wrap width": "换行宽度", "Wrap Lines": "自动换行", "Debounce (ms)": "防抖 (毫秒)",
	"Scrollback": "回滚行数", "LSP Code Assist": "LSP 代码辅助",
	"LSP Hover": "LSP 悬停提示", "Continue": "继续",

	// ---- workspace / explorer menu ----
	"Copy Path": "复制路径", "Copy Absolute Path": "复制绝对路径",
	"Copy Relative Path":     "复制相对路径",
	"Reveal in Explorer":     "在资源管理器中显示",
	"Reveal in File Manager": "在文件管理器中显示",
	"Collapse All":           "全部折叠", "Expand All": "全部展开",
	"Collapse All Files": "折叠所有文件", "Expand All Files": "展开所有文件",
	"Add to Favorites": "添加到收藏", "Remove from Favorites": "从收藏移除",
	"Remove from Workspace": "从工作区移除", "Clear Results": "清除结果",
	"Open Changes": "打开更改", "Open Current Changes": "打开当前更改",
	"Open Full Diff": "打开完整差异",
	"New Branch":     "新建分支", "No commits": "没有提交", "No files": "没有文件",
	"No folder open": "未打开文件夹", "Loading…": "加载中…", "Loading...": "加载中…",
	"Could not read commit": "无法读取提交", "Could not read history": "无法读取历史",
	"Checked": "已勾选", "Unchecked": "未勾选", "Default": "默认",
	"Omitted": "已省略", "last good commit": "上个正常提交",
	"Install from URL": "从 URL 安装",

	// ---- LSP / code actions ----
	"Go to Definition": "跳转到定义", "Go to Implementation": "跳转到实现",
	"Go to Type Definition": "跳转到类型定义",
	"Find All References":   "查找所有引用",
	"Rename Symbol":         "重命名符号", "Show Hover": "显示悬停信息",
	"Toggle LSP": "切换 LSP", "Toggle LSP Hover": "切换 LSP 悬停",
	"Trigger Autocomplete": "触发自动补全",

	// ---- command titles: file / edit ----
	"About TTT Editor": "关于 TTT 编辑器",
	"Appearance":       "外观", "General": "常规", "Editor": "编辑器",
	"Editor Indentation": "编辑器缩进", "Sidebar": "侧边栏", "Diff": "差异",
	"Commit History": "提交历史", "Keyboard Shortcuts": "键盘快捷键",
	"Change Border Style": "更改边框样式", "Change Diff Context": "更改差异上下文",
	"Change Diff View Mode": "更改差异视图模式", "Change Gutter Style": "更改标记栏样式",
	"Change Indentation": "更改缩进", "Change Line Ending": "更改行尾符",
	"Clear Find Highlights": "清除查找高亮", "Clear Search Results": "清除搜索结果",
	"Close Fold": "折叠", "Open Fold": "展开", "Toggle Fold": "切换折叠",
	"Fold All": "全部折叠", "Unfold All": "全部展开",
	"Delete Line": "删除行", "Duplicate Line": "复制行",
	"Delete Word Left": "删除左侧单词", "Delete Word Right": "删除右侧单词",
	"Move Word Left": "左移单词", "Move Word Right": "右移单词",
	"Select Word Left": "选中左侧单词", "Select Word Right": "选中右侧单词",
	"Move Line Down": "下移行", "Move Line Up": "上移行",
	"Insert Line Above": "在上方插入行", "Insert Line Below": "在下方插入行",
	"Join Lines": "合并行", "Reverse Lines": "反转行序",
	"Sort Lines Ascending": "按升序排序行", "Sort Lines Descending": "按降序排序行",
	"Unique Lines": "去重行", "Split Selection into Lines": "将选区拆分为多行",
	"Transform to Lowercase": "转换为小写", "Transform to Titlecase": "转换为首字母大写",
	"Transform to Uppercase": "转换为大写",
	"Toggle Line Comment":    "切换行注释",
	"Go to End of File":      "转到文件末尾", "Go to Start of File": "转到文件开头",
	"Go to Matching Bracket":  "跳转到配对括号",
	"Select to End of File":   "选中至文件末尾",
	"Select to Start of File": "选中至文件开头",
	"Find Next":               "查找下一个", "Find Previous": "查找上一个",
	"Find and Replace": "查找与替换", "First": "首个",
	"Search and Replace in Files": "在文件中查找与替换",
	"Reload File from Disk":       "从磁盘重新加载文件",
	"Reload Settings":             "重新加载设置", "Remove Folder": "移除文件夹",
	"Save File":    "保存文件",
	"Show Changes": "显示更改", "Show Explorer": "显示资源管理器",
	"Show Outline": "显示大纲", "Show Search": "显示查找",
	"Switch Theme":       "切换主题",
	"Toggle Auto Dedent": "切换自动取消缩进", "Toggle Auto Indent": "切换自动缩进",
	"Toggle Bracket Pair Colorization":   "切换括号配对配色",
	"Toggle Collapsed Diff Row Emphasis": "切换折叠差异行强调",
	"Toggle Colored Diff Gutter Numbers": "切换彩色差异行号",
	"Toggle Colored Diff Gutter Signs":   "切换彩色差异标记",
	"Toggle Diff Gutter Highlight":       "切换差异标记栏高亮",
	"Toggle Diff Gutter Signs":           "切换差异标记栏符号",
	"Toggle Diff Scrollbar Git Marks":    "切换差异滚动条 Git 标记",
	"Toggle Diff Word Wrap Default":      "切换差异视图默认自动换行",
	"Toggle Font Icons":                  "切换字体图标", "Toggle Git Gutter": "切换 Git 标记栏",
	"Toggle High Contrast Diffs": "切换高对比度差异",
	"Toggle Line Numbers":        "切换行号", "Toggle Scrollbar Git Marks": "切换滚动条 Git 标记",
	"Toggle Show Trailing Newline":    "切换显示行尾换行符",
	"Toggle Syntax Highlight":         "切换语法高亮",
	"Toggle Transparent Background":   "切换透明背景",
	"Toggle Word Wrap":                "切换自动换行",
	"Trim Trailing Whitespace":        "删除行尾空白",
	"Use Split Diff by Default":       "默认使用分栏差异",
	"Use Unified Diff by Default":     "默认使用统一差异",
	"Show Changes Only by Default":    "默认仅显示更改",
	"Show Full File Diff by Default":  "默认显示完整文件差异",
	"View Git Files as List":          "以列表查看 Git 文件",
	"View Git Files as Tree":          "以树形查看 Git 文件",
	"Source Action: Fix All":          "源代码操作：全部修复",
	"Source Action: Format Document":  "源代码操作：格式化文档",
	"Source Action: Format Selection": "源代码操作：格式化选区",
	"Source Action: Organize Imports": "源代码操作：整理导入",

	// ---- command titles: prefixed families ----
	"Explorer: Collapse All":                 "资源管理器：全部折叠",
	"Explorer: Expand All":                   "资源管理器：全部展开",
	"Explorer: Copy Absolute Path":           "资源管理器：复制绝对路径",
	"Explorer: Copy Relative Path":           "资源管理器：复制相对路径",
	"Explorer: Delete":                       "资源管理器：删除",
	"Explorer: New File":                     "资源管理器：新建文件",
	"Explorer: New Folder":                   "资源管理器：新建文件夹",
	"Explorer: Refresh":                      "资源管理器：刷新",
	"Explorer: Remove Folder from Workspace": "资源管理器：从工作区移除文件夹",
	"Explorer: Rename":                       "资源管理器：重命名",
	"Explorer: Reveal Active File":           "资源管理器：定位当前文件",
	"Explorer: Reveal in File Manager":       "资源管理器：在文件管理器中显示",
	"Explorer: Toggle Node":                  "资源管理器：切换节点",
	"File: Copy Absolute Path":               "文件：复制绝对路径",
	"File: Copy Relative Path":               "文件：复制相对路径",
	"Git: Clone Repository":                  "Git：克隆仓库",
	"Git: Close PR":                          "Git：关闭 PR",
	"Git: Collapse All Changes Files":        "Git：折叠所有更改文件",
	"Git: Collapse All Commit Detail Files":  "Git：折叠所有提交详情文件",
	"Git: Collapse All File Trees":           "Git：折叠所有文件树",
	"Git: Compact Diff":                      "Git：紧凑差异",
	"Git: Copy GitHub Permalink":             "Git：复制 GitHub 永久链接",
	"Git: Discard Changes":                   "Git：放弃更改",
	"Git: Expand All Changes Files":          "Git：展开所有更改文件",
	"Git: Expand All Commit Detail Files":    "Git：展开所有提交详情文件",
	"Git: Expand All File Trees":             "Git：展开所有文件树",
	"Git: Extended Diff":                     "Git：扩展差异",
	"Git: Next Changed File":                 "Git：下一个更改文件",
	"Git: Next Changed Hunk":                 "Git：下一个更改块",
	"Git: Open Changes":                      "Git：打开更改",
	"Git: Open File":                         "Git：打开文件",
	"Git: Open Full Diff":                    "Git：打开完整差异",
	"Git: Open PR Diff":                      "Git：打开 PR 差异",
	"Git: Previous Changed File":             "Git：上一个更改文件",
	"Git: Previous Changed Hunk":             "Git：上一个更改块",
	"Git: Refresh Changes":                   "Git：刷新更改",
	"Git: Show Changes Only":                 "Git：仅显示更改",
	"Git: Show Full File":                    "Git：显示完整文件",
	"Git: Split Diff":                        "Git：分栏差异",
	"Git: Stage File":                        "Git：暂存文件",
	"Git: Toggle Diff Wrap":                  "Git：切换差异自动换行",
	"Git: Toggle Inline Diff":                "Git：切换内联差异",
	"Git: Toggle Unified Diff":               "Git：切换统一差异",
	"Git: Unified Diff":                      "Git：统一差异",
	"Git: Unstage File":                      "Git：取消暂存文件",
	"View: Close All Saved Tabs":             "视图：关闭所有已保存标签",
	"View: Close All Tabs":                   "视图：关闭所有标签",
	"View: Close Other Tabs":                 "视图：关闭其他标签",
	"View: Close Tab":                        "视图：关闭标签",
	"View: Decrease Panel Size":              "视图：减小面板尺寸",
	"View: Decrease Sidebar Width":           "视图：减小侧边栏宽度",
	"View: Dock Panel Bottom":                "视图：面板停靠底部",
	"View: Dock Panel Right":                 "视图：面板停靠右侧",
	"View: Focus Editor":                     "视图：聚焦编辑器",
	"View: Focus Next Group":                 "视图：聚焦下一个分组",
	"View: Focus Panel":                      "视图：聚焦面板",
	"View: Focus Previous Group":             "视图：聚焦上一个分组",
	"View: Focus Sidebar":                    "视图：聚焦侧边栏",
	"View: Focus Terminal":                   "视图：聚焦终端",
	"View: Increase Panel Size":              "视图：增大面板尺寸",
	"View: Increase Sidebar Width":           "视图：增大侧边栏宽度",
	"View: Move Sidebar Panel Left":          "视图：侧边栏面板左移",
	"View: Move Sidebar Panel Right":         "视图：侧边栏面板右移",
	"View: Move Tab Left":                    "视图：标签左移",
	"View: Move Tab Right":                   "视图：标签右移",
	"View: Next Tab":                         "视图：下一个标签",
	"View: Previous Tab":                     "视图：上一个标签",
	"View: Show Panel Tab":                   "视图：显示面板标签",
	"View: Toggle Menu Bar":                  "视图：切换菜单栏",
	"View: Toggle Panel":                     "视图：切换面板",
	"View: Toggle Pin Tab":                   "视图：切换固定标签",
	"View: Toggle Sidebar":                   "视图：切换侧边栏",
	"Terminal: Close All":                    "终端：全部关闭",
	"Terminal: New Terminal":                 "终端：新建终端",
	"Terminal: Toggle Fullscreen":            "终端：切换全屏",
	"Terminal: Toggle Terminal":              "终端：切换终端",
	"LSP: Server Restart":                    "LSP：重启服务器",
	"Help: Welcome":                          "帮助：欢迎",
	"Settings: Apply Changes":                "设置：应用更改",
	"Settings: Discard Changes":              "设置：放弃更改",
	"Settings: Open Editor Settings":         "设置：打开编辑器设置",
	"Settings: Open keybindings.json":        "设置：打开 keybindings.json",
	"Settings: Open settings.json":           "设置：打开 settings.json",
	"Welcome: Add Folder to Favorites":       "欢迎页：添加文件夹到收藏",
	"Welcome: Remove Folder from Favorites":  "欢迎页：从收藏移除文件夹",

	// ---- dialogs / confirmations / prompts ----
	"Discard Changes?": "放弃更改？",
	"Discard":          "放弃", "Allow": "允许", "Deny": "拒绝", "Click": "点击",
	"Auto": "自动", "Close Tab": "关闭标签",
	"Unsaved Changes":      "未保存的更改",
	"File Changed on Disk": "文件已在磁盘上更改",
	"Delete File?":         "删除文件？",
	"Are you sure?":        "确定吗？",
	"OK":                   "确定", "Yes": "是", "No": "否",

	// ---- settings view ----
	"(restart)": "(需重启)", " (restart)": "（需重启）",
	"Startup": "启动", "Plugins": "插件", "Debugging": "调试",
	"Behavior": "行为", "Display": "显示", "Files": "文件", "Look": "外观",
	"Window": "窗口", "On quit": "退出时", "On save": "保存时",
	"Completion": "补全", "Search": "查找", "Source Control": "源代码管理",
	"Markdown": "Markdown", "Code": "代码",
	"Settings applied":        "设置已应用",
	"No settings editor open": "未打开设置编辑器",
	"Invalid value for ":      "以下取值无效：",
	"Clear":                   "清除", "Reset": "重置",
	"Search shortcuts or commands...":         "搜索快捷键或命令…",
	"Press key...":                            "请按键…",
	"Press key combination, Enter to confirm": "按下组合键，回车确认",

	// ---- info dialogs ----
	"Version": "版本", "Website": "网站", "GitHub": "GitHub",
	"Handles:": "处理范围：",

	// ---- welcome page ----
	"Welcome": "欢迎", "Favorites": "收藏", "Recent": "最近",
	"No favorites": "暂无收藏",
	"Right-click a folder in the Explorer to add it to favorites": "在资源管理器中右键文件夹可添加到收藏",
	"↑↓ select   enter open":                                      "↑↓ 选择   enter 打开",
	"↑↓ select   enter open   c copy path":                        "↑↓ 选择   enter 打开   c 复制路径",
	"Featured": "精选", "Installed": "已安装",
	"Open Workspace…": "打开工作区…",
	"Double-click":    "双击", "Enter / Space": "回车 / 空格", "Space": "空格",
	"Shift+Enter": "Shift+回车", "Menu*": "菜单*",
	"Open context menu":                      "打开右键菜单",
	"Open context menu (terminal-dependent)": "打开右键菜单（取决于终端）",
	"Open file in preview":                   "在预览中打开文件",
	"Open file or toggle folder":             "打开文件或展开/折叠文件夹",
	"Open file permanently":                  "永久打开文件",
	"Open the plugin actions menu (enable/disable, update, uninstall)": "打开插件操作菜单（启用/禁用、更新、卸载）",

	"No output": "无输出", "No places": "无位置", "No problems detected": "未检测到问题",
	"No subdirectories": "无子目录", "Search plugins": "搜索插件",
	"Loading plugins...": "正在加载插件…", "Loading current changes…": "正在加载当前更改…",
	"Folder path": "文件夹路径", "Message": "提交信息", "No plugins installed": "未安装任何插件",
	"Select Theme":                     "选择主题",
	"Ln %d, Col %d":                    "行 %d, 列 %d",
	" (%d cursors)":                    " (%d 个光标)",
	"%s  %d–%d of %d":                  "%s  第 %d–%d 项，共 %d 项",
	"Tab Size":                         "制表符",
	"Replace All":                      "全部替换",
	"Other tabs have unsaved changes.": "其他标签页有未保存的更改。",
	"You have unsaved changes.":        "你有未保存的更改。",
	"Press Ctrl+Q to force quit.":      "按 Ctrl+Q 强制退出。",
	"No plugins installed.":            "未安装任何插件。",
	"No plugins loaded.":               "未加载任何插件。",
	"Name":                             "名称",
	"No changes":                       "无更改", "No symbols": "无符号", "No results": "无结果",
	"files to include": "包含的文件", "files to exclude": "排除的文件",
	"Abort": "中止", "Close Saved": "关闭已保存", "Discard All": "全部放弃",
	"Stage All": "全部暂存", "Unstage All": "全部取消暂存",
	"Staged": "已暂存", "Untracked": "未跟踪",

	// ---- secondary families ----
	"All": "全部", "Aa": "Aa", ".*": ".*", "⟳All": "⟳全部",
	"Integrated terminal": "集成终端", "Keybinding chords": "快捷键组合",
	"Navigate files": "文件导航", "Review changes": "审阅更改",
	"Sidebar and panels": "侧边栏与面板", "Workspace map": "工作区地图",
	"  Except with unnamed buffers": "  未命名缓冲区除外",
	"Collapse All Search Results":   "折叠所有搜索结果",
	"Expand All Search Results":     "展开所有搜索结果",
	"Changes: Keyboard Shortcuts":   "更改：键盘快捷键",
	"Explorer: Keyboard Shortcuts":  "资源管理器：键盘快捷键",
	"Search: Keyboard Shortcuts":    "查找：键盘快捷键",
	"Git: Pull":                     "Git：拉取", "Git: Push": "Git：推送", "Git: Sync": "Git：同步",
	"Git: New Branch":                   "Git：新建分支",
	"Git: Open Current Changes":         "Git：打开当前更改",
	"LSP: Show Server Log":              "LSP：显示服务器日志",
	"Plugins: Help":                     "插件：帮助",
	"Plugins: Install from URL":         "插件：从 URL 安装",
	"Plugins: List Installed":           "插件：列出已安装",
	"Plugins: Refresh":                  "插件：刷新",
	"Plugins: Reload":                   "插件：重新加载",
	"Plugins: Reload All":               "插件：全部重新加载",
	"Plugins: Show Panel":               "插件：显示面板",
	"Plugins: Uninstall":                "插件：卸载",
	"Plugins: Update":                   "插件：更新",
	"Output: Clear":                     "输出：清除",
	"Output: Copy Selected Line":        "输出：复制选中行",
	"Output: Show Panel":                "输出：显示面板",
	"Debug: Dump State":                 "调试：导出状态",
	"Debug: Keyboard Tester":            "调试：按键测试",
	"Debug: Run Current File as Plugin": "调试：以插件运行当前文件",
	"Debug: Screenshot":                 "调试：截图",
	"Debug: Simulate Click":             "调试：模拟点击",

	// ---- palette help descriptions ----
	"Manage folders and saved workspaces":         "管理文件夹和已保存的工作区",
	"Create, open, save, or find a file":          "新建、打开、保存或查找文件",
	"Move between open files and editor groups":   "在已打开文件和编辑器分组间切换",
	"Understand folders, tabs, and editor groups": "了解文件夹、标签页和编辑器分组",
	"Use Explorer, Search, Changes, and Output":   "使用资源管理器、查找、更改和输出",
	"Open files, switch tabs, and move focus":     "打开文件、切换标签页和移动焦点",
	"Review, stage, and commit workspace changes": "审阅、暂存并提交工作区更改",
	"Open shells without leaving the editor":      "无需离开编辑器即可打开 Shell",
	"Use multi-step chords and edit shortcuts":    "使用多步组合键并编辑快捷键",
	"Run git commands on the workspace":           "在工作区运行 Git 命令",
	"Search across workspace files":               "跨工作区文件搜索",
	"Work with the integrated terminal":           "使用集成终端",
	"Stage and commit changes":                    "暂存并提交更改",
	"Open and review pull requests":               "打开并审阅 Pull Request",
	"Manage editor appearance and behavior":       "管理编辑器外观和行为",
	"Configure plugin behavior":                   "配置插件行为",
	"Control sidebar and panel visibility":        "控制侧边栏和面板可见性",
	"Browse and open workspace files":             "浏览并打开工作区文件",
	"Editor navigation and folding":               "编辑器导航与折叠",
	"Multi-cursor and selection editing":          "多光标与选区编辑",
	"Line and word editing":                       "行与单词编辑",
	"Text transformations":                        "文本转换",
}
