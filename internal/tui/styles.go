package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// 颜色定义 - 采用深色主题
var (
	// 主题色
	primaryColor   = lipgloss.Color("#7C3AED") // 紫色
	secondaryColor = lipgloss.Color("#06B6D4") // 青色
	accentColor    = lipgloss.Color("#F59E0B") // 橙色

	// 背景色
	bgColor       = lipgloss.Color("#0F172A") // 深蓝黑
	bgLightColor  = lipgloss.Color("#1E293B") // 稍亮的背景
	bgActiveColor = lipgloss.Color("#334155") // 选中背景

	// 文字色
	textColor      = lipgloss.Color("#E2E8F0") // 主文字
	textMutedColor = lipgloss.Color("#94A3B8") // 次要文字
	textDimColor   = lipgloss.Color("#64748B") // 暗淡文字

	// 状态色
	successColor = lipgloss.Color("#10B981") // 绿色
	warningColor = lipgloss.Color("#F59E0B") // 橙色
	errorColor   = lipgloss.Color("#EF4444") // 红色

	// 边框色
	borderColor       = lipgloss.Color("#334155")
	borderActiveColor = lipgloss.Color("#7C3AED")
)

// Styles 样式集合
type Styles struct {
	// 全局
	App lipgloss.Style

	// 标题栏
	Header      lipgloss.Style
	HeaderTitle lipgloss.Style
	HeaderInfo  lipgloss.Style

	// 面板
	Panel       lipgloss.Style
	PanelActive lipgloss.Style
	PanelTitle  lipgloss.Style

	// 目录树
	TreeItem         lipgloss.Style
	TreeItemSelected lipgloss.Style
	TreeBranch       lipgloss.Style
	TreeFolder       lipgloss.Style
	TreeFile         lipgloss.Style

	// 文件列表
	ListHeader       lipgloss.Style
	ListItem         lipgloss.Style
	ListItemSelected lipgloss.Style
	ListItemDir      lipgloss.Style
	ListItemFile     lipgloss.Style

	// 状态栏
	StatusBar     lipgloss.Style
	StatusKey     lipgloss.Style
	StatusValue   lipgloss.Style
	StatusSuccess lipgloss.Style
	StatusError   lipgloss.Style
	StatusWarning lipgloss.Style

	// 搜索框
	SearchBox    lipgloss.Style
	SearchPrompt lipgloss.Style
	SearchInput  lipgloss.Style

	// 进度条
	ProgressBar  lipgloss.Style
	ProgressFill lipgloss.Style
	ProgressText lipgloss.Style

	// 对话框
	Dialog       lipgloss.Style
	DialogTitle  lipgloss.Style
	DialogButton lipgloss.Style

	// 分页
	Pagination     lipgloss.Style
	PaginationInfo lipgloss.Style

	// 帮助
	Help     lipgloss.Style
	HelpKey  lipgloss.Style
	HelpDesc lipgloss.Style
}

