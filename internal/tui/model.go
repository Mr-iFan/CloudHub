package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ifan/cloudhub/internal/config"
	"github.com/ifan/cloudhub/internal/logger"
	"github.com/ifan/cloudhub/internal/storage"
	"github.com/ifan/cloudhub/internal/tui/components"
)

// ViewState 视图状态
type ViewState int

const (
	ViewBrowse ViewState = iota
	ViewSearch
	ViewSelectAccount
	ViewSelectBucket
	ViewConfirmDelete
	ViewConfirmDownload
	ViewDownloading
	ViewUploading
	ViewGotoPath
	ViewSelectLocalFile // 选择本地文件上传
	ViewConfirmUpload   // 确认上传
	ViewFileInfo        // 查看文件详情
	ViewQueue           // 任务队列
)

// PanelFocus 面板焦点
type PanelFocus int

const (
	FocusTree PanelFocus = iota
	FocusList
)

// Model TUI 应用的主状态模型
type Model struct {
	// 窗口尺寸
	width  int
	height int

	// 应用状态
	ready    bool
	err      error
	quitting bool

	// 视图状态
	viewState ViewState
	focus     PanelFocus

	// 存储客户端
	client         storage.Client
	accounts       []config.Account
	currentAccount *config.Account
	buckets        []storage.Bucket
	currentBucket  string
	accountBuckets map[string][]string // 每个账号的 buckets（合并后）

	// 路径和对象
	currentPath string
	objects     []storage.Object
	prefixes    []string
	nextMarker  string
	hasMore     bool
	pageNum     int

	// 组件
	header    *components.Header
	tree      *components.Tree
	fileList  *components.FileList
	statusBar *components.StatusBar
	help      *components.Help
	search    *components.Search
	dialog    *components.Dialog
	progress  *components.ProgressList

	// 快捷键
	keys KeyMap

	// 搜索
	searchInput   textinput.Model
	searchQuery   string
	filteredItems []components.FileItem

	// 跳转路径
	gotoInput textinput.Model

	// 任务
	downloading          bool
	uploading            bool
	taskMessage          string
	pendingDownloadItems []components.FileItem      // 待确认下载的文件
	pendingUploadItems   []components.LocalFileItem // 待确认上传的文件

	// 本地文件选择器
	filePicker *components.FilePicker

	// 任务队列
	taskQueue *components.TaskQueue

	// 样式
	styles Styles
}

// 消息类型
type (
	errMsg           struct{ err error }
	bucketsLoadedMsg struct{ buckets []storage.Bucket }
	objectsLoadedMsg struct {
		objects    []storage.Object
		prefixes   []string
		nextMarker string
		hasMore    bool
	}
	downloadCompleteMsg struct{ path string }
	uploadCompleteMsg   struct{ key string }
	progressMsg         struct {
		current int64
		total   int64
	}
	// 单个账号的 buckets 加载完成
	accountBucketsLoadedMsg struct {
		accountName string
		buckets     []string
		err         error
	}
	// 文件信息加载完成
	fileInfoLoadedMsg struct {
		info *storage.ObjectInfo
		item components.FileItem
		err  error
	}
	// 目录信息加载完成
	dirInfoLoadedMsg struct {
		item      components.FileItem
		fileCount int
		dirCount  int
		totalSize int64
		err       error
	}
	// 下载大小检查完成（用于目录）
	downloadSizeCheckMsg struct {
		items     []components.FileItem
		totalSize int64
		err       error
	}
	// 任务添加完成（用于目录下载/上传）
	tasksAddedMsg struct {
		count int
		err   error
	}
	// 任务进度更新
	taskProgressMsg struct {
		taskID  string
		current int64
		total   int64
	}
	// 任务完成
	taskCompletedMsg struct {
		taskID string
		err    error
	}
	// 刷新任务队列
	taskQueueTickMsg struct{}
)

// NewModel 创建新的 Model 实例
func NewModel() *Model {
	cfg := config.Get()

	// 初始化搜索输入框
	ti := textinput.New()
	ti.Placeholder = "输入搜索关键词..."
	ti.CharLimit = 100
	ti.Width = 40

	// 初始化跳转路径输入框
	gotoTi := textinput.New()
	gotoTi.Placeholder = "输入路径，如: path/to/dir/"
	gotoTi.CharLimit = 500
	gotoTi.Width = 50

	m := &Model{
		viewState:      ViewBrowse,
		focus:          FocusTree,
		accounts:       cfg.Accounts,
		currentPath:    "",
		pageNum:        1,
		accountBuckets: make(map[string][]string),

		header:     components.NewHeader(),
		tree:       components.NewTree(),
		fileList:   components.NewFileList(),
		statusBar:  components.NewStatusBar(),
		help:       components.NewHelp(),
		search:     components.NewSearch(),
		dialog:     components.NewDialog(),
		progress:   components.NewProgressList(),
		filePicker: components.NewFilePicker(),
		taskQueue:  components.NewTaskQueue(cfg.Settings.MaxConcurrent), // 使用配置的并发数

		keys:        DefaultKeyMap(),
		searchInput: ti,
		gotoInput:   gotoTi,
		styles:      DefaultStyles(),
	}

	return m
}

// Init 实现 tea.Model 接口
func (m *Model) Init() tea.Cmd {
	// 注意：tea.WithAltScreen() 已在 app.go 中设置，这里不要再调用 tea.EnterAltScreen
	return m.initWithConfigBuckets
}

// initWithConfigBuckets 先用配置的 buckets 初始化，然后异步加载 API buckets
func (m *Model) initWithConfigBuckets() tea.Msg {
	if len(m.accounts) == 0 {
		return errMsg{err: fmt.Errorf("未配置存储账号，请编辑 cloudhub.yaml")}
	}

	// 先用配置文件中的 buckets 初始化
	for _, acc := range m.accounts {
		var bucketNames []string
		for _, name := range acc.Buckets {
			bucketNames = append(bucketNames, name)
		}
		if len(bucketNames) == 0 {
			bucketNames = append(bucketNames, "(加载中...)")
		}
		m.accountBuckets[acc.Name] = bucketNames
	}

	// 构建初始树
	m.buildAccountTree()

	// 初始化第一个账号
	account := &m.accounts[0]
	m.currentAccount = account

	client, err := storage.NewClientFromAccount(account)
	if err != nil {
		return errMsg{err: fmt.Errorf("创建存储客户端失败: %w", err)}
	}

	m.client = client
	m.header.SetAccount(account.Name, account.Provider)

	// 设置第一个可用的 bucket
	if buckets := m.accountBuckets[account.Name]; len(buckets) > 0 {
		for _, b := range buckets {
			if b != "(加载中...)" && b != "(无法获取 Buckets)" {
				m.currentBucket = b
				m.header.SetBucket(m.currentBucket)
				break
			}
		}
	}

	return nil
}

