package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// NodeType 节点类型
type NodeType int

const (
	NodeTypeAccount NodeType = iota
	NodeTypeBucket
	NodeTypeDir
	NodeTypeFile
)

// TreeNode 目录树节点
type TreeNode struct {
	Name     string
	Path     string
	Type     NodeType
	Provider string // 用于账号节点
	IsDir    bool
	Expanded bool
	Children []*TreeNode
	Level    int
	IsLast   bool
}

// Tree 目录树组件
type Tree struct {
	Nodes    []*TreeNode
	Selected int
	Offset   int
	Height   int
	Width    int
	Styles   TreeStyles
}

// TreeStyles 目录树样式
type TreeStyles struct {
	Normal      lipgloss.Style
	Selected    lipgloss.Style
	Branch      lipgloss.Style
	AccountIcon lipgloss.Style
	BucketIcon  lipgloss.Style
	FolderIcon  lipgloss.Style
	FileIcon    lipgloss.Style
	Provider    lipgloss.Style
}

// DefaultTreeStyles 默认树样式
func DefaultTreeStyles() TreeStyles {
	return TreeStyles{
		Normal: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Selected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Background(lipgloss.Color("#334155")).
			Bold(true),
		Branch: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		AccountIcon: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7C3AED")),
		BucketIcon: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")),
		FolderIcon: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")),
		FileIcon: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		Provider: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")),
	}
}

// NewTree 创建新的目录树
func NewTree() *Tree {
	return &Tree{
		Nodes:    []*TreeNode{},
		Selected: 0,
		Styles:   DefaultTreeStyles(),
	}
}

// SetSize 设置尺寸
func (t *Tree) SetSize(width, height int) {
	t.Width = width
	t.Height = height
}

// SetNodes 设置节点
func (t *Tree) SetNodes(nodes []*TreeNode) {
	t.Nodes = nodes
	if t.Selected >= len(t.getVisibleNodes()) {
		t.Selected = max(0, len(t.getVisibleNodes())-1)
	}
}

// GetSelected 获取选中的节点
func (t *Tree) GetSelected() *TreeNode {
	visibleNodes := t.getVisibleNodes()
	if t.Selected >= 0 && t.Selected < len(visibleNodes) {
		return visibleNodes[t.Selected]
	}
	return nil
}

// MoveUp 向上移动（循环）
func (t *Tree) MoveUp() {
	visibleNodes := t.getVisibleNodes()
	if len(visibleNodes) == 0 {
		return
	}
	if t.Selected > 0 {
		t.Selected--
	} else {
		// 已在第一行，跳转到最后一行
		t.Selected = len(visibleNodes) - 1
	}
	t.ensureVisible()
}

// MoveDown 向下移动（循环）
func (t *Tree) MoveDown() {
	visibleNodes := t.getVisibleNodes()
	if len(visibleNodes) == 0 {
		return
	}
	if t.Selected < len(visibleNodes)-1 {
		t.Selected++
	} else {
		// 已在最后一行，跳转到第一行
		t.Selected = 0
		t.Offset = 0
	}
	t.ensureVisible()
}

// Toggle 切换展开/折叠
func (t *Tree) Toggle() {
	node := t.GetSelected()
	if node != nil && (node.Type == NodeTypeAccount || node.Type == NodeTypeBucket || node.Type == NodeTypeDir) {
		node.Expanded = !node.Expanded
	}
}

// ensureVisible 确保选中项可见
func (t *Tree) ensureVisible() {
	if t.Selected < t.Offset {
		t.Offset = t.Selected
	}
	if t.Selected >= t.Offset+t.Height {
		t.Offset = t.Selected - t.Height + 1
	}
}

// getVisibleNodes 获取可见节点列表（展平）
func (t *Tree) getVisibleNodes() []*TreeNode {
	var result []*TreeNode
	var flatten func(nodes []*TreeNode)
	flatten = func(nodes []*TreeNode) {
		for _, node := range nodes {
			result = append(result, node)
			if node.Expanded && len(node.Children) > 0 {
				flatten(node.Children)
			}
		}
	}
	flatten(t.Nodes)
	return result
}

