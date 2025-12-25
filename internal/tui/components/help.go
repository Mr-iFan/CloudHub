package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// HelpItem 帮助项
type HelpItem struct {
	Key  string
	Desc string
}

// HelpGroup 帮助分组
type HelpGroup struct {
	Name  string
	Items []HelpItem
}

// Help 帮助组件
type Help struct {
	Width  int
	Styles HelpStyles
	Groups []HelpGroup
}

// HelpStyles 帮助样式
type HelpStyles struct {
	Bar       lipgloss.Style
	Key       lipgloss.Style
	Desc      lipgloss.Style
	Sep       lipgloss.Style
	GroupName lipgloss.Style
	GroupSep  lipgloss.Style
}

// DefaultHelpStyles 默认帮助样式
func DefaultHelpStyles() HelpStyles {
	return HelpStyles{
		Bar: lipgloss.NewStyle().
			Background(lipgloss.Color("#1E293B")).
			Foreground(lipgloss.Color("#94A3B8")).
			Padding(0, 1),
		Key: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")).
			Bold(true),
		Desc: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		Sep: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155")),
		GroupName: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")).
			Bold(true),
		GroupSep: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#475569")),
	}
}

// NewHelp 创建新的帮助组件
func NewHelp() *Help {
	return &Help{
		Styles: DefaultHelpStyles(),
		Groups: []HelpGroup{
			{
				Name: "导航",
				Items: []HelpItem{
					{Key: "↑↓", Desc: "移动"},
					{Key: "←→", Desc: "翻页"},
					{Key: "Enter", Desc: "进入"},
					{Key: "Backspace", Desc: "返回"},
					{Key: "Tab", Desc: "切换面板"},
					{Key: "Space", Desc: "选择"},
					{Key: "Ctrl+a", Desc: "全选"},
				},
			},
			{
				Name: "功能",
				Items: []HelpItem{
					{Key: "d", Desc: "下载"},
					{Key: "u", Desc: "上传"},
					{Key: "x", Desc: "删除"},
					{Key: "r", Desc: "刷新"},
					{Key: "/", Desc: "搜索"},
					{Key: "g", Desc: "跳转"},
					{Key: "i", Desc: "详情"},
					{Key: "t", Desc: "任务队列"},
					{Key: "q", Desc: "退出"},
				},
			},
		},
	}
}

// SetSize 设置宽度
func (h *Help) SetSize(width int) {
	h.Width = width
}

// View 渲染帮助
func (h *Help) View() string {
	var lines []string

	for _, group := range h.Groups {
		var parts []string

		// 添加分组名称
		groupLabel := h.Styles.GroupName.Render(group.Name + ":")
		parts = append(parts, groupLabel)

		// 添加该分组的所有快捷键
		for _, item := range group.Items {
			part := h.Styles.Key.Render("["+item.Key+"]") + " " + h.Styles.Desc.Render(item.Desc)
			parts = append(parts, part)
		}

		sep := h.Styles.Sep.Render(" ")
		line := strings.Join(parts, sep)
		lines = append(lines, line)
	}

	// 将所有行用换行符连接，并用分隔线分开
	content := strings.Join(lines, "\n")

	return h.Styles.Bar.Width(h.Width).Render(content)
}