// loadAccountBucketsAsync 异步加载单个账号的 buckets
func (m *Model) loadAccountBucketsAsync(acc config.Account) tea.Cmd {
	return func() tea.Msg {
		client, err := storage.NewClientFromAccount(&acc)
		if err != nil {
			return accountBucketsLoadedMsg{
				accountName: acc.Name,
				err:         fmt.Errorf("创建客户端失败: %w", err),
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		apiBuckets, apiErr := client.ListBuckets(ctx)
		if apiErr != nil {
			return accountBucketsLoadedMsg{
				accountName: acc.Name,
				err:         apiErr,
			}
		}

		var bucketNames []string
		for _, b := range apiBuckets {
			bucketNames = append(bucketNames, b.Name)
		}

		return accountBucketsLoadedMsg{
			accountName: acc.Name,
			buckets:     bucketNames,
		}
	}
}

// startLoadingAllBuckets 开始异步加载所有账号的 buckets
func (m *Model) startLoadingAllBuckets() tea.Cmd {
	var cmds []tea.Cmd
	for _, acc := range m.accounts {
		cmds = append(cmds, m.loadAccountBucketsAsync(acc))
	}
	return tea.Batch(cmds...)
}

// switchToAccount 切换到当前选中的账号
func (m *Model) switchToAccount() tea.Msg {
	if m.currentAccount == nil {
		return errMsg{err: fmt.Errorf("未选择账号")}
	}

	client, err := storage.NewClientFromAccount(m.currentAccount)
	if err != nil {
		return errMsg{err: fmt.Errorf("创建存储客户端失败: %w", err)}
	}

	m.client = client
	m.header.SetAccount(m.currentAccount.Name, m.currentAccount.Provider)
	m.currentPath = ""
	m.currentBucket = ""

	// 设置第一个可用的 bucket
	if buckets, ok := m.accountBuckets[m.currentAccount.Name]; ok && len(buckets) > 0 {
		for _, b := range buckets {
			if b != "(无法获取 Buckets)" {
				m.currentBucket = b
				m.header.SetBucket(m.currentBucket)
				break
			}
		}
	}

	if m.currentBucket != "" {
		return m.loadObjects()
	}

	m.statusBar.SetMessage(fmt.Sprintf("已切换到账号: %s", m.currentAccount.Name), components.MessageInfo)
	return nil
}

// loadObjects 加载对象列表
func (m *Model) loadObjects() tea.Msg {
	if m.client == nil || m.currentBucket == "" {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req := storage.ListObjectsRequest{
		Bucket:    m.currentBucket,
		Prefix:    m.currentPath,
		Delimiter: "/",
		MaxKeys:   config.Get().Settings.PageSize,
		Marker:    m.nextMarker,
	}

	result, err := m.client.ListObjects(ctx, req)
	if err != nil {
		return errMsg{err: fmt.Errorf("加载对象列表失败: %w", err)}
	}

	return objectsLoadedMsg{
		objects:    result.Objects,
		prefixes:   result.CommonPrefixes,
		nextMarker: result.NextMarker,
		hasMore:    result.IsTruncated,
	}
}

// Update 实现 tea.Model 接口
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// 处理搜索模式
		if m.viewState == ViewSearch {
			return m.updateSearch(msg)
		}

		// 处理跳转路径模式
		if m.viewState == ViewGotoPath {
			return m.updateGotoPath(msg)
		}

		// 处理本地文件选择模式
		if m.viewState == ViewSelectLocalFile {
			return m.updateSelectLocalFile(msg)
		}

		// 处理任务队列视图
		if m.viewState == ViewQueue {
			return m.updateQueue(msg)
		}

		// 处理对话框模式
		if m.dialog.Visible {
			return m.updateDialog(msg)
		}

		// 正常模式快捷键处理
		return m.updateBrowse(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if !m.ready {
			m.ready = true
			m.updateLayout()
			// 启动异步加载所有账号的 buckets，同时加载当前 bucket 的文件
			var cmds []tea.Cmd
			cmds = append(cmds, m.startLoadingAllBuckets())
			if m.currentBucket != "" {
				cmds = append(cmds, m.loadObjectsCmd)
			}
			return m, tea.Batch(cmds...)
		}
		m.updateLayout()
		return m, nil

	case errMsg:
		m.err = msg.err
		m.statusBar.SetMessage(msg.err.Error(), components.MessageError)
		logger.Errorf("错误: %v", msg.err)
		return m, nil

	case accountBucketsLoadedMsg:
		if msg.err != nil {
			// 加载失败
			m.statusBar.SetMessage(fmt.Sprintf("无法加载 %s 的 Buckets: %v", msg.accountName, msg.err), components.MessageWarning)
			logger.Warnf("无法加载账号 %s 的 Buckets: %v", msg.accountName, msg.err)
			// 如果当前只有"加载中"提示，更新为失败提示
			if buckets, ok := m.accountBuckets[msg.accountName]; ok {
				if len(buckets) == 1 && buckets[0] == "(加载中...)" {
					m.accountBuckets[msg.accountName] = []string{"(无法获取 Buckets)"}
					m.buildAccountTree()
				}
			}
		} else {
			// 加载成功，合并 buckets
			existingSet := make(map[string]bool)
			var merged []string

			// 先添加已有的配置 buckets（排除加载中提示）
			if existing, ok := m.accountBuckets[msg.accountName]; ok {
				for _, b := range existing {
					if b != "(加载中...)" && b != "(无法获取 Buckets)" {
						merged = append(merged, b)
						existingSet[b] = true
					}
				}
			}

			// 添加 API 获取的 buckets
			for _, b := range msg.buckets {
				if !existingSet[b] {
					merged = append(merged, b)
					existingSet[b] = true
				}
			}

			if len(merged) == 0 {
				merged = append(merged, "(无 Buckets)")
			}

			m.accountBuckets[msg.accountName] = merged
			m.buildAccountTree()

			// 如果是当前账号且还没有选中 bucket，选中第一个
			if m.currentAccount != nil && m.currentAccount.Name == msg.accountName && m.currentBucket == "" {
				for _, b := range merged {
					if b != "(无 Buckets)" {
						m.currentBucket = b
						m.header.SetBucket(m.currentBucket)
						return m, m.loadObjectsCmd
					}
				}
			}
		}
		return m, nil

	case bucketsLoadedMsg:
		m.buckets = msg.buckets
		m.buildAccountTree()
		if len(m.buckets) > 0 {
			m.currentBucket = m.buckets[0].Name
			m.header.SetBucket(m.currentBucket)
			m.statusBar.SetMessage(fmt.Sprintf("已加载 %d 个 Bucket", len(m.buckets)), components.MessageSuccess)
			return m, m.loadObjectsCmd
		}
		return m, nil

	case objectsLoadedMsg:
		m.objects = msg.objects
		m.prefixes = msg.prefixes
		m.nextMarker = msg.nextMarker
		m.hasMore = msg.hasMore
		m.updateFileList()
		m.statusBar.SetPath(m.currentPath)
		m.statusBar.SetCounts(len(m.objects)+len(m.prefixes), 0)
		m.statusBar.SetMessage(fmt.Sprintf("已加载 %d 项", len(m.objects)+len(m.prefixes)), components.MessageSuccess)
		return m, nil

	case downloadCompleteMsg:
		m.downloading = false
		m.statusBar.SetMessage(fmt.Sprintf("下载完成: %s", msg.path), components.MessageSuccess)
		return m, nil

	case tasksAddedMsg:
		if msg.err != nil {
			m.statusBar.SetMessage(fmt.Sprintf("添加任务失败: %v", msg.err), components.MessageError)
			return m, nil
		}
		if msg.count > 0 {
			m.statusBar.SetMessage(fmt.Sprintf("已添加 %d 个任务到队列", msg.count), components.MessageSuccess)
		}
		// 启动任务执行（会递归启动多个任务）
		return m, m.startNextTaskCmd()

	case uploadCompleteMsg:
		m.uploading = false
		m.statusBar.SetMessage(fmt.Sprintf("上传完成: %s", msg.key), components.MessageSuccess)
		return m, m.loadObjectsCmd

	case progressMsg:
		// 更新进度
		return m, nil

	case fileInfoLoadedMsg:
		if msg.err != nil {
			m.statusBar.SetMessage(fmt.Sprintf("获取文件信息失败: %v", msg.err), components.MessageError)
			return m, nil
		}
		// 显示文件信息对话框
		return m.showFileInfoDialog(msg.info, msg.item)

	case dirInfoLoadedMsg:
		if msg.err != nil {
			m.statusBar.SetMessage(fmt.Sprintf("获取目录信息失败: %v", msg.err), components.MessageError)
			return m, nil
		}
		// 显示目录信息对话框
		return m.showDirInfoDialog(msg.item, msg.fileCount, msg.dirCount, msg.totalSize)

	case downloadSizeCheckMsg:
		if msg.err != nil {
			m.statusBar.SetMessage(fmt.Sprintf("检查下载大小失败: %v", msg.err), components.MessageError)
			return m, nil
		}
		// 检查是否需要确认下载
		return m.checkDownloadSizeAndConfirm(msg.items, msg.totalSize)

	case taskProgressMsg:
		// 更新任务进度
		if task := m.taskQueue.GetTask(msg.taskID); task != nil {
			task.SetProgress(msg.current)
		}
		return m, nil

	case taskCompletedMsg:
		// 任务完成
		if task := m.taskQueue.GetTask(msg.taskID); task != nil {
			if msg.err != nil {
				task.SetError(msg.err)
				m.statusBar.SetMessage(fmt.Sprintf("任务失败: %s - %v", task.Name, msg.err), components.MessageError)
			} else {
				task.SetStatus(components.TaskStatusCompleted)
				m.statusBar.SetMessage(fmt.Sprintf("任务完成: %s", task.Name), components.MessageSuccess)
			}
		}
		// 启动下一个等待中的任务
		return m, m.startNextTaskCmd()

	case taskQueueTickMsg:
		// 定时刷新队列状态（只在队列视图中继续刷新）
		if m.viewState == ViewQueue {
			return m, m.taskQueueTickCmd()
		}
		return m, nil
	}

	// 更新搜索输入框
	if m.viewState == ViewSearch {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// updateBrowse 处理浏览模式的按键
func (m *Model) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		m.quitting = true
		return m, tea.Quit

	case key.Matches(msg, m.keys.Up):
		if m.focus == FocusTree {
			m.tree.MoveUp()
		} else {
			m.fileList.MoveUp()
		}
		return m, nil

	case key.Matches(msg, m.keys.Down):
		if m.focus == FocusTree {
			m.tree.MoveDown()
		} else {
			m.fileList.MoveDown()
		}
		return m, nil

	case key.Matches(msg, m.keys.PageUp):
		m.fileList.PageUp()
		return m, nil

	case key.Matches(msg, m.keys.PageDown):
		m.fileList.PageDown()
		return m, nil

	case key.Matches(msg, m.keys.Home):
		m.fileList.Home()
		return m, nil

	case key.Matches(msg, m.keys.End):
		m.fileList.End()
		return m, nil

	case key.Matches(msg, m.keys.Tab):
		// Tab 切换面板焦点
		if m.focus == FocusTree {
			m.focus = FocusList
		} else {
			m.focus = FocusTree
		}
		return m, nil

	case key.Matches(msg, m.keys.Left):
		// 左键：上一页
		m.fileList.PrevPage()
		m.updateStatusBarPageInfo()
		return m, nil

	case key.Matches(msg, m.keys.Right):
		// 右键：下一页
		m.fileList.NextPage()
		m.updateStatusBarPageInfo()
		return m, nil

	case key.Matches(msg, m.keys.Enter):
		return m.handleEnter()

	case key.Matches(msg, m.keys.Back):
		return m.handleBack()

	case key.Matches(msg, m.keys.Select):
		m.fileList.ToggleSelect()
		return m, nil

	case key.Matches(msg, m.keys.SelectAll):
		m.fileList.SelectAll()
		return m, nil

	case key.Matches(msg, m.keys.Search):
		m.viewState = ViewSearch
		m.search.Focus()
		m.searchInput.Focus()
		return m, textinput.Blink

	case key.Matches(msg, m.keys.GotoPath):
		m.viewState = ViewGotoPath
		m.gotoInput.SetValue(m.currentPath)
		m.gotoInput.Focus()
		return m, textinput.Blink

	case key.Matches(msg, m.keys.Download):
		return m.handleDownload()

	case key.Matches(msg, m.keys.Upload):
		return m.handleUpload()

	case key.Matches(msg, m.keys.Delete):
		return m.handleDelete()

	case key.Matches(msg, m.keys.Info):
		return m.handleInfo()

	case key.Matches(msg, m.keys.Refresh):
		// 清除搜索状态
		m.searchQuery = ""
		m.searchInput.Reset()
		m.search.Reset()
		m.filteredItems = nil
		// 重置分页
		m.nextMarker = ""
		m.pageNum = 1
		m.fileList.Reset()
		m.statusBar.SetMessage("刷新中...", components.MessageInfo)
		return m, m.loadObjectsCmd

	case key.Matches(msg, m.keys.NextPage):
		if m.hasMore {
			m.pageNum++
			return m, m.loadObjectsCmd
		}
		return m, nil

	case key.Matches(msg, m.keys.PrevPage):
		if m.pageNum > 1 {
			m.pageNum--
			m.nextMarker = "" // 需要重新计算
			return m, m.loadObjectsCmd
		}
		return m, nil

	case key.Matches(msg, m.keys.SwitchAccount):
		return m.showAccountSelector()

	case key.Matches(msg, m.keys.SwitchBucket):
		return m.showBucketSelector()

	case key.Matches(msg, m.keys.Queue):
		return m.showTaskQueue()
	}

	return m, nil
}

// updateSearch 处理搜索模式
func (m *Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.viewState = ViewBrowse
		m.search.Blur()
		m.searchQuery = ""
		m.fileList.Reset()
		m.updateFileList()
		return m, nil

	case "enter":
		m.searchQuery = m.searchInput.Value()
		m.filterFiles()
		m.viewState = ViewBrowse
		m.search.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)

	// 实时过滤
	m.searchQuery = m.searchInput.Value()
	m.filterFiles()

	return m, cmd
}

// updateGotoPath 处理跳转路径输入模式
func (m *Model) updateGotoPath(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.viewState = ViewBrowse
		m.gotoInput.Blur()
		return m, nil

	case "enter":
		path := m.gotoInput.Value()
		// 确保路径格式正确
		if path != "" && !strings.HasSuffix(path, "/") {
			path += "/"
		}
		m.currentPath = path
		m.nextMarker = ""
		m.pageNum = 1
		m.fileList.Reset()
		m.viewState = ViewBrowse
		m.gotoInput.Blur()
		m.statusBar.SetMessage(fmt.Sprintf("跳转到: %s", path), components.MessageInfo)
		return m, m.loadObjectsCmd
	}

	var cmd tea.Cmd
	m.gotoInput, cmd = m.gotoInput.Update(msg)
	return m, cmd
}

