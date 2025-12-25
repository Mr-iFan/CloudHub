package components

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// FileItem 文件项
type FileItem struct {
	Name         string
	Key          string
	Size         int64
	LastModified time.Time
	IsDir        bool
	Selected     bool
}

// FileList 文件列表组件
type FileList struct {
	Items  []FileItem
	Cursor int
	Offset int
	Width  int
	Height int
	Styles FileListStyles
}

// FileListStyles 文件列表样式
type FileListStyles struct {
	Header     lipgloss.Style
	Normal     lipgloss.Style
	Selected   lipgloss.Style
	Cursor     lipgloss.Style
	DirIcon    lipgloss.Style
	FileIcon   lipgloss.Style
	Size       lipgloss.Style
	Date       lipgloss.Style
	Checkbox   lipgloss.Style
	CheckboxOn lipgloss.Style
}

// DefaultFileListStyles 默认文件列表样式
func DefaultFileListStyles() FileListStyles {
	return FileListStyles{
		Header: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Bold(true),
		Normal: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Selected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7C3AED")),
		Cursor: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Background(lipgloss.Color("#334155")).
			Bold(true),
		DirIcon: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")),
		FileIcon: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Size: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		Date: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		Checkbox: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		CheckboxOn: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")),
	}
}

// NewFileList 创建新的文件列表
func NewFileList() *FileList {
	return &FileList{
		Items:  []FileItem{},
		Cursor: 0,
		Styles: DefaultFileListStyles(),
	}
}

// SetSize 设置尺寸
func (f *FileList) SetSize(width, height int) {
	f.Width = width
	f.Height = height - 1 // 减去表头
}

// SetItems 设置文件项
func (f *FileList) SetItems(items []FileItem) {
	f.Items = items
	if f.Cursor >= len(items) {
		f.Cursor = max(0, len(items)-1)
	}
	f.ensureVisible()
}

// Reset 重置列表状态（光标和偏移量归零）
func (f *FileList) Reset() {
	f.Cursor = 0
	f.Offset = 0
}

// GetCurrent 获取当前项
func (f *FileList) GetCurrent() *FileItem {
	if f.Cursor >= 0 && f.Cursor < len(f.Items) {
		return &f.Items[f.Cursor]
	}
	return nil
}

// GetSelected 获取所有选中项
func (f *FileList) GetSelected() []FileItem {
	var selected []FileItem
	for _, item := range f.Items {
		if item.Selected {
			selected = append(selected, item)
		}
	}
	// 如果没有选中项，返回当前项
	if len(selected) == 0 && f.Cursor >= 0 && f.Cursor < len(f.Items) {
		selected = append(selected, f.Items[f.Cursor])
	}
	return selected
}

// MoveUp 向上移动（循环）
func (f *FileList) MoveUp() {
	if len(f.Items) == 0 {
		return
	}
	if f.Cursor > 0 {
		f.Cursor--
	} else {
		// 已在第一行，跳转到最后一行
		f.Cursor = len(f.Items) - 1
	}
	f.ensureVisible()
}

// MoveDown 向下移动（循环）
func (f *FileList) MoveDown() {
	if len(f.Items) == 0 {
		return
	}
	if f.Cursor < len(f.Items)-1 {
		f.Cursor++
	} else {
		// 已在最后一行，跳转到第一行
		f.Cursor = 0
		f.Offset = 0
	}
	f.ensureVisible()
}

// PageUp 向上翻页
func (f *FileList) PageUp() {
	f.Cursor -= f.Height
	if f.Cursor < 0 {
		f.Cursor = 0
	}
	f.ensureVisible()
}

// PageDown 向下翻页
func (f *FileList) PageDown() {
	f.Cursor += f.Height
	if f.Cursor >= len(f.Items) {
		f.Cursor = len(f.Items) - 1
	}
	if f.Cursor < 0 {
		f.Cursor = 0
	}
	f.ensureVisible()
}

// Home 移动到首项
func (f *FileList) Home() {
	f.Cursor = 0
	f.Offset = 0
}

// End 移动到末项
func (f *FileList) End() {
	f.Cursor = len(f.Items) - 1
	f.ensureVisible()
}

// GetPageInfo 获取分页信息 (当前页, 总页数)
func (f *FileList) GetPageInfo() (int, int) {
	if len(f.Items) == 0 || f.Height <= 0 {
		return 0, 0
	}
	totalPages := (len(f.Items) + f.Height - 1) / f.Height
	currentPage := (f.Offset / f.Height) + 1
	return currentPage, totalPages
}

// GotoPage 跳转到指定页
func (f *FileList) GotoPage(page int) {
	if len(f.Items) == 0 || f.Height <= 0 {
		return
	}
	totalPages := (len(f.Items) + f.Height - 1) / f.Height
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	f.Offset = (page - 1) * f.Height
	f.Cursor = f.Offset
	if f.Cursor >= len(f.Items) {
		f.Cursor = len(f.Items) - 1
	}
}

