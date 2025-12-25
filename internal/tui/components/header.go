package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Header 头部组件
type Header struct {
	Width    int
	Styles   HeaderStyles
	Title    string
	Version  string
	Account  string
	Bucket   string
	Provider string
}

// HeaderStyles 头部样式
type HeaderStyles struct {
	Bar     lipgloss.Style
	Title   lipgloss.Style
	Version lipgloss.Style
	Label   lipgloss.Style
	Value   lipgloss.Style
	Divider lipgloss.Style
}

// DefaultHeaderStyles 默认头部样式
func DefaultHeaderStyles() HeaderStyles {
	return HeaderStyles{
		Bar: lipgloss.NewStyle().
			Background(lipgloss.Color("#1E293B")).
			Foreground(lipgloss.Color("#E2E8F0")).
			Bold(true).
			Padding(0, 1),
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7C3AED")).
			Bold(true),
		Version: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		Label: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")),
		Value: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")).
			Bold(true),
		Divider: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155")),
	}
}

// NewHeader 创建新的头部
func NewHeader() *Header {
	return &Header{
		Styles:  DefaultHeaderStyles(),
		Title:   "CloudHub",
		Version: "v0.1.0",
	}
}

// SetSize 设置宽度
func (h *Header) SetSize(width int) {
	h.Width = width
}

// SetAccount 设置当前账号
func (h *Header) SetAccount(name, provider string) {
	h.Account = name
	h.Provider = provider
}

// SetBucket 设置当前 Bucket
func (h *Header) SetBucket(name string) {
	h.Bucket = name
}

// View 渲染头部
func (h *Header) View() string {
	var parts []string

	// 标题和版本
	titlePart := h.Styles.Title.Render(h.Title) + " " + h.Styles.Version.Render(h.Version)
	parts = append(parts, titlePart)

	divider := h.Styles.Divider.Render(" │ ")

	// 账号信息
	if h.Account != "" {
		accountPart := h.Styles.Label.Render("账号: ") + h.Styles.Value.Render(h.Account)
		if h.Provider != "" {
			accountPart += h.Styles.Label.Render(fmt.Sprintf(" (%s)", h.Provider))
		}
		parts = append(parts, accountPart)
	}

	// Bucket 信息
	if h.Bucket != "" {
		bucketPart := h.Styles.Label.Render("Bucket: ") + h.Styles.Value.Render(h.Bucket)
		parts = append(parts, bucketPart)
	}

	content := strings.Join(parts, divider)

	return h.Styles.Bar.Width(h.Width).Render(content)
}
