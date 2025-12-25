package tui

import (
	"github.com/charmbracelet/bubbles/key"
)

// KeyMap 快捷键映射
type KeyMap struct {
	// 导航
	Up       key.Binding
	Down     key.Binding
	Left     key.Binding
	Right    key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Home     key.Binding
	End      key.Binding

	// 操作
	Enter     key.Binding
	Back      key.Binding
	Tab       key.Binding
	Select    key.Binding
	SelectAll key.Binding

	// 功能
	Download     key.Binding
	Upload       key.Binding
	Delete       key.Binding
	Refresh      key.Binding
	Search       key.Binding
	CancelSearch key.Binding
	GotoPath     key.Binding
	Info         key.Binding

	// 切换
	SwitchAccount key.Binding
	SwitchBucket  key.Binding

	// 分页
	NextPage key.Binding
	PrevPage key.Binding

	// 退出
	Quit   key.Binding
	Escape key.Binding

	// 帮助
	Help key.Binding

	// 任务队列
	Queue key.Binding
}

// DefaultKeyMap 默认快捷键映射
func DefaultKeyMap() KeyMap {
	return KeyMap{
		// 导航
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "上移"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "下移"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "上一页"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "下一页"),
		),
		PageUp: key.NewBinding(
			key.WithKeys("pgup", "ctrl+u"),
			key.WithHelp("PgUp", "上翻页"),
		),
		PageDown: key.NewBinding(
			key.WithKeys("pgdown", "ctrl+d"),
			key.WithHelp("PgDn", "下翻页"),
		),
		Home: key.NewBinding(
			key.WithKeys("home"),
			key.WithHelp("Home", "首项"),
		),
		End: key.NewBinding(
			key.WithKeys("end", "G"),
			key.WithHelp("End/G", "末项"),
		),

		// 操作
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("Enter", "进入/确认"),
		),
		Back: key.NewBinding(
			key.WithKeys("backspace", "b"),
			key.WithHelp("Backspace", "返回"),
		),
		Tab: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("Tab", "切换面板"),
		),
		Select: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("Space", "选择"),
		),
		SelectAll: key.NewBinding(
			key.WithKeys("ctrl+a"),
			key.WithHelp("Ctrl+A", "全选"),
		),

		// 功能
		Download: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "下载"),
		),
		Upload: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "上传"),
		),
		Delete: key.NewBinding(
			key.WithKeys("x", "delete"),
			key.WithHelp("x/Del", "删除"),
		),
		Refresh: key.NewBinding(
			key.WithKeys("r", "f5"),
			key.WithHelp("r/F5", "刷新"),
		),
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "搜索"),
		),
		CancelSearch: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("Esc", "取消搜索"),
		),
		GotoPath: key.NewBinding(
			key.WithKeys("g"),
			key.WithHelp("g", "跳转路径"),
		),
		Info: key.NewBinding(
			key.WithKeys("i"),
			key.WithHelp("i", "查看详情"),
		),

		// 分页
		NextPage: key.NewBinding(
			key.WithKeys("n", "]"),
			key.WithHelp("n/]", "下一页"),
		),
		PrevPage: key.NewBinding(
			key.WithKeys("p", "["),
			key.WithHelp("p/[", "上一页"),
		),

		// 退出
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "退出"),
		),
		Escape: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("Esc", "取消"),
		),

		// 帮助
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "帮助"),
		),

		// 任务队列
		Queue: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "任务队列"),
		),
	}
}

// ShortHelp 返回简短帮助信息
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Up, k.Down, k.Enter, k.Back,
		k.Download, k.Upload, k.Delete, k.Info,
		k.Quit,
	}
}

// FullHelp 返回完整帮助信息
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right, k.PageUp, k.PageDown},
		{k.Enter, k.Back, k.Tab, k.Select, k.SelectAll},
		{k.Download, k.Upload, k.Delete, k.Refresh, k.Search, k.Info},
		{k.NextPage, k.PrevPage, k.Queue},
		{k.Quit, k.Help},
	}
}
