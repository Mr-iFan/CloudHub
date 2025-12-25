package components

import (
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// Search 搜索组件
type Search struct {
	Width   int
	Styles  SearchStyles
	Input   textinput.Model
	Active  bool
	Results int
}

// SearchStyles 搜索样式
type SearchStyles struct {
	Box    lipgloss.Style
	Prompt lipgloss.Style
	Input  lipgloss.Style
	Count  lipgloss.Style
}

// DefaultSearchStyles 默认搜索样式
func DefaultSearchStyles() SearchStyles {
	return SearchStyles{
		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7C3AED")).
			Padding(0, 1),
		Prompt: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7C3AED")).
			Bold(true),
		Input: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Count: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
	}
}

// NewSearch 创建新的搜索组件
func NewSearch() *Search {
	ti := textinput.New()
	ti.Placeholder = "搜索文件..."
	ti.CharLimit = 100
	ti.Width = 40
	ti.Prompt = "🔍 "
	ti.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7C3AED"))
	ti.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0"))

	return &Search{
		Styles: DefaultSearchStyles(),
		Input:  ti,
		Active: false,
	}
}

// SetSize 设置宽度
func (s *Search) SetSize(width int) {
	s.Width = width
	s.Input.Width = width - 20
}

// SetResults 设置结果数量
func (s *Search) SetResults(count int) {
	s.Results = count
}

// Focus 获取焦点
func (s *Search) Focus() {
	s.Active = true
	s.Input.Focus()
}

// Blur 失去焦点
func (s *Search) Blur() {
	s.Active = false
	s.Input.Blur()
}

// Value 获取输入值
func (s *Search) Value() string {
	return s.Input.Value()
}

// SetValue 设置输入值
func (s *Search) SetValue(v string) {
	s.Input.SetValue(v)
}

// Reset 重置
func (s *Search) Reset() {
	s.Input.Reset()
	s.Results = 0
	s.Active = false
}

// View 渲染搜索框
func (s *Search) View() string {
	if !s.Active {
		return ""
	}

	content := s.Input.View()

	if s.Value() != "" && s.Results >= 0 {
		content += s.Styles.Count.Render("  " + formatResultCount(s.Results))
	}

	return s.Styles.Box.Width(s.Width).Render(content)
}

func formatResultCount(count int) string {
	if count == 0 {
		return "无匹配"
	}
	return formatPlural(count, "项匹配", "项匹配")
}

func formatPlural(count int, singular, plural string) string {
	if count == 1 {
		return "1 " + singular
	}
	return formatInt(count) + " " + plural
}

func formatInt(n int) string {
	if n < 1000 {
		return string(rune('0'+n%10) + rune('0'+(n/10)%10)*256 + rune('0'+(n/100)%10)*256*256)
	}
	// 简单实现
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
