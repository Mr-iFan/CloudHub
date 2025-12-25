package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Progress 进度条组件
type Progress struct {
	Width    int
	Styles   ProgressStyles
	Current  int64
	Total    int64
	Label    string
	Complete bool
	Error    error
}

// ProgressStyles 进度条样式
type ProgressStyles struct {
	Bar      lipgloss.Style
	Fill     lipgloss.Style
	Empty    lipgloss.Style
	Label    lipgloss.Style
	Percent  lipgloss.Style
	Size     lipgloss.Style
	Complete lipgloss.Style
	Error    lipgloss.Style
}

// DefaultProgressStyles 默认进度条样式
func DefaultProgressStyles() ProgressStyles {
	return ProgressStyles{
		Bar: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155")),
		Fill: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")),
		Empty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155")),
		Label: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Percent: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")).
			Bold(true),
		Size: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		Complete: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")),
		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")),
	}
}

// NewProgress 创建新的进度条
func NewProgress() *Progress {
	return &Progress{
		Styles: DefaultProgressStyles(),
	}
}

// SetSize 设置宽度
func (p *Progress) SetSize(width int) {
	p.Width = width
}

// SetProgress 设置进度
func (p *Progress) SetProgress(current, total int64) {
	p.Current = current
	p.Total = total
	p.Complete = current >= total
}

// SetLabel 设置标签
func (p *Progress) SetLabel(label string) {
	p.Label = label
}

// SetComplete 设置完成状态
func (p *Progress) SetComplete() {
	p.Complete = true
}

// SetError 设置错误
func (p *Progress) SetError(err error) {
	p.Error = err
}

// View 渲染进度条
func (p *Progress) View() string {
	if p.Error != nil {
		return p.Styles.Error.Render(fmt.Sprintf("✗ %s: %s", p.Label, p.Error.Error()))
	}

	if p.Complete {
		return p.Styles.Complete.Render(fmt.Sprintf("✓ %s 完成", p.Label))
	}

	// 计算百分比
	var percent float64
	if p.Total > 0 {
		percent = float64(p.Current) / float64(p.Total) * 100
	}

	// 进度条宽度
	barWidth := p.Width - 40 // 留出标签、百分比、大小的空间
	if barWidth < 10 {
		barWidth = 10
	}

	// 计算填充长度
	fillWidth := int(float64(barWidth) * percent / 100)
	emptyWidth := barWidth - fillWidth

	// 构建进度条
	bar := p.Styles.Fill.Render(strings.Repeat("█", fillWidth)) +
		p.Styles.Empty.Render(strings.Repeat("░", emptyWidth))

	// 标签
	label := p.Label
	if lipgloss.Width(label) > 20 {
		label = truncateLabel(label, 17) + "..."
	}
	label = padLabelRight(label, 20)

	// 百分比
	percentStr := fmt.Sprintf("%5.1f%%", percent)

	// 大小
	sizeStr := fmt.Sprintf("%s/%s", formatSize(p.Current), formatSize(p.Total))

	return fmt.Sprintf("%s %s %s %s",
		p.Styles.Label.Render(label),
		bar,
		p.Styles.Percent.Render(percentStr),
		p.Styles.Size.Render(sizeStr),
	)
}

// ProgressList 进度列表组件
type ProgressList struct {
	Width  int
	Height int
	Items  []*Progress
	Styles ProgressStyles
}

// NewProgressList 创建新的进度列表
func NewProgressList() *ProgressList {
	return &ProgressList{
		Items:  []*Progress{},
		Styles: DefaultProgressStyles(),
	}
}

// SetSize 设置尺寸
func (pl *ProgressList) SetSize(width, height int) {
	pl.Width = width
	pl.Height = height
}

// Add 添加进度项
func (pl *ProgressList) Add(label string) *Progress {
	p := NewProgress()
	p.SetSize(pl.Width)
	p.SetLabel(label)
	pl.Items = append(pl.Items, p)
	return p
}

// Remove 移除进度项
func (pl *ProgressList) Remove(p *Progress) {
	for i, item := range pl.Items {
		if item == p {
			pl.Items = append(pl.Items[:i], pl.Items[i+1:]...)
			return
		}
	}
}

// Clear 清空进度列表
func (pl *ProgressList) Clear() {
	pl.Items = []*Progress{}
}

// View 渲染进度列表
func (pl *ProgressList) View() string {
	if len(pl.Items) == 0 {
		return ""
	}

	var lines []string
	for i, item := range pl.Items {
		if i >= pl.Height {
			lines = append(lines, fmt.Sprintf("... 还有 %d 项", len(pl.Items)-i))
			break
		}
		item.SetSize(pl.Width)
		lines = append(lines, item.View())
	}

	return strings.Join(lines, "\n")
}

// truncateLabel 截断标签（支持 Unicode/中文）
func truncateLabel(s string, maxWidth int) string {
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

// padLabelRight 右填充标签（支持 Unicode/中文）
func padLabelRight(s string, width int) string {
	currentWidth := lipgloss.Width(s)
	if currentWidth >= width {
		return truncateLabel(s, width)
	}
	return s + strings.Repeat(" ", width-currentWidth)
}