// NextPage 下一页
func (f *FileList) NextPage() {
	current, total := f.GetPageInfo()
	if current < total {
		f.GotoPage(current + 1)
	}
}

// PrevPage 上一页
func (f *FileList) PrevPage() {
	current, _ := f.GetPageInfo()
	if current > 1 {
		f.GotoPage(current - 1)
	}
}

// ToggleSelect 切换选中状态
func (f *FileList) ToggleSelect() {
	if f.Cursor >= 0 && f.Cursor < len(f.Items) {
		f.Items[f.Cursor].Selected = !f.Items[f.Cursor].Selected
	}
}

// SelectAll 全选/取消全选
func (f *FileList) SelectAll() {
	allSelected := true
	for _, item := range f.Items {
		if !item.Selected {
			allSelected = false
			break
		}
	}

	for i := range f.Items {
		f.Items[i].Selected = !allSelected
	}
}

// ClearSelection 清除选择
func (f *FileList) ClearSelection() {
	for i := range f.Items {
		f.Items[i].Selected = false
	}
}

// ensureVisible 确保光标可见
func (f *FileList) ensureVisible() {
	if f.Cursor < f.Offset {
		f.Offset = f.Cursor
	}
	if f.Cursor >= f.Offset+f.Height {
		f.Offset = f.Cursor - f.Height + 1
	}
}

// View 渲染文件列表
func (f *FileList) View() string {
	if len(f.Items) == 0 {
		return f.Styles.Normal.Render("(空目录)")
	}

	var lines []string

	// 渲染表头
	header := f.renderHeader()
	lines = append(lines, header)

	// 渲染文件项
	endIdx := min(f.Offset+f.Height, len(f.Items))
	for i := f.Offset; i < endIdx; i++ {
		item := f.Items[i]
		line := f.renderItem(item, i == f.Cursor)
		lines = append(lines, line)
	}

	// 填充空行
	for len(lines) < f.Height+1 {
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}

// renderHeader 渲染表头
func (f *FileList) renderHeader() string {
	// 计算列宽
	nameWidth := f.Width - 30 // 留出大小和日期的空间
	if nameWidth < 20 {
		nameWidth = 20
	}

	name := padRightUnicode("名称", nameWidth)
	size := padRightUnicode("大小", 10)
	date := padRightUnicode("修改时间", 16)

	return f.Styles.Header.Render(fmt.Sprintf("  %s%s%s", name, size, date))
}

// renderItem 渲染文件项
func (f *FileList) renderItem(item FileItem, isCursor bool) string {
	// 计算列宽
	nameWidth := f.Width - 30
	if nameWidth < 20 {
		nameWidth = 20
	}

	var sb strings.Builder

	// 选择框
	if item.Selected {
		sb.WriteString(f.Styles.CheckboxOn.Render("✓ "))
	} else {
		sb.WriteString(f.Styles.Checkbox.Render("  "))
	}

	// 图标和名称
	var icon string
	if item.IsDir {
		icon = f.Styles.DirIcon.Render("📁 ")
	} else {
		icon = f.Styles.FileIcon.Render("📄 ")
	}
	sb.WriteString(icon)

	name := item.Name
	displayWidth := lipgloss.Width(name)
	if displayWidth > nameWidth-4 {
		name = truncateString(name, nameWidth-7) + "..."
	}
	name = padRightUnicode(name, nameWidth-4)

	// 大小
	var sizeStr string
	if item.IsDir {
		sizeStr = "-"
	} else {
		sizeStr = formatSize(item.Size)
	}
	sizeStr = padRightUnicode(sizeStr, 10)

	// 日期
	dateStr := item.LastModified.Format("2006-01-02 15:04")

	// 组合
	content := fmt.Sprintf("%s%s%s",
		name,
		f.Styles.Size.Render(sizeStr),
		f.Styles.Date.Render(dateStr),
	)

	sb.WriteString(content)

	result := sb.String()

	if isCursor {
		result = f.Styles.Cursor.Width(f.Width).Render(result)
	}

	return result
}

// formatSize 格式化文件大小
func formatSize(size int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
		TB = 1024 * GB
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.1f TB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.1f GB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.1f MB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.1f KB", float64(size)/KB)
	default:
		return fmt.Sprintf("%d B", size)
	}
}

// padRightUnicode 右填充字符串（支持 Unicode/中文）
func padRightUnicode(s string, width int) string {
	currentWidth := lipgloss.Width(s)
	if currentWidth >= width {
		return truncateString(s, width)
	}
	return s + strings.Repeat(" ", width-currentWidth)
}

// truncateString 按显示宽度截断字符串（支持 Unicode/中文）
func truncateString(s string, maxWidth int) string {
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
