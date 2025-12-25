package components

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// LocalFileItem 本地文件项
type LocalFileItem struct {
	Name         string
	Path         string
	Size         int64
	LastModified time.Time
	IsDir        bool
	Selected     bool
}

// FilePicker 本地文件选择器组件
type FilePicker struct {
	width      int
	height     int
	items      []LocalFileItem
	cursor     int
	offset     int
	path       string // 当前目录路径
	selected   map[string]bool
	styles     FilePickerStyles
	showHidden bool
}

// FilePickerStyles 文件选择器样式
type FilePickerStyles struct {
	Normal   lipgloss.Style
	Cursor   lipgloss.Style
	Selected lipgloss.Style
	Dir      lipgloss.Style
	File     lipgloss.Style
	Size     lipgloss.Style
	Path     lipgloss.Style
	PathBg   lipgloss.Style
	Header   lipgloss.Style
}

// DefaultFilePickerStyles 默认文件选择器样式
func DefaultFilePickerStyles() FilePickerStyles {
	return FilePickerStyles{
		Normal: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Cursor: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#7C3AED")).
			Bold(true),
		Selected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#22C55E")).
			Bold(true),
		Dir: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#60A5FA")),
		File: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Size: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Width(10).
			Align(lipgloss.Right),
		Path: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")).
			Bold(true),
		PathBg: lipgloss.NewStyle().
			Background(lipgloss.Color("#1E293B")).
			Padding(0, 1),
		Header: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Bold(true),
	}
}

// NewFilePicker 创建新的文件选择器
func NewFilePicker() *FilePicker {
	home, _ := os.UserHomeDir()
	if home == "" {
		home = "/"
	}

	fp := &FilePicker{
		path:     home,
		selected: make(map[string]bool),
		styles:   DefaultFilePickerStyles(),
	}
	fp.loadDirectory()
	return fp
}

// SetSize 设置尺寸
func (fp *FilePicker) SetSize(width, height int) {
	fp.width = width
	fp.height = height
}

// SetPath 设置当前路径
func (fp *FilePicker) SetPath(path string) {
	fp.path = path
	fp.cursor = 0
	fp.offset = 0
	fp.loadDirectory()
}

// GetPath 获取当前路径
func (fp *FilePicker) GetPath() string {
	return fp.path
}

// loadDirectory 加载目录内容
func (fp *FilePicker) loadDirectory() {
	fp.items = nil

	entries, err := os.ReadDir(fp.path)
	if err != nil {
		return
	}

	var dirs []LocalFileItem
	var files []LocalFileItem

	for _, entry := range entries {
		name := entry.Name()

		// 跳过隐藏文件（如果不显示）
		if !fp.showHidden && strings.HasPrefix(name, ".") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		fullPath := filepath.Join(fp.path, name)
		item := LocalFileItem{
			Name:         name,
			Path:         fullPath,
			Size:         info.Size(),
			LastModified: info.ModTime(),
			IsDir:        entry.IsDir(),
			Selected:     fp.selected[fullPath],
		}

		if entry.IsDir() {
			dirs = append(dirs, item)
		} else {
			files = append(files, item)
		}
	}

	// 排序：目录在前，文件在后，各自按名称排序
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	fp.items = append(dirs, files...)

	// 确保 cursor 和 offset 在有效范围内
	if fp.cursor >= len(fp.items) {
		if len(fp.items) > 0 {
			fp.cursor = len(fp.items) - 1
		} else {
			fp.cursor = 0
		}
	}
	fp.ensureVisible()
}

// MoveUp 向上移动光标（循环）
func (fp *FilePicker) MoveUp() {
	if len(fp.items) == 0 {
		return
	}
	if fp.cursor > 0 {
		fp.cursor--
	} else {
		// 已在第一行，跳转到最后一行
		fp.cursor = len(fp.items) - 1
	}
	fp.ensureVisible()
}