// updateDialog 处理对话框模式
func (m *Model) updateDialog(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.dialog.Hide()
		m.viewState = ViewBrowse
		return m, nil

	case "up", "k":
		// 选择对话框使用上下键
		if m.dialog.Type == components.DialogSelect {
			m.dialog.MoveUp()
		}
		return m, nil

	case "down", "j":
		// 选择对话框使用上下键
		if m.dialog.Type == components.DialogSelect {
			m.dialog.MoveDown()
		}
		return m, nil

	case "left", "h":
		// 确认对话框使用左右键
		if m.dialog.Type == components.DialogConfirm {
			m.dialog.MoveUp()
		}
		return m, nil

	case "right", "l":
		// 确认对话框使用左右键
		if m.dialog.Type == components.DialogConfirm {
			m.dialog.MoveDown()
		}
		return m, nil

	case "tab":
		// Tab 键也可以切换选项
		m.dialog.MoveDown()
		if m.dialog.Selected >= len(m.dialog.Options) {
			m.dialog.Selected = 0
		}
		return m, nil

	case "enter":
		return m.handleDialogConfirm()
	}

	return m, nil
}

// handleEnter 处理回车键
func (m *Model) handleEnter() (tea.Model, tea.Cmd) {
	if m.focus == FocusTree {
		node := m.tree.GetSelected()
		if node == nil {
			return m, nil
		}

		switch node.Type {
		case components.NodeTypeAccount:
			// 展开/折叠账号节点
			m.tree.Toggle()
			return m, nil

		case components.NodeTypeBucket:
			// 切换到该 bucket
			if node.Path != m.currentBucket {
				m.currentBucket = node.Path
				m.currentPath = ""
				m.nextMarker = ""
				m.pageNum = 1
				m.fileList.Reset()
				m.header.SetBucket(m.currentBucket)
				m.statusBar.SetMessage(fmt.Sprintf("切换到 Bucket: %s", m.currentBucket), components.MessageInfo)
				return m, m.loadObjectsCmd
			}
			return m, nil

		case components.NodeTypeDir:
			// 展开/折叠目录节点
			m.tree.Toggle()
			return m, nil
		}

		return m, nil
	}

	item := m.fileList.GetCurrent()
	if item == nil {
		return m, nil
	}

	if item.IsDir {
		// 进入目录
		m.currentPath = item.Key
		m.nextMarker = ""
		m.pageNum = 1
		m.fileList.Reset()
		return m, m.loadObjectsCmd
	}

	return m, nil
}

// handleBack 处理返回键
func (m *Model) handleBack() (tea.Model, tea.Cmd) {
	if m.currentPath == "" {
		return m, nil
	}

	// 返回上级目录
	parts := strings.Split(strings.TrimSuffix(m.currentPath, "/"), "/")
	if len(parts) > 1 {
		m.currentPath = strings.Join(parts[:len(parts)-1], "/") + "/"
	} else {
		m.currentPath = ""
	}
	m.nextMarker = ""
	m.pageNum = 1
	m.fileList.Reset()

	return m, m.loadObjectsCmd
}

// handleDownload 处理下载
func (m *Model) handleDownload() (tea.Model, tea.Cmd) {
	selected := m.fileList.GetSelected()
	if len(selected) == 0 {
		m.statusBar.SetMessage("请先选择要下载的文件", components.MessageWarning)
		return m, nil
	}

	// 检查是否需要确认下载
	maxSize := config.GetDownloadMaxSizeBytes()
	if maxSize > 0 {
		// 检查是否包含目录
		var hasDir bool
		var totalFileSize int64
		for _, item := range selected {
			if item.IsDir {
				hasDir = true
			} else {
				totalFileSize += item.Size
			}
		}

		// 如果包含目录，需要先异步获取目录大小
		if hasDir {
			m.statusBar.SetMessage("正在计算下载大小...", components.MessageInfo)
			return m, m.calculateDownloadSizeCmd(selected)
		}

		// 只有文件，直接检查大小
		return m.checkDownloadSizeAndConfirm(selected, totalFileSize)
	}

	// 没有配置大小限制，直接下载
	return m.executeDownload(selected)
}