// DefaultStyles 返回默认样式
func DefaultStyles() Styles {
	return Styles{
		// 全局应用样式
		App: lipgloss.NewStyle().
			Background(bgColor),

		// 标题栏
		Header: lipgloss.NewStyle().
			Background(bgLightColor).
			Foreground(textColor).
			Padding(0, 1).
			Bold(true),

		HeaderTitle: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true),

		HeaderInfo: lipgloss.NewStyle().
			Foreground(textMutedColor).
			MarginLeft(2),

		// 面板
		Panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			Padding(0, 1),

		PanelActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderActiveColor).
			Padding(0, 1),

		PanelTitle: lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true).
			Padding(0, 1),

		// 目录树
		TreeItem: lipgloss.NewStyle().
			Foreground(textColor),

		TreeItemSelected: lipgloss.NewStyle().
			Foreground(textColor).
			Background(bgActiveColor).
			Bold(true),

		TreeBranch: lipgloss.NewStyle().
			Foreground(textDimColor),

		TreeFolder: lipgloss.NewStyle().
			Foreground(accentColor),

		TreeFile: lipgloss.NewStyle().
			Foreground(textColor),

		// 文件列表
		ListHeader: lipgloss.NewStyle().
			Foreground(textMutedColor).
			Bold(true).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(borderColor),

		ListItem: lipgloss.NewStyle().
			Foreground(textColor),

		ListItemSelected: lipgloss.NewStyle().
			Foreground(textColor).
			Background(bgActiveColor).
			Bold(true),

		ListItemDir: lipgloss.NewStyle().
			Foreground(accentColor),

		ListItemFile: lipgloss.NewStyle().
			Foreground(textColor),

		// 状态栏
		StatusBar: lipgloss.NewStyle().
			Background(bgLightColor).
			Foreground(textMutedColor).
			Padding(0, 1),

		StatusKey: lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true),

		StatusValue: lipgloss.NewStyle().
			Foreground(textColor),

		StatusSuccess: lipgloss.NewStyle().
			Foreground(successColor),

		StatusError: lipgloss.NewStyle().
			Foreground(errorColor),

		StatusWarning: lipgloss.NewStyle().
			Foreground(warningColor),

		// 搜索框
		SearchBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1),

		SearchPrompt: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true),

		SearchInput: lipgloss.NewStyle().
			Foreground(textColor),

		// 进度条
		ProgressBar: lipgloss.NewStyle().
			Foreground(textDimColor),

		ProgressFill: lipgloss.NewStyle().
			Foreground(successColor),

		ProgressText: lipgloss.NewStyle().
			Foreground(textMutedColor),

		// 对话框
		Dialog: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Background(bgLightColor).
			Padding(1, 2),

		DialogTitle: lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			MarginBottom(1),

		DialogButton: lipgloss.NewStyle().
			Foreground(textColor).
			Background(bgActiveColor).
			Padding(0, 2).
			MarginRight(1),

		// 分页
		Pagination: lipgloss.NewStyle().
			Foreground(textMutedColor),

		PaginationInfo: lipgloss.NewStyle().
			Foreground(textDimColor),

		// 帮助
		Help: lipgloss.NewStyle().
			Foreground(textDimColor),

		HelpKey: lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true),

		HelpDesc: lipgloss.NewStyle().
			Foreground(textDimColor),
	}
}

// 图标定义
const (
	IconFolder     = "📁"
	IconFolderOpen = "📂"
	IconFile       = "📄"
	IconImage      = "🖼️"
	IconVideo      = "🎬"
	IconAudio      = "🎵"
	IconArchive    = "📦"
	IconCode       = "💻"
	IconText       = "📝"
	IconPDF        = "📕"
	IconDownload   = "⬇️"
	IconUpload     = "⬆️"
	IconSearch     = "🔍"
	IconSettings   = "⚙️"
	IconAccount    = "👤"
	IconBucket     = "🪣"
	IconCheck      = "✓"
	IconCross      = "✗"
	IconArrowRight = "→"
	IconArrowLeft  = "←"
	IconArrowUp    = "↑"
	IconArrowDown  = "↓"
	IconTreeBranch = "├─"
	IconTreeLast   = "└─"
	IconTreePipe   = "│ "
	IconTreeSpace  = "  "
)

// GetFileIcon 根据文件扩展名返回图标
func GetFileIcon(filename string) string {
	ext := getExtension(filename)

	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".svg", ".webp", ".ico":
		return IconImage
	case ".mp4", ".avi", ".mov", ".mkv", ".wmv", ".flv", ".webm":
		return IconVideo
	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".wma":
		return IconAudio
	case ".zip", ".tar", ".gz", ".rar", ".7z", ".bz2":
		return IconArchive
	case ".go", ".py", ".js", ".ts", ".java", ".c", ".cpp", ".rs", ".rb":
		return IconCode
	case ".txt", ".md", ".rst", ".log":
		return IconText
	case ".pdf":
		return IconPDF
	default:
		return IconFile
	}
}

func getExtension(filename string) string {
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			return filename[i:]
		}
		if filename[i] == '/' {
			break
		}
	}
	return ""
}