// MoveDown 向下移动光标（循环）
func (fp *FilePicker) MoveDown() {
	if len(fp.items) == 0 {
		return
	}
	if fp.cursor < len(fp.items)-1 {
		fp.cursor++
	} else {
		// 已在最后一行，跳转到第一行
		fp.cursor = 0
		fp.offset = 0
	}
	fp.ensureVisible()
}

// PageUp 向上翻页
func (fp *FilePicker) PageUp() {
	visibleItems := fp.height - 4
	fp.cursor -= visibleItems
	if fp.cursor < 0 {
		fp.cursor = 0
	}
	fp.ensureVisible()
}

// PageDown 向下翻页
func (fp *FilePicker) PageDown() {
	visibleItems := fp.height - 4
	fp.cursor += visibleItems
	if fp.cursor >= len(fp.items) {
		fp.cursor = len(fp.items) - 1
	}
	if fp.cursor < 0 {
		fp.cursor = 0
	}
	fp.ensureVisible()
}

// Home 移动到开头
func (fp *FilePicker) Home() {
	fp.cursor = 0
	fp.ensureVisible()
}

// End 移动到末尾
func (fp *FilePicker) End() {
	fp.cursor = len(fp.items) - 1
	if fp.cursor < 0 {
		fp.cursor = 0
	}
	fp.ensureVisible()
}

// ensureVisible 确保光标可见
func (fp *FilePicker) ensureVisible() {
	visibleItems := fp.height - 4
	if visibleItems < 1 {
		visibleItems = 1
	}

	// 先确保 offset 不会超出文件列表范围
	// 计算最大允许的 offset
	maxOffset := len(fp.items) - visibleItems
	if maxOffset < 0 {
		maxOffset = 0
	}
	if fp.offset > maxOffset {
		fp.offset = maxOffset
	}

	// 然后确保光标在可视范围内
	if fp.cursor < fp.offset {
		fp.offset = fp.cursor
	}
	if fp.cursor >= fp.offset+visibleItems {
		fp.offset = fp.cursor - visibleItems + 1
	}
}

// Enter 进入目录或选择文件
func (fp *FilePicker) Enter() bool {
	if len(fp.items) == 0 {
		return false
	}

	item := fp.items[fp.cursor]
	if item.IsDir {
		fp.path = item.Path
		fp.cursor = 0
		fp.offset = 0
		fp.loadDirectory()
		return false
	}
	return true // 返回 true 表示选中了文件
}

// Back 返回上级目录
func (fp *FilePicker) Back() {
	parent := filepath.Dir(fp.path)
	if parent != fp.path {
		fp.path = parent
		fp.cursor = 0
		fp.offset = 0
		fp.loadDirectory()
	}
}

// ToggleSelect 切换选择状态
func (fp *FilePicker) ToggleSelect() {
	if len(fp.items) == 0 {
		return
	}

	item := &fp.items[fp.cursor]
	item.Selected = !item.Selected
	if item.Selected {
		fp.selected[item.Path] = true
	} else {
		delete(fp.selected, item.Path)
	}
}

// SelectAll 全选/取消全选
func (fp *FilePicker) SelectAll() {
	// 检查是否全部已选中
	allSelected := true
	for _, item := range fp.items {
		if !item.Selected {
			allSelected = false
			break
		}
	}

	// 切换选择状态
	for i := range fp.items {
		fp.items[i].Selected = !allSelected
		if !allSelected {
			fp.selected[fp.items[i].Path] = true
		} else {
			delete(fp.selected, fp.items[i].Path)
		}
	}
}

// GetSelected 获取所有选中的项
func (fp *FilePicker) GetSelected() []LocalFileItem {
	var selected []LocalFileItem
	for _, item := range fp.items {
		if item.Selected {
			selected = append(selected, item)
		}
	}
	return selected
}

// GetCurrent 获取当前光标所在项
func (fp *FilePicker) GetCurrent() *LocalFileItem {
	if len(fp.items) == 0 || fp.cursor >= len(fp.items) {
		return nil
	}
	return &fp.items[fp.cursor]
}