// calculateDownloadSizeCmd 异步计算下载项的总大小（包括目录）
func (m *Model) calculateDownloadSizeCmd(items []components.FileItem) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		var totalSize int64

		for _, item := range items {
			if item.IsDir {
				// 递归计算目录大小
				var marker string
				for {
					req := storage.ListObjectsRequest{
						Bucket:    m.currentBucket,
						Prefix:    item.Key,
						Delimiter: "", // 不使用分隔符，获取所有子对象
						MaxKeys:   1000,
						Marker:    marker,
					}

					result, err := m.client.ListObjects(ctx, req)
					if err != nil {
						return downloadSizeCheckMsg{err: err}
					}

					for _, obj := range result.Objects {
						if !strings.HasSuffix(obj.Key, "/") {
							totalSize += obj.Size
						}
					}

					if !result.IsTruncated {
						break
					}
					marker = result.NextMarker
				}
			} else {
				totalSize += item.Size
			}
		}

		return downloadSizeCheckMsg{
			items:     items,
			totalSize: totalSize,
		}
	}
}

// checkDownloadSizeAndConfirm 检查下载大小并决定是否显示确认对话框
func (m *Model) checkDownloadSizeAndConfirm(items []components.FileItem, totalSize int64) (tea.Model, tea.Cmd) {
	maxSize := config.GetDownloadMaxSizeBytes()

	// 如果没有配置大小限制，直接下载
	if maxSize <= 0 {
		return m.executeDownload(items)
	}

	// 检查单个大文件
	var largeFiles []string
	for _, item := range items {
		if !item.IsDir && item.Size > maxSize {
			largeFiles = append(largeFiles, fmt.Sprintf("%s (%s)", item.Name, formatFileSize(item.Size)))
		}
	}

	// 检查是否有目录超过阈值
	var largeDirs []string
	for _, item := range items {
		if item.IsDir {
			// 目录的大小在 totalSize 中已经包含，这里只是标记出来
			largeDirs = append(largeDirs, item.Name)
		}
	}

	// 如果有超过阈值的文件或总大小超过阈值，显示确认对话框
	if len(largeFiles) > 0 || totalSize > maxSize {
		m.pendingDownloadItems = items
		var message string

		if len(largeFiles) > 0 {
			if len(largeFiles) > 3 {
				message = fmt.Sprintf("以下文件超过 %s:\n%s\n... 等 %d 个文件\n\n确定要下载吗？",
					config.Get().Settings.DownloadMaxSize,
					strings.Join(largeFiles[:3], "\n"),
					len(largeFiles))
			} else {
				message = fmt.Sprintf("以下文件超过 %s:\n%s\n\n确定要下载吗？",
					config.Get().Settings.DownloadMaxSize,
					strings.Join(largeFiles, "\n"))
			}
		} else if len(largeDirs) > 0 {
			// 有目录超过阈值
			if len(largeDirs) > 3 {
				message = fmt.Sprintf("选中的目录总大小 %s 超过 %s:\n%s\n... 等 %d 个目录\n\n确定要下载吗？",
					formatFileSize(totalSize),
					config.Get().Settings.DownloadMaxSize,
					strings.Join(largeDirs[:3], "\n"),
					len(largeDirs))
			} else if len(largeDirs) == 1 {
				message = fmt.Sprintf("目录 \"%s\" 大小 %s 超过 %s，确定要下载吗？",
					largeDirs[0],
					formatFileSize(totalSize),
					config.Get().Settings.DownloadMaxSize)
			} else {
				message = fmt.Sprintf("选中的目录总大小 %s 超过 %s:\n%s\n\n确定要下载吗？",
					formatFileSize(totalSize),
					config.Get().Settings.DownloadMaxSize,
					strings.Join(largeDirs, "\n"))
			}
		} else {
			message = fmt.Sprintf("选中内容总大小 %s 超过 %s，确定要下载吗？",
				formatFileSize(totalSize),
				config.Get().Settings.DownloadMaxSize)
		}

		m.dialog.Show(components.DialogConfirm,
			"确认下载",
			message,
			[]string{"确定", "取消"})
		m.dialog.SetSize(m.width, m.height)
		m.viewState = ViewConfirmDownload
		return m, nil
	}

	// 直接下载
	return m.executeDownload(items)
}

// executeDownload 执行下载操作 - 将文件添加到任务队列
func (m *Model) executeDownload(items []components.FileItem) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	addedCount := 0

	for _, item := range items {
		if item.IsDir {
			// 递归获取目录下所有文件并添加到队列
			cmd := m.addDirectoryToDownloadQueue(item)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		} else {
			// 添加单个文件到队列
			task := components.NewTask(
				components.TaskTypeDownload,
				item.Name,
				"", // 本地路径在下载时确定
				item.Key,
				m.currentBucket,
				item.Size,
			)
			m.taskQueue.AddTask(task)
			addedCount++
		}
	}

	if addedCount > 0 {
		m.statusBar.SetMessage(fmt.Sprintf("已添加 %d 个下载任务到队列", addedCount), components.MessageSuccess)
		// 启动任务执行（会递归启动多个任务）
		cmds = append(cmds, m.startNextTaskCmd())
	}

	return m, tea.Batch(cmds...)
}

// addDirectoryToDownloadQueue 将目录下的所有文件添加到下载队列
func (m *Model) addDirectoryToDownloadQueue(item components.FileItem) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		var marker string
		addedCount := 0

		for {
			req := storage.ListObjectsRequest{
				Bucket:    m.currentBucket,
				Prefix:    item.Key,
				Delimiter: "", // 不使用分隔符，获取所有子对象
				MaxKeys:   1000,
				Marker:    marker,
			}

			result, err := m.client.ListObjects(ctx, req)
			if err != nil {
				return tasksAddedMsg{err: fmt.Errorf("列出目录内容失败: %w", err)}
			}

			for _, obj := range result.Objects {
				// 跳过目录本身
				if strings.HasSuffix(obj.Key, "/") {
					continue
				}

				// 提取文件名
				name := filepath.Base(obj.Key)
				task := components.NewTask(
					components.TaskTypeDownload,
					name,
					"",
					obj.Key,
					m.currentBucket,
					obj.Size,
				)
				m.taskQueue.AddTask(task)
				addedCount++
			}

			if !result.IsTruncated {
				break
			}
			marker = result.NextMarker
		}

		return tasksAddedMsg{count: addedCount}
	}
}

// formatFileSize 格式化文件大小
func formatFileSize(size int64) string {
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

// downloadDirectory 递归下载目录
func (m *Model) downloadDirectory(prefix, localDir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	// 列出目录下所有对象
	var marker string
	for {
		req := storage.ListObjectsRequest{
			Bucket:    m.currentBucket,
			Prefix:    prefix,
			Delimiter: "",
			MaxKeys:   1000,
			Marker:    marker,
		}

		result, err := m.client.ListObjects(ctx, req)
		if err != nil {
			return err
		}

		for _, obj := range result.Objects {
			relativePath := strings.TrimPrefix(obj.Key, prefix)
			savePath := filepath.Join(localDir, prefix, relativePath)

			// 创建目录
			if err := os.MkdirAll(filepath.Dir(savePath), 0755); err != nil {
				return err
			}

			downloadReq := storage.DownloadRequest{
				Bucket:   m.currentBucket,
				Key:      obj.Key,
				SavePath: savePath,
			}

			if err := m.client.DownloadObject(ctx, downloadReq, nil); err != nil {
				return fmt.Errorf("下载 %s 失败: %w", obj.Key, err)
			}
		}

		if !result.IsTruncated {
			break
		}
		marker = result.NextMarker
	}

	return nil
}

// handleUpload 处理上传
func (m *Model) handleUpload() (tea.Model, tea.Cmd) {
	if m.currentBucket == "" {
		m.statusBar.SetMessage("请先选择一个 Bucket", components.MessageWarning)
		return m, nil
	}

	// 显示本地文件选择器
	m.viewState = ViewSelectLocalFile
	m.filePicker.ClearSelection()
	m.statusBar.SetMessage("选择要上传的文件/目录 (Space选择, Enter确认, Esc取消)", components.MessageInfo)
	return m, nil
}

// updateSelectLocalFile 处理本地文件选择模式
func (m *Model) updateSelectLocalFile(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.viewState = ViewBrowse
		m.filePicker.ClearSelection()
		m.statusBar.SetMessage("已取消上传", components.MessageInfo)
		return m, nil

	case "up", "k":
		m.filePicker.MoveUp()
		return m, nil

	case "down", "j":
		m.filePicker.MoveDown()
		return m, nil

	case "pgup", "ctrl+u":
		m.filePicker.PageUp()
		return m, nil

	case "pgdown", "ctrl+d":
		m.filePicker.PageDown()
		return m, nil

	case "home":
		m.filePicker.Home()
		return m, nil

	case "end", "G":
		m.filePicker.End()
		return m, nil

	case " ":
		// 空格键选择/取消选择
		m.filePicker.ToggleSelect()
		return m, nil

	case "ctrl+a":
		// 全选/取消全选
		m.filePicker.SelectAll()
		return m, nil

	case "enter":
		// 检查是否有选中的项，如果有则确认上传
		selected := m.filePicker.GetSelected()
		if len(selected) > 0 {
			return m.confirmUpload(selected)
		}
		// 如果没有选中项，尝试进入目录或选中当前文件
		current := m.filePicker.GetCurrent()
		if current != nil {
			if current.IsDir {
				m.filePicker.Enter()
			} else {
				// 选中当前文件并确认上传
				m.filePicker.ToggleSelect()
				selected = m.filePicker.GetSelected()
				if len(selected) > 0 {
					return m.confirmUpload(selected)
				}
			}
		}
		return m, nil

	case "backspace", "b":
		m.filePicker.Back()
		return m, nil

	case "h":
		// 切换显示隐藏文件
		m.filePicker.ToggleHidden()
		return m, nil
	}

	return m, nil
}