// View 渲染目录树
func (t *Tree) View() string {
	if len(t.Nodes) == 0 {
		return t.Styles.Normal.Render("(空)")
	}

	visibleNodes := t.getVisibleNodes()
	if len(visibleNodes) == 0 {
		return t.Styles.Normal.Render("(空)")
	}

	var lines []string
	endIdx := min(t.Offset+t.Height, len(visibleNodes))

	for i := t.Offset; i < endIdx; i++ {
		node := visibleNodes[i]
		line := t.renderNode(node, i == t.Selected)
		lines = append(lines, line)
	}

	// 填充空行
	for len(lines) < t.Height {
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}

// renderNode 渲染单个节点
func (t *Tree) renderNode(node *TreeNode, selected bool) string {
	var sb strings.Builder

	// 缩进和分支线
	prefix := t.getPrefix(node)
	sb.WriteString(t.Styles.Branch.Render(prefix))

	// 根据节点类型渲染
	switch node.Type {
	case NodeTypeAccount:
		// [provider] name 格式
		providerTag := t.Styles.Provider.Render("[" + node.Provider + "]")
		sb.WriteString(providerTag)
		sb.WriteString(" ")
		if node.Expanded {
			sb.WriteString(t.Styles.AccountIcon.Render("▼ "))
		} else {
			sb.WriteString(t.Styles.AccountIcon.Render("▶ "))
		}
	case NodeTypeBucket:
		sb.WriteString(t.Styles.BucketIcon.Render("🪣 "))
	case NodeTypeDir:
		if node.Expanded {
			sb.WriteString(t.Styles.FolderIcon.Render("📂 "))
		} else {
			sb.WriteString(t.Styles.FolderIcon.Render("📁 "))
		}
	case NodeTypeFile:
		sb.WriteString(t.Styles.FileIcon.Render("📄 "))
	}

	// 名称
	name := node.Name
	prefixWidth := lipgloss.Width(prefix)
	maxNameLen := t.Width - prefixWidth - 6
	if maxNameLen < 10 {
		maxNameLen = 10
	}
	if lipgloss.Width(name) > maxNameLen && t.Width > 0 {
		name = truncateStringByWidth(name, maxNameLen-3) + "..."
	}

	if selected {
		sb.WriteString(t.Styles.Selected.Render(name))
	} else {
		sb.WriteString(t.Styles.Normal.Render(name))
	}

	result := sb.String()

	// 如果选中，整行高亮
	if selected {
		result = t.Styles.Selected.Width(t.Width).Render(result)
	}

	return result
}

// getPrefix 获取节点前缀（缩进和分支线）
func (t *Tree) getPrefix(node *TreeNode) string {
	if node.Level == 0 {
		return ""
	}

	var prefix strings.Builder
	for i := 0; i < node.Level-1; i++ {
		prefix.WriteString("│ ")
	}

	if node.IsLast {
		prefix.WriteString("└─")
	} else {
		prefix.WriteString("├─")
	}

	return prefix.String()
}

// BuildTreeFromPaths 从路径列表构建目录树
func BuildTreeFromPaths(paths []string, currentPrefix string) []*TreeNode {
	if len(paths) == 0 {
		return nil
	}

	// 根据第一层目录分组
	groups := make(map[string][]string)
	var directFiles []string

	for _, path := range paths {
		// 移除当前前缀
		relativePath := strings.TrimPrefix(path, currentPrefix)
		if relativePath == "" {
			continue
		}

		// 找到第一个 /
		idx := strings.Index(relativePath, "/")
		if idx == -1 {
			// 这是一个文件
			directFiles = append(directFiles, relativePath)
		} else {
			// 这是一个目录
			dirName := relativePath[:idx]
			groups[dirName] = append(groups[dirName], path)
		}
	}

	var nodes []*TreeNode

	// 先添加目录
	for dirName := range groups {
		node := &TreeNode{
			Name:     dirName,
			Path:     currentPrefix + dirName + "/",
			Type:     NodeTypeDir,
			IsDir:    true,
			Expanded: false,
		}
		nodes = append(nodes, node)
	}

	// 再添加文件
	for _, fileName := range directFiles {
		node := &TreeNode{
			Name:  fileName,
			Path:  currentPrefix + fileName,
			Type:  NodeTypeFile,
			IsDir: false,
		}
		nodes = append(nodes, node)
	}

	return nodes
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// truncateStringByWidth 按显示宽度截断字符串（支持 Unicode/中文）
func truncateStringByWidth(s string, maxWidth int) string {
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