// ClearSelection 清除所有选择
func (fp *FilePicker) ClearSelection() {
	for i := range fp.items {
		fp.items[i].Selected = false
	}
	fp.selected = make(map[string]bool)
}

// ToggleHidden 切换显示隐藏文件
func (fp *FilePicker) ToggleHidden() {
	fp.showHidden = !fp.showHidden
	fp.loadDirectory()
}

// View 渲染视图
func (fp *FilePicker) View() string {
	var b strings.Builder

	// 路径栏
	pathDisplay := fp.path
	if lipgloss.Width(pathDisplay) > fp.width-10 {
		pathDisplay = "..." + truncateFromEnd(pathDisplay, fp.width-13)
	}
	b.WriteString(fp.styles.PathBg.Render(fp.styles.Path.Render("📁 " + pathDisplay)))
	b.WriteString("\n")

	// 表头
	header := fp.styles.Header.Render("  名称")
	b.WriteString(header)
	b.WriteString("\n")

	// 分隔线
	b.WriteString(fp.styles.Header.Render(strings.Repeat("─", fp.width-2)))
	b.WriteString("\n")

	// 显示项目
	visibleItems := fp.height - 4
	if visibleItems < 1 {
		visibleItems = 1
	}

	// 确保 offset 在有效范围内
	start := fp.offset
	maxOffset := len(fp.items) - visibleItems
	if maxOffset < 0 {
		maxOffset = 0
	}
	if start > maxOffset {
		start = maxOffset
		fp.offset = start // 同步更新 offset
	}

	end := start + visibleItems
	if end > len(fp.items) {
		end = len(fp.items)
	}

	for i := start; i < end; i++ {
		item := fp.items[i]
		line := fp.renderItem(item, i == fp.cursor)
		b.WriteString(line)
		b.WriteString("\n")
	}

	// 填充空行
	for i := end - start; i < visibleItems; i++ {
		b.WriteString("\n")
	}

	return b.String()
}

// renderItem 渲染单个项目
func (fp *FilePicker) renderItem(item LocalFileItem, isCursor bool) string {
	var prefix string
	if item.Selected {
		prefix = "✓ "
	} else {
		prefix = "  "
	}

	icon := "📄"
	if item.IsDir {
		icon = "📁"
	}

	name := item.Name
	maxNameWidth := fp.width - 15
	if maxNameWidth < 10 {
		maxNameWidth = 10
	}
	if lipgloss.Width(name) > maxNameWidth {
		name = truncateFromStart(name, maxNameWidth-3) + "..."
	}

	var sizeStr string
	if !item.IsDir {
		sizeStr = formatLocalSize(item.Size)
	} else {
		sizeStr = "<DIR>"
	}

	content := prefix + icon + " " + name

	// 添加大小信息
	contentWidth := lipgloss.Width(content)
	sizeWidth := lipgloss.Width(sizeStr)
	padding := fp.width - contentWidth - sizeWidth - 2
	if padding < 1 {
		padding = 1
	}
	content += strings.Repeat(" ", padding) + sizeStr

	if isCursor {
		return fp.styles.Cursor.Width(fp.width - 2).Render(content)
	}
	if item.Selected {
		return fp.styles.Selected.Width(fp.width - 2).Render(content)
	}
	if item.IsDir {
		return fp.styles.Dir.Width(fp.width - 2).Render(content)
	}
	return fp.styles.File.Width(fp.width - 2).Render(content)
}

// formatLocalSize 格式化文件大小
func formatLocalSize(size int64) string {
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

// truncateFromStart 从开头截断指定宽度的字符（支持 Unicode/中文）
func truncateFromStart(s string, maxWidth int) string {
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

// truncateFromEnd 保留字符串末尾指定宽度的字符（支持 Unicode/中文）
func truncateFromEnd(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	runes := []rune(s)
	currentWidth := 0
	startIdx := len(runes)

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