// confirmUpload 确认上传
func (m *Model) confirmUpload(items []components.LocalFileItem) (tea.Model, tea.Cmd) {
	m.pendingUploadItems = items

	// 计算总大小
	var totalSize int64
	var fileCount int
	var dirCount int
	for _, item := range items {
		if item.IsDir {
			dirCount++
			// 目录大小需要遍历计算，这里简化处理
		} else {
			fileCount++
			totalSize += item.Size
		}
	}

	var message string
	if dirCount > 0 && fileCount > 0 {
		message = fmt.Sprintf("上传 %d 个文件和 %d 个目录到:\n%s%s\n\n确定要上传吗？",
			fileCount, dirCount, m.currentBucket, "/"+m.currentPath)
	} else if dirCount > 0 {
		message = fmt.Sprintf("上传 %d 个目录到:\n%s%s\n\n确定要上传吗？",
			dirCount, m.currentBucket, "/"+m.currentPath)
	} else {
		message = fmt.Sprintf("上传 %d 个文件 (共 %s) 到:\n%s/%s\n\n确定要上传吗？",
			fileCount, formatFileSize(totalSize), m.currentBucket, m.currentPath)
	}

	m.dialog.Show(components.DialogConfirm, "确认上传", message, []string{"确定", "取消"})
	m.dialog.SetSize(m.width, m.height)
	m.viewState = ViewConfirmUpload

	return m, nil
}

// executeUpload 执行上传操作 - 将文件添加到任务队列
func (m *Model) executeUpload(items []components.LocalFileItem) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	addedCount := 0

	for _, item := range items {
		if item.IsDir {
			// 递归获取目录下所有文件并添加到队列
			count := m.addDirectoryToUploadQueue(item.Path)
			addedCount += count
		} else {
			// 添加单个文件到队列
			key := m.currentPath + filepath.Base(item.Path)
			task := components.NewTask(
				components.TaskTypeUpload,
				item.Name,
				item.Path,
				key,
				m.currentBucket,
				item.Size,
			)
			m.taskQueue.AddTask(task)
			addedCount++
		}
	}

	if addedCount > 0 {
		m.statusBar.SetMessage(fmt.Sprintf("已添加 %d 个上传任务到队列", addedCount), components.MessageSuccess)
		// 启动任务执行（会递归启动多个任务）
		cmds = append(cmds, m.startNextTaskCmd())
	}

	return m, tea.Batch(cmds...)
}

// addDirectoryToUploadQueue 将目录下的所有文件添加到上传队列
func (m *Model) addDirectoryToUploadQueue(localDir string) int {
	addedCount := 0
	baseName := filepath.Base(localDir)

	filepath.Walk(localDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 跳过错误的文件
		}

		if info.IsDir() {
			return nil // 跳过目录
		}

		// 计算相对路径
		relPath, _ := filepath.Rel(localDir, path)
		key := m.currentPath + baseName + "/" + filepath.ToSlash(relPath)

		task := components.NewTask(
			components.TaskTypeUpload,
			info.Name(),
			path,
			key,
			m.currentBucket,
			info.Size(),
		)
		m.taskQueue.AddTask(task)
		addedCount++

		return nil
	})

	return addedCount
}

// uploadDirectory 递归上传目录
func (m *Model) uploadDirectory(ctx context.Context, localDir string) error {
	baseName := filepath.Base(localDir)

	return filepath.Walk(localDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// 计算相对路径
		relPath, _ := filepath.Rel(localDir, path)
		key := m.currentPath + baseName + "/" + filepath.ToSlash(relPath)

		req := storage.UploadRequest{
			Bucket:   m.currentBucket,
			Key:      key,
			FilePath: path,
		}

		return m.client.UploadObject(ctx, req, nil)
	})
}

// handleDelete 处理删除
func (m *Model) handleDelete() (tea.Model, tea.Cmd) {
	selected := m.fileList.GetSelected()
	if len(selected) == 0 {
		m.statusBar.SetMessage("请先选择要删除的文件", components.MessageWarning)
		return m, nil
	}

	// 构建删除确认消息
	var message string
	if len(selected) == 1 {
		item := selected[0]
		itemType := "文件"
		if item.IsDir {
			itemType = "目录"
		}
		message = fmt.Sprintf("确定要删除%s \"%s\" 吗？\n\n此操作不可恢复！", itemType, item.Name)
	} else {
		// 统计文件和目录数量
		var fileCount, dirCount int
		for _, item := range selected {
			if item.IsDir {
				dirCount++
			} else {
				fileCount++
			}
		}
		var parts []string
		if fileCount > 0 {
			parts = append(parts, fmt.Sprintf("%d 个文件", fileCount))
		}
		if dirCount > 0 {
			parts = append(parts, fmt.Sprintf("%d 个目录", dirCount))
		}
		message = fmt.Sprintf("确定要删除选中的 %s 吗？\n\n此操作不可恢复！", strings.Join(parts, " 和 "))
	}

	// 显示确认对话框
	m.dialog.Show(components.DialogConfirm,
		"⚠️ 确认删除",
		message,
		[]string{"是，删除", "否，取消"})
	m.dialog.SetSize(m.width, m.height)
	m.viewState = ViewConfirmDelete

	return m, nil
}

// handleInfo 处理查看文件信息
func (m *Model) handleInfo() (tea.Model, tea.Cmd) {
	if m.focus != FocusList {
		m.statusBar.SetMessage("请在文件列表中选择文件查看详情", components.MessageWarning)
		return m, nil
	}

	item := m.fileList.GetCurrent()
	if item == nil {
		m.statusBar.SetMessage("没有选中的文件", components.MessageWarning)
		return m, nil
	}

	// 对于目录，异步获取目录统计信息
	if item.IsDir {
		m.statusBar.SetMessage("正在统计目录信息...", components.MessageInfo)
		return m, m.loadDirInfoCmd(*item)
	}

	// 对于文件，异步获取详细信息
	m.statusBar.SetMessage("正在获取文件信息...", components.MessageInfo)
	return m, m.loadFileInfoCmd(*item)
}

// loadFileInfoCmd 加载文件信息的命令
func (m *Model) loadFileInfoCmd(item components.FileItem) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		info, err := m.client.GetObjectInfo(ctx, m.currentBucket, item.Key)
		if err != nil {
			return fileInfoLoadedMsg{err: err, item: item}
		}

		return fileInfoLoadedMsg{info: info, item: item}
	}
}

// loadDirInfoCmd 加载目录统计信息的命令
func (m *Model) loadDirInfoCmd(item components.FileItem) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		var fileCount, dirCount int
		var totalSize int64
		var marker string

		// 递归获取目录下所有对象
		for {
			req := storage.ListObjectsRequest{
				Bucket:    m.currentBucket,
				Prefix:    item.Key,
				Delimiter: "", // 不使用分隔符，获取所有子对象
				MaxKeys:   1000,
				Marker:    marker,
			}

			result, err := m.client.ListObjects(ctx, req)
			if err != nil {
				return dirInfoLoadedMsg{err: err, item: item}
			}

			for _, obj := range result.Objects {
				if strings.HasSuffix(obj.Key, "/") {
					dirCount++
				} else {
					fileCount++
					totalSize += obj.Size
				}
			}

			if !result.IsTruncated {
				break
			}
			marker = result.NextMarker
		}

		return dirInfoLoadedMsg{
			item:      item,
			fileCount: fileCount,
			dirCount:  dirCount,
			totalSize: totalSize,
		}
	}
}

