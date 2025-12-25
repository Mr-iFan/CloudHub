package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// DialogType 对话框类型
type DialogType int

const (
	DialogConfirm DialogType = iota
	DialogInput
	DialogSelect
	DialogInfo
	DialogError
)

// Dialog 对话框组件
type Dialog struct {
	Width    int
	Height   int
	Styles   DialogStyles
	Type     DialogType
	Title    string
	Message  string
	Options  []string
	Selected int
	Visible  bool
}

// DialogStyles 对话框样式
type DialogStyles struct {
	Box       lipgloss.Style
	Title     lipgloss.Style
	Message   lipgloss.Style
	Option    lipgloss.Style
	OptionSel lipgloss.Style
	Button    lipgloss.Style
	ButtonSel lipgloss.Style
}

// DefaultDialogStyles 默认对话框样式
func DefaultDialogStyles() DialogStyles {
	return DialogStyles{
		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7C3AED")).
			Padding(1, 2),
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7C3AED")).
			Bold(true).
			MarginBottom(1),
		Message: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			MarginBottom(1),
		Option: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Padding(0, 2),
		OptionSel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Background(lipgloss.Color("#334155")).
			Padding(0, 2).
			Bold(true),
		Button: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Padding(0, 3).
			MarginRight(2),
		ButtonSel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#7C3AED")).
			Padding(0, 3).
			MarginRight(2).
			Bold(true),
	}
}

// NewDialog 创建新的对话框
func NewDialog() *Dialog {
	return &Dialog{
		Styles:  DefaultDialogStyles(),
		Visible: false,
	}
}

// Show 显示对话框
func (d *Dialog) Show(dtype DialogType, title, message string, options []string) {
	d.Type = dtype
	d.Title = title
	d.Message = message
	d.Options = options
	d.Selected = 0
	d.Visible = true
}

// Hide 隐藏对话框
func (d *Dialog) Hide() {
	d.Visible = false
}

// MoveUp 向上移动选择
func (d *Dialog) MoveUp() {
	if d.Selected > 0 {
		d.Selected--
	}
}

// MoveDown 向下移动选择
func (d *Dialog) MoveDown() {
	if d.Selected < len(d.Options)-1 {
		d.Selected++
	}
}

// GetSelected 获取选中项
func (d *Dialog) GetSelected() string {
	if d.Selected >= 0 && d.Selected < len(d.Options) {
		return d.Options[d.Selected]
	}
	return ""
}

// GetSelectedIndex 获取选中索引
func (d *Dialog) GetSelectedIndex() int {
	return d.Selected
}

// SetSize 设置尺寸
func (d *Dialog) SetSize(width, height int) {
	d.Width = width
	d.Height = height
}

// View 渲染对话框
func (d *Dialog) View() string {
	if !d.Visible {
		return ""
	}

	var content strings.Builder

	// 标题
	if d.Title != "" {
		content.WriteString(d.Styles.Title.Render(d.Title))
		content.WriteString("\n")
	}

	// 消息
	if d.Message != "" {
		// 处理多行消息
		msgLines := strings.Split(d.Message, "\n")
		for _, line := range msgLines {
			content.WriteString(d.Styles.Message.Render(line))
			content.WriteString("\n")
		}
	}

	// 选项
	if len(d.Options) > 0 {
		switch d.Type {
		case DialogSelect:
			for i, opt := range d.Options {
				if i == d.Selected {
					content.WriteString(d.Styles.OptionSel.Render("▸ " + opt))
				} else {
					content.WriteString(d.Styles.Option.Render("  " + opt))
				}
				content.WriteString("\n")
			}
		case DialogConfirm:
			content.WriteString("\n")
			// 使用 lipgloss.JoinHorizontal 横向排列按钮
			var buttons []string
			for i, opt := range d.Options {
				if i == d.Selected {
					buttons = append(buttons, d.Styles.ButtonSel.Render(" "+opt+" "))
				} else {
					buttons = append(buttons, d.Styles.Button.Render(" "+opt+" "))
				}
			}
			content.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, buttons...))
		default:
			var buttons []string
			for i, opt := range d.Options {
				if i == d.Selected {
					buttons = append(buttons, d.Styles.ButtonSel.Render(" "+opt+" "))
				} else {
					buttons = append(buttons, d.Styles.Button.Render(" "+opt+" "))
				}
			}
			content.WriteString(lipgloss.JoinHorizontal(lipgloss.Center, buttons...))
		}
	}

	boxContent := content.String()
	box := d.Styles.Box.Render(boxContent)

	// 居中显示
	boxWidth := lipgloss.Width(box)
	boxHeight := lipgloss.Height(box)

	padLeft := (d.Width - boxWidth) / 2
	padTop := (d.Height - boxHeight) / 2

	if padLeft < 0 {
		padLeft = 0
	}
	if padTop < 0 {
		padTop = 0
	}

	// 构建完整视图
	var lines []string
	for i := 0; i < padTop; i++ {
		lines = append(lines, "")
	}

	boxLines := strings.Split(box, "\n")
	for _, line := range boxLines {
		lines = append(lines, strings.Repeat(" ", padLeft)+line)
	}

	return strings.Join(lines, "\n")
}

// ConfirmDialog 确认对话框
func ConfirmDialog(title, message string) *Dialog {
	d := NewDialog()
	d.Show(DialogConfirm, title, message, []string{"确定", "取消"})
	return d
}

// SelectDialog 选择对话框
func SelectDialog(title string, options []string) *Dialog {
	d := NewDialog()
	d.Show(DialogSelect, title, "", options)
	return d
}

// InfoDialog 信息对话框
func InfoDialog(title, message string) *Dialog {
	d := NewDialog()
	d.Show(DialogInfo, title, message, []string{"确定"})
	return d
}

// ErrorDialog 错误对话框
func ErrorDialog(title, message string) *Dialog {
	d := NewDialog()
	d.Type = DialogError
	d.Styles.Title = d.Styles.Title.Foreground(lipgloss.Color("#EF4444"))
	d.Show(DialogError, title, message, []string{"确定"})
	return d
}
