package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// StatusBar 状态栏组件
type StatusBar struct {
	Width  int
	Styles StatusBarStyles

	// 状态信息
	Message       string
	MessageType   MessageType
	Path          string
	ItemCount     int
	SelectedCount int
	PageInfo      string
}

// MessageType 消息类型
type MessageType int

const (
	MessageNormal MessageType = iota
	MessageSuccess
	MessageWarning
	MessageError
	MessageInfo
)

// StatusBarStyles 状态栏样式
type StatusBarStyles struct {
	Bar     lipgloss.Style
	Normal  lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Error   lipgloss.Style
	Info    lipgloss.Style
	Path    lipgloss.Style
	Count   lipgloss.Style
}

// DefaultStatusBarStyles 默认状态栏样式
func DefaultStatusBarStyles() StatusBarStyles {
	return StatusBarStyles{
		Bar: lipgloss.NewStyle().
			Background(lipgloss.Color("#1E293B")).
			Foreground(lipgloss.Color("#94A3B8")).
			Padding(0, 1),
		Normal: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Success: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")),
		Warning: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")),
		Info: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3B82F6")),
		Path: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")),
		Count: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
	}
}

// NewStatusBar 创建新的状态栏
func NewStatusBar() *StatusBar {
	return &StatusBar{
		Styles: DefaultStatusBarStyles(),
	}
}

// SetSize 设置宽度
func (s *StatusBar) SetSize(width int) {
	s.Width = width
}

// SetMessage 设置消息（自动截断过长消息）
func (s *StatusBar) SetMessage(msg string, msgType MessageType) {
	// 移除换行符，只保留第一行
	if idx := strings.Index(msg, "\n"); idx != -1 {
		msg = msg[:idx]
	}
	// 限制消息长度，防止顶掉其他内容
	maxLen := s.Width / 2
	if maxLen < 30 {
		maxLen = 30
	}
	if lipgloss.Width(msg) > maxLen {
		msg = truncatePrefix(msg, maxLen-3) + "..."
	}
	s.Message = msg
	s.MessageType = msgType
}

// SetPath 设置当前路径
func (s *StatusBar) SetPath(path string) {
	s.Path = path
}

// SetCounts 设置计数
func (s *StatusBar) SetCounts(total, selected int) {
	s.ItemCount = total
	s.SelectedCount = selected
}

// SetPageInfo 设置分页信息
func (s *StatusBar) SetPageInfo(current, total int) {
	if total > 1 {
		s.PageInfo = fmt.Sprintf("Page %d/%d", current, total)
	} else {
		s.PageInfo = ""
	}
}

// View 渲染状态栏
func (s *StatusBar) View() string {
	var parts []string

	// 路径
	if s.Path != "" {
		pathStr := s.Path
		maxPathLen := s.Width / 3
		if lipgloss.Width(pathStr) > maxPathLen {
			pathStr = "..." + truncateSuffix(pathStr, maxPathLen-3)
		}
		parts = append(parts, s.Styles.Path.Render("📂 "+pathStr))
	}

	// 消息
	if s.Message != "" {
		var msgStyle lipgloss.Style
		switch s.MessageType {
		case MessageSuccess:
			msgStyle = s.Styles.Success
		case MessageWarning:
			msgStyle = s.Styles.Warning
		case MessageError:
			msgStyle = s.Styles.Error
		case MessageInfo:
			msgStyle = s.Styles.Info
		default:
			msgStyle = s.Styles.Normal
		}
		parts = append(parts, msgStyle.Render(s.Message))
	}

	left := strings.Join(parts, "  │  ")

	// 右侧信息
	var rightParts []string

	// 选中计数
	if s.SelectedCount > 0 {
		rightParts = append(rightParts, s.Styles.Count.Render(fmt.Sprintf("✓ %d", s.SelectedCount)))
	}

	// 总数
	if s.ItemCount > 0 {
		rightParts = append(rightParts, s.Styles.Count.Render(fmt.Sprintf("共 %d 项", s.ItemCount)))
	}

	// 分页
	if s.PageInfo != "" {
		rightParts = append(rightParts, s.Styles.Count.Render(s.PageInfo))
	}

	right := strings.Join(rightParts, "  ")

	// 计算填充
	leftLen := lipgloss.Width(left)
	rightLen := lipgloss.Width(right)
	padding := s.Width - leftLen - rightLen - 4

	if padding < 0 {
		padding = 0
	}

	content := left + strings.Repeat(" ", padding) + right

	return s.Styles.Bar.Width(s.Width).Render(content)
}

// truncateSuffix 保留字符串末尾指定宽度的字符（支持 Unicode/中文）
func truncateSuffix(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	runes := []rune(s)
	currentWidth := 0
	startIdx := len(runes)

	// 从末尾向前遍历
	for i := len(runes) - 1; i >= 0; i-- {
		runeWidth := lipgloss.Width(string(runes[i]))
		if currentWidth+runeWidth > maxWidth {
			break
		}
		currentWidth += runeWidth
		startIdx = i
	}
	return string(runes[startIdx:])
}

// truncatePrefix 保留字符串开头指定宽度的字符（支持 Unicode/中文）
func truncatePrefix(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	currentWidth := 0
	for i, r := range s {
		runeWidth := lipgloss.Width(string(r))
		if currentWidth+runeWidth > maxWidth {
			return s[:i]
		}
		currentWidth += runeWidth
	}
	return s
}