// showFileInfoDialog 显示文件信息对话框
func (m *Model) showFileInfoDialog(info *storage.ObjectInfo, item components.FileItem) (tea.Model, tea.Cmd) {
	var message strings.Builder

	// 文件信息
	message.WriteString("📄 类型: 文件\n")
	message.WriteString(fmt.Sprintf("📍 路径: %s\n", item.Key))
	message.WriteString(fmt.Sprintf("🪣 Bucket: %s\n", m.currentBucket))
	message.WriteString(fmt.Sprintf("📊 大小: %s (%d 字节)\n", formatFileSize(item.Size), item.Size))
	message.WriteString(fmt.Sprintf("🕐 修改时间: %s\n", item.LastModified.Format("2006-01-02 15:04:05")))

	// 如果有详细信息
	if info != nil {
		if info.ContentType != "" {
			message.WriteString(fmt.Sprintf("📋 类型: %s\n", info.ContentType))
		}
		if info.ETag != "" {
			message.WriteString(fmt.Sprintf("🔖 ETag: %s\n", info.ETag))
		}
		// 显示自定义元数据
		if len(info.Metadata) > 0 {
			message.WriteString("\n📝 元数据:\n")
			for k, v := range info.Metadata {
				message.WriteString(fmt.Sprintf("   %s: %s\n", k, v))
			}
		}
	}

	m.dialog.Show(components.DialogInfo,
		"📋 文件详情 - "+item.Name,
		message.String(),
		[]string{"确定"})
	m.dialog.SetSize(m.width, m.height)
	m.viewState = ViewFileInfo

	return m, nil
}

// showDirInfoDialog 显示目录信息对话框
func (m *Model) showDirInfoDialog(item components.FileItem, fileCount, dirCount int, totalSize int64) (tea.Model, tea.Cmd) {
	var message strings.Builder

	message.WriteString("📁 类型: 目录\n")
	message.WriteString(fmt.Sprintf("📍 路径: %s\n", item.Key))
	message.WriteString(fmt.Sprintf("🪣 Bucket: %s\n", m.currentBucket))
	message.WriteString("\n📊 统计信息:\n")
	message.WriteString(fmt.Sprintf("   📄 文件数量: %d\n", fileCount))
	if dirCount > 0 {
		message.WriteString(fmt.Sprintf("   📁 子目录数: %d\n", dirCount))
	}
	message.WriteString(fmt.Sprintf("   💾 总大小: %s (%d 字节)\n", formatFileSize(totalSize), totalSize))

	m.dialog.Show(components.DialogInfo,
		"📋 目录详情 - "+item.Name,
		message.String(),
		[]string{"确定"})
	m.dialog.SetSize(m.width, m.height)
	m.viewState = ViewFileInfo

	return m, nil
}

// handleDialogConfirm 处理对话框确认
func (m *Model) handleDialogConfirm() (tea.Model, tea.Cmd) {
	switch m.viewState {
	case ViewConfirmDelete:
		if m.dialog.GetSelectedIndex() == 0 {
			// 执行删除
			return m, m.executeDelete
		}
		m.dialog.Hide()
		m.viewState = ViewBrowse
		return m, nil

	case ViewConfirmDownload:
		if m.dialog.GetSelectedIndex() == 0 {
			// 确认下载
			items := m.pendingDownloadItems
			m.pendingDownloadItems = nil
			m.dialog.Hide()
			m.viewState = ViewBrowse
			return m.executeDownload(items)
		}
		// 取消下载
		m.pendingDownloadItems = nil
		m.dialog.Hide()
		m.viewState = ViewBrowse
		m.statusBar.SetMessage("已取消下载", components.MessageInfo)
		return m, nil

	case ViewConfirmUpload:
		if m.dialog.GetSelectedIndex() == 0 {
			// 确认上传
			items := m.pendingUploadItems
			m.pendingUploadItems = nil
			m.dialog.Hide()
			m.viewState = ViewBrowse
			return m.executeUpload(items)
		}
		// 取消上传
		m.pendingUploadItems = nil
		m.dialog.Hide()
		m.viewState = ViewSelectLocalFile
		m.statusBar.SetMessage("已取消上传，继续选择文件", components.MessageInfo)
		return m, nil

	case ViewSelectAccount:
		idx := m.dialog.GetSelectedIndex()
		if idx >= 0 && idx < len(m.accounts) {
			m.currentAccount = &m.accounts[idx]
			m.dialog.Hide()
			m.viewState = ViewBrowse
			return m, m.switchToAccount
		}
		return m, nil

	case ViewSelectBucket:
		idx := m.dialog.GetSelectedIndex()
		if idx >= 0 && idx < len(m.buckets) {
			m.currentBucket = m.buckets[idx].Name
			m.header.SetBucket(m.currentBucket)
			m.currentPath = ""
			m.nextMarker = ""
			m.pageNum = 1
			m.fileList.Reset()
			m.dialog.Hide()
			m.viewState = ViewBrowse
			return m, m.loadObjectsCmd
		}
		return m, nil

	case ViewFileInfo:
		// 关闭文件信息对话框
		m.dialog.Hide()
		m.viewState = ViewBrowse
		return m, nil
	}

	m.dialog.Hide()
	m.viewState = ViewBrowse
	return m, nil
}

// executeDelete 执行删除操作
func (m *Model) executeDelete() tea.Msg {
	selected := m.fileList.GetSelected()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	for _, item := range selected {
		if err := m.client.DeleteObject(ctx, m.currentBucket, item.Key); err != nil {
			return errMsg{err: fmt.Errorf("删除失败 %s: %w", item.Key, err)}
		}
	}

	m.dialog.Hide()
	m.viewState = ViewBrowse
	m.statusBar.SetMessage(fmt.Sprintf("已删除 %d 个文件", len(selected)), components.MessageSuccess)

	// 刷新列表
	return m.loadObjects()
}

// showAccountSelector 显示账号选择器
func (m *Model) showAccountSelector() (tea.Model, tea.Cmd) {
	if len(m.accounts) == 0 {
		m.statusBar.SetMessage("没有可用的账号", components.MessageWarning)
		return m, nil
	}

	options := make([]string, len(m.accounts))
	for i, acc := range m.accounts {
		options[i] = fmt.Sprintf("%s (%s)", acc.Name, acc.Provider)
	}

	m.dialog.Show(components.DialogSelect, "选择账号", "", options)
	m.dialog.SetSize(m.width, m.height)
	m.viewState = ViewSelectAccount

	return m, nil
}

// showBucketSelector 显示 Bucket 选择器
func (m *Model) showBucketSelector() (tea.Model, tea.Cmd) {
	if len(m.buckets) == 0 {
		m.statusBar.SetMessage("没有可用的 Bucket", components.MessageWarning)
		return m, nil
	}

	options := make([]string, len(m.buckets))
	for i, b := range m.buckets {
		options[i] = b.Name
	}

	m.dialog.Show(components.DialogSelect, "选择 Bucket", "", options)
	m.dialog.SetSize(m.width, m.height)
	m.viewState = ViewSelectBucket

	return m, nil
}

// showTaskQueue 显示任务队列
func (m *Model) showTaskQueue() (tea.Model, tea.Cmd) {
	m.viewState = ViewQueue
	m.taskQueue.SetSize(m.width-4, m.height-8)
	return m, m.taskQueueTickCmd()
}

// updateQueue 处理任务队列视图的按键
func (m *Model) updateQueue(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "t", "q":
		m.viewState = ViewBrowse
		return m, nil

	case "up", "k":
		m.taskQueue.MoveUp()
		return m, nil

	case "down", "j":
		m.taskQueue.MoveDown()
		return m, nil

	case "left", "h", "pgup":
		m.taskQueue.PageUp()
		return m, nil

	case "right", "l", "pgdown":
		m.taskQueue.PageDown()
		return m, nil

	case "p":
		// 暂停/继续任务（优先处理选中的）
		if m.taskQueue.GetSelectedCount() > 0 {
			count := m.taskQueue.PauseSelected()
			if count > 0 {
				m.statusBar.SetMessage(fmt.Sprintf("已暂停 %d 个任务", count), components.MessageInfo)
				return m, m.startNextTaskCmd()
			}
		} else if task := m.taskQueue.GetSelectedTask(); task != nil {
			if task.CanPause() {
				task.Pause()
				m.statusBar.SetMessage(fmt.Sprintf("已暂停: %s", task.Name), components.MessageInfo)
				// 暂停后启动下一个等待的任务
				return m, m.startNextTaskCmd()
			} else if task.Status == components.TaskStatusPaused {
				task.Resume()
				m.statusBar.SetMessage(fmt.Sprintf("已继续: %s", task.Name), components.MessageInfo)
			}
		}
		return m, nil

	case "c", "x":
		// 取消任务（优先处理选中的）
		if m.taskQueue.GetSelectedCount() > 0 {
			count := m.taskQueue.CancelSelected()
			if count > 0 {
				m.statusBar.SetMessage(fmt.Sprintf("已取消 %d 个任务", count), components.MessageInfo)
			}
		} else if task := m.taskQueue.GetSelectedTask(); task != nil {
			if task.CanCancel() {
				task.Cancel()
				m.statusBar.SetMessage(fmt.Sprintf("已取消: %s", task.Name), components.MessageInfo)
			}
		}
		return m, nil

	case "r":
		// 重试失败/取消的任务（优先处理选中的）
		if m.taskQueue.GetSelectedCount() > 0 {
			selectedTasks := m.taskQueue.GetSelectedTasks()
			count := 0
			for _, task := range selectedTasks {
				if task.CanRetry() {
					newTask := components.NewTask(task.Type, task.Name, task.LocalPath, task.RemoteKey, task.Bucket, task.Size)
					m.taskQueue.RemoveTask(task.ID)
					m.taskQueue.AddTask(newTask)
					count++
				}
			}
			if count > 0 {
				m.taskQueue.ClearSelection()
				m.statusBar.SetMessage(fmt.Sprintf("已重试 %d 个任务", count), components.MessageInfo)
				return m, m.startNextTaskCmd()
			}
		} else if task := m.taskQueue.GetSelectedTask(); task != nil {
			if task.CanRetry() {
				// 重新创建任务
				newTask := components.NewTask(task.Type, task.Name, task.LocalPath, task.RemoteKey, task.Bucket, task.Size)
				m.taskQueue.RemoveTask(task.ID)
				m.taskQueue.AddTask(newTask)
				m.statusBar.SetMessage(fmt.Sprintf("已重新添加: %s", task.Name), components.MessageInfo)
				return m, m.startNextTaskCmd()
			}
		}
		return m, nil

	case "d", "delete":
		// 删除已完成/失败/取消的任务（优先处理选中的）
		if m.taskQueue.GetSelectedCount() > 0 {
			count := m.taskQueue.DeleteSelected()
			if count > 0 {
				m.statusBar.SetMessage(fmt.Sprintf("已删除 %d 个任务", count), components.MessageInfo)
			}
		} else if task := m.taskQueue.GetSelectedTask(); task != nil {
			if task.CanDelete() {
				m.taskQueue.RemoveTask(task.ID)
				m.statusBar.SetMessage(fmt.Sprintf("已删除: %s", task.Name), components.MessageInfo)
			}
		}
		return m, nil

	case "C":
		// 清除所有已完成的任务
		m.taskQueue.ClearCompleted()
		m.statusBar.SetMessage("已清除完成的任务", components.MessageInfo)
		return m, nil

	case " ":
		// 空格键切换选中状态
		m.taskQueue.ToggleSelect()
		return m, nil

	case "ctrl+a":
		// 全选当前页面
		m.taskQueue.SelectAll()
		m.statusBar.SetMessage("已全选当前页面", components.MessageInfo)
		return m, nil

	case "esc":
		// ESC 清除选择
		if m.taskQueue.GetSelectedCount() > 0 {
			m.taskQueue.ClearSelection()
			m.statusBar.SetMessage("已取消选择", components.MessageInfo)
			return m, nil
		}
		m.viewState = ViewBrowse
		return m, nil

	case "P":
		// 全部暂停
		count := m.taskQueue.PauseAll()
		if count > 0 {
			m.statusBar.SetMessage(fmt.Sprintf("已暂停 %d 个任务", count), components.MessageInfo)
			// 暂停后启动等待的任务
			return m, m.startNextTaskCmd()
		}
		return m, nil

	case "X":
		// 全部取消
		count := m.taskQueue.CancelAll()
		if count > 0 {
			m.statusBar.SetMessage(fmt.Sprintf("已取消 %d 个任务", count), components.MessageInfo)
		}
		return m, nil

	case "R":
		// 全部重试失败/取消的任务
		retryableTasks := m.taskQueue.GetRetryableTasks()
		if len(retryableTasks) == 0 {
			m.statusBar.SetMessage("没有可重试的任务", components.MessageWarning)
			return m, nil
		}
		for _, task := range retryableTasks {
			newTask := components.NewTask(task.Type, task.Name, task.LocalPath, task.RemoteKey, task.Bucket, task.Size)
			m.taskQueue.RemoveTask(task.ID)
			m.taskQueue.AddTask(newTask)
		}
		m.statusBar.SetMessage(fmt.Sprintf("已重试 %d 个任务", len(retryableTasks)), components.MessageInfo)
		return m, m.startNextTaskCmd()

	case "D":
		// 全部删除已完成/失败/取消的任务
		count := m.taskQueue.DeleteAll()
		if count > 0 {
			m.statusBar.SetMessage(fmt.Sprintf("已删除 %d 个任务", count), components.MessageInfo)
		}
		return m, nil
	}

	return m, nil
}

// taskQueueTickCmd 任务队列定时刷新
func (m *Model) taskQueueTickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*200, func(t time.Time) tea.Msg {
		return taskQueueTickMsg{}
	})
}

// startNextTaskCmd 启动下一个等待中的任务
func (m *Model) startNextTaskCmd() tea.Cmd {
	// 检查是否有空闲的任务槽位
	runningCount := m.taskQueue.GetRunningCount()
	if runningCount >= m.taskQueue.MaxConcurrent() {
		return nil
	}

	// 获取等待中的任务
	pendingTasks := m.taskQueue.GetPendingTasks()
	if len(pendingTasks) == 0 {
		return nil
	}

	// 启动第一个等待中的任务
	task := pendingTasks[0]
	task.SetStatus(components.TaskStatusRunning)

	// 递归启动更多任务（如果还有槽位和等待的任务）
	return tea.Batch(m.executeTaskCmd(task), m.startNextTaskCmd())
}

// executeTaskCmd 执行任务
func (m *Model) executeTaskCmd(task *components.Task) tea.Cmd {
	return func() tea.Msg {
		var err error

		if task.Type == components.TaskTypeDownload {
			err = m.executeDownloadTask(task)
		} else {
			err = m.executeUploadTask(task)
		}

		return taskCompletedMsg{
			taskID: task.ID,
			err:    err,
		}
	}
}

// executeDownloadTask 执行下载任务
func (m *Model) executeDownloadTask(task *components.Task) error {
	ctx := task.Context()

	// 创建下载目录，保留云端完整路径结构
	downloadDir := config.Get().Settings.DownloadDir
	// 保留云端路径结构：downloadDir/bucket/remote/path/file.txt
	savePath := filepath.Join(downloadDir, task.Bucket, task.RemoteKey)
	if err := os.MkdirAll(filepath.Dir(savePath), 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	req := storage.DownloadRequest{
		Bucket:   task.Bucket,
		Key:      task.RemoteKey,
		SavePath: savePath,
	}

	// 带进度回调的下载
	progressCallback := func(current, total int64) {
		// 检查是否暂停
		if !task.WaitIfPaused() {
			return // 任务被取消
		}
		task.SetProgress(current)
	}

	if err := m.client.DownloadObject(ctx, req, progressCallback); err != nil {
		if ctx.Err() != nil {
			return nil // 任务被取消，不算错误
		}
		return err
	}

	return nil
}

// executeUploadTask 执行上传任务
func (m *Model) executeUploadTask(task *components.Task) error {
	ctx := task.Context()

	req := storage.UploadRequest{
		Bucket:   task.Bucket,
		Key:      task.RemoteKey,
		FilePath: task.LocalPath,
	}

	// 带进度回调的上传
	progressCallback := func(current, total int64) {
		// 检查是否暂停
		if !task.WaitIfPaused() {
			return // 任务被取消
		}
		task.SetProgress(current)
	}

	if err := m.client.UploadObject(ctx, req, progressCallback); err != nil {
		if ctx.Err() != nil {
			return nil // 任务被取消，不算错误
		}
		return err
	}

	return nil
}

// loadObjectsCmd 加载对象的命令
func (m *Model) loadObjectsCmd() tea.Msg {
	return m.loadObjects()
}

// buildAccountTree 构建账号和 bucket 的树形结构
func (m *Model) buildAccountTree() {
	var nodes []*components.TreeNode

	for i, acc := range m.accounts {
		// 创建账号节点
		accountNode := &components.TreeNode{
			Name:     acc.Name,
			Provider: acc.Provider,
			Type:     components.NodeTypeAccount,
			Level:    0,
			Expanded: i == 0, // 默认展开第一个账号
			IsLast:   i == len(m.accounts)-1,
		}

		// 添加 bucket 子节点
		var bucketNodes []*components.TreeNode

		// 使用 accountBuckets 中的数据
		if buckets, ok := m.accountBuckets[acc.Name]; ok {
			for j, bucketName := range buckets {
				nodeType := components.NodeTypeBucket
				// 如果是提示信息，不作为可选节点
				if bucketName == "(无法获取 Buckets)" {
					nodeType = components.NodeTypeFile // 使用文件类型表示不可选
				}
				bucketNode := &components.TreeNode{
					Name:   bucketName,
					Path:   bucketName,
					Type:   nodeType,
					Level:  1,
					IsLast: j == len(buckets)-1,
				}
				bucketNodes = append(bucketNodes, bucketNode)
			}
		}

		accountNode.Children = bucketNodes
		nodes = append(nodes, accountNode)
	}

	m.tree.SetNodes(nodes)
}

// updateLayout 更新布局
func (m *Model) updateLayout() {
	// 内容区域高度计算（与 View 保持一致）
	// 总高度 = header(1) + 换行(1) + content + 换行(1) + statusBar(1) + 换行(1) + help(1) = 6 + content
	contentHeight := m.height - 6
	if contentHeight < 1 {
		contentHeight = 1
	}

	// 树和列表宽度分配
	treeWidth := m.width / 4
	listWidth := m.width - treeWidth - 3

	// 设置组件尺寸
	m.header.SetSize(m.width)
	m.tree.SetSize(treeWidth, contentHeight)
	m.fileList.SetSize(listWidth, contentHeight)
	m.statusBar.SetSize(m.width)
	m.help.SetSize(m.width)
	m.search.SetSize(m.width / 2)
	m.dialog.SetSize(m.width, m.height)
	m.progress.SetSize(m.width-4, 3)
	m.filePicker.SetSize(m.width-4, contentHeight)
	m.taskQueue.SetSize(m.width-4, contentHeight)
}

// updateFileList 更新文件列表
func (m *Model) updateFileList() {
	var items []components.FileItem

	// 添加目录
	for _, prefix := range m.prefixes {
		name := strings.TrimPrefix(prefix, m.currentPath)
		name = strings.TrimSuffix(name, "/")
		items = append(items, components.FileItem{
			Name:  name,
			Key:   prefix,
			IsDir: true,
		})
	}

	// 添加文件
	for _, obj := range m.objects {
		// 跳过目录本身
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		name := strings.TrimPrefix(obj.Key, m.currentPath)
		items = append(items, components.FileItem{
			Name:         name,
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified,
			IsDir:        false,
		})
	}

	if m.searchQuery != "" {
		m.fileList.SetItems(m.filteredItems)
	} else {
		m.fileList.SetItems(items)
	}
	m.updateStatusBarPageInfo()
}

// updateStatusBarPageInfo 更新状态栏分页信息
func (m *Model) updateStatusBarPageInfo() {
	current, total := m.fileList.GetPageInfo()
	m.statusBar.SetPageInfo(current, total)
}

// filterFiles 根据搜索词过滤文件
func (m *Model) filterFiles() {
	query := strings.ToLower(m.searchQuery)
	if query == "" {
		m.updateFileList()
		return
	}

	var filtered []components.FileItem

	// 过滤目录
	for _, prefix := range m.prefixes {
		name := strings.TrimPrefix(prefix, m.currentPath)
		name = strings.TrimSuffix(name, "/")
		if strings.Contains(strings.ToLower(name), query) {
			filtered = append(filtered, components.FileItem{
				Name:  name,
				Key:   prefix,
				IsDir: true,
			})
		}
	}

	// 过滤文件
	for _, obj := range m.objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		name := strings.TrimPrefix(obj.Key, m.currentPath)
		if strings.Contains(strings.ToLower(name), query) {
			filtered = append(filtered, components.FileItem{
				Name:         name,
				Key:          obj.Key,
				Size:         obj.Size,
				LastModified: obj.LastModified,
				IsDir:        false,
			})
		}
	}

	m.filteredItems = filtered
	m.fileList.Reset()
	m.fileList.SetItems(filtered)
	m.search.SetResults(len(filtered))
	m.updateStatusBarPageInfo()
}

// View 实现 tea.Model 接口
func (m *Model) View() string {
	if !m.ready {
		return "正在加载..."
	}

	if m.quitting {
		return "再见！\n"
	}

	var b strings.Builder

	// 头部
	b.WriteString(m.header.View())
	b.WriteString("\n")

	// 主内容区域高度计算
	// 基础: header(1) + 换行(1) + content + 换行(1) + statusBar(1) + 换行(1) + help(2) = 7 + content
	baseHeight := 7
	extraLines := 0
	if m.viewState == ViewSearch || m.viewState == ViewGotoPath {
		extraLines = 2 // 搜索框 + 换行
	} else if m.viewState == ViewSelectLocalFile {
		extraLines = 4 // title(1) + 换行(1) + hint(1) + 换行(1)
	}
	contentHeight := m.height - baseHeight - extraLines
	if contentHeight < 1 {
		contentHeight = 1
	}

	// 本地文件选择模式
	if m.viewState == ViewSelectLocalFile {
		// 显示文件选择器（使用调整后的高度）
		pickerStyle := m.styles.PanelActive.Width(m.width - 4).Height(contentHeight)
		title := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")).
			Bold(true).
			Render("📤 选择要上传的本地文件/目录")
		hint := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Render("  [Space]选择  [Enter]确认  [Backspace]返回上级  [h]显示隐藏文件  [Esc]取消")

		b.WriteString(title + "\n")
		b.WriteString(hint + "\n")
		b.WriteString(pickerStyle.Render(m.filePicker.View()))
		b.WriteString("\n")

		// 状态栏
		b.WriteString(m.statusBar.View())
		b.WriteString("\n")

		// 帮助栏
		b.WriteString(m.help.View())

		// 对话框覆盖层
		if m.dialog.Visible {
			return m.dialog.View()
		}

		return b.String()
	}

	// 任务队列视图
	if m.viewState == ViewQueue {
		// 任务队列占满整个内容区域，不显示底部帮助栏
		queueHeight := m.height - 5 // header + hint1 + hint2 + statusbar
		queueStyle := m.styles.PanelActive.Width(m.width - 2).Height(queueHeight)
		m.taskQueue.SetSize(m.width-4, queueHeight)

		hint1 := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8")).
			Render("  [↑↓]移动 [←→]翻页 [Space]选择 [Ctrl+A]全选 [p]暂停 [c]取消 [r]重试 [d]删除 [q]返回")
		hint2 := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")).
			Render("  [P]全部暂停 [X]全部取消 [R]全部重试 [D]全部删除 [C]清除已完成 [Esc]取消选择")

		b.WriteString(queueStyle.Render(m.taskQueue.View()))
		b.WriteString("\n")
		b.WriteString(hint1)
		b.WriteString("\n")
		b.WriteString(hint2)
		b.WriteString("\n")

		// 状态栏
		b.WriteString(m.statusBar.View())

		return b.String()
	}

	// 左侧树和右侧列表
	treeWidth := m.width / 4
	listWidth := m.width - treeWidth - 3

	// 树面板
	var treeStyle lipgloss.Style
	if m.focus == FocusTree {
		treeStyle = m.styles.PanelActive
	} else {
		treeStyle = m.styles.Panel
	}
	treePanel := treeStyle.Width(treeWidth).Height(contentHeight).Render(m.tree.View())

	// 列表面板
	var listStyle lipgloss.Style
	if m.focus == FocusList {
		listStyle = m.styles.PanelActive
	} else {
		listStyle = m.styles.Panel
	}
	listPanel := listStyle.Width(listWidth).Height(contentHeight).Render(m.fileList.View())

	// 水平拼接
	content := lipgloss.JoinHorizontal(lipgloss.Top, treePanel, " ", listPanel)
	b.WriteString(content)
	b.WriteString("\n")

	// 搜索框（如果激活）
	if m.viewState == ViewSearch {
		searchBox := m.styles.SearchBox.Render(m.searchInput.View())
		b.WriteString(searchBox)
		b.WriteString("\n")
	}

	// 跳转路径输入框（如果激活）
	if m.viewState == ViewGotoPath {
		gotoBox := m.styles.SearchBox.Render("跳转到: " + m.gotoInput.View())
		b.WriteString(gotoBox)
		b.WriteString("\n")
	}

	// 状态栏
	b.WriteString(m.statusBar.View())
	b.WriteString("\n")

	// 帮助栏
	b.WriteString(m.help.View())

	// 对话框覆盖层
	if m.dialog.Visible {
		return m.dialog.View()
	}

	// 确保输出行数固定，避免屏幕闪烁
	output := b.String()
	lines := strings.Split(output, "\n")
	// 如果行数不足，补充空行；如果行数过多，截断
	for len(lines) < m.height {
		lines = append(lines, "")
	}
	if len(lines) > m.height {
		lines = lines[:m.height]
	}
	return strings.Join(lines, "\n")
}
