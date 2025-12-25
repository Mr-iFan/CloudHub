package components

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// TaskType 任务类型
type TaskType int

const (
	TaskTypeUpload TaskType = iota
	TaskTypeDownload
)

func (t TaskType) String() string {
	switch t {
	case TaskTypeUpload:
		return "上传"
	case TaskTypeDownload:
		return "下载"
	default:
		return "未知"
	}
}

func (t TaskType) Icon() string {
	switch t {
	case TaskTypeUpload:
		return "📤"
	case TaskTypeDownload:
		return "📥"
	default:
		return "📦"
	}
}

// TaskStatus 任务状态
type TaskStatus int

const (
	TaskStatusPending TaskStatus = iota
	TaskStatusRunning
	TaskStatusPaused
	TaskStatusCompleted
	TaskStatusFailed
	TaskStatusCancelled
)

func (s TaskStatus) String() string {
	switch s {
	case TaskStatusPending:
		return "等待中"
	case TaskStatusRunning:
		return "进行中"
	case TaskStatusPaused:
		return "已暂停"
	case TaskStatusCompleted:
		return "已完成"
	case TaskStatusFailed:
		return "失败"
	case TaskStatusCancelled:
		return "已取消"
	default:
		return "未知"
	}
}

func (s TaskStatus) Icon() string {
	switch s {
	case TaskStatusPending:
		return "⏳"
	case TaskStatusRunning:
		return "▶️"
	case TaskStatusPaused:
		return "⏸️"
	case TaskStatusCompleted:
		return "✅"
	case TaskStatusFailed:
		return "❌"
	case TaskStatusCancelled:
		return "🚫"
	default:
		return "❓"
	}
}

// Task 任务
type Task struct {
	ID          string
	Type        TaskType
	Status      TaskStatus
	Name        string    // 文件/目录名称
	LocalPath   string    // 本地路径
	RemoteKey   string    // 远程路径
	Bucket      string    // 存储桶
	Size        int64     // 文件大小
	Current     int64     // 当前进度
	Error       error     // 错误信息
	CreatedAt   time.Time // 创建时间
	StartedAt   time.Time // 开始时间
	CompletedAt time.Time // 完成时间
	Speed       float64   // 当前速度 (bytes/s)
	ctx         context.Context
	cancel      context.CancelFunc
	pauseCh     chan struct{} // 暂停通道
	resumeCh    chan struct{} // 恢复通道
	isPaused    bool
	mu          sync.RWMutex
}

// NewTask 创建新任务
func NewTask(taskType TaskType, name, localPath, remoteKey, bucket string, size int64) *Task {
	ctx, cancel := context.WithCancel(context.Background())
	return &Task{
		ID:        fmt.Sprintf("%d-%s", time.Now().UnixNano(), name),
		Type:      taskType,
		Status:    TaskStatusPending,
		Name:      name,
		LocalPath: localPath,
		RemoteKey: remoteKey,
		Bucket:    bucket,
		Size:      size,
		CreatedAt: time.Now(),
		ctx:       ctx,
		cancel:    cancel,
		pauseCh:   make(chan struct{}),
		resumeCh:  make(chan struct{}),
	}
}

// Context 获取任务上下文
func (t *Task) Context() context.Context {
	return t.ctx
}

// Cancel 取消任务
func (t *Task) Cancel() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Status == TaskStatusRunning || t.Status == TaskStatusPending || t.Status == TaskStatusPaused {
		t.Status = TaskStatusCancelled
		t.cancel()
		// 如果是暂停状态，需要唤醒它以便退出
		if t.isPaused {
			t.isPaused = false
			close(t.resumeCh)
		}
	}
}

// Pause 暂停任务
func (t *Task) Pause() {
	t.mu.Lock()
	defer t.mu.Unlock()
	// 等待中和运行中的任务都可以暂停
	if t.Status == TaskStatusRunning || t.Status == TaskStatusPending {
		t.Status = TaskStatusPaused
		t.isPaused = true
		t.pauseCh = make(chan struct{})
		t.resumeCh = make(chan struct{})
	}
}

// CanPause 检查任务是否可以暂停
func (t *Task) CanPause() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Status == TaskStatusRunning || t.Status == TaskStatusPending
}

// CanCancel 检查任务是否可以取消
func (t *Task) CanCancel() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Status == TaskStatusRunning || t.Status == TaskStatusPending || t.Status == TaskStatusPaused
}

// CanRetry 检查任务是否可以重试
func (t *Task) CanRetry() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled
}

// CanDelete 检查任务是否可以删除
func (t *Task) CanDelete() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled
}

// Resume 继续任务
func (t *Task) Resume() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Status == TaskStatusPaused {
		t.Status = TaskStatusRunning
		t.isPaused = false
		close(t.resumeCh)
	}
}

// IsPaused 检查任务是否暂停
func (t *Task) IsPaused() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.isPaused
}

// WaitIfPaused 如果任务暂停则等待恢复
func (t *Task) WaitIfPaused() bool {
	t.mu.RLock()
	if !t.isPaused {
		t.mu.RUnlock()
		return true
	}
	resumeCh := t.resumeCh
	t.mu.RUnlock()

	select {
	case <-resumeCh:
		return true
	case <-t.ctx.Done():
		return false
	}
}

// SetProgress 设置进度
func (t *Task) SetProgress(current int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Current = current
}

// SetError 设置错误
func (t *Task) SetError(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Error = err
	t.Status = TaskStatusFailed
}

// SetStatus 设置状态
func (t *Task) SetStatus(status TaskStatus) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Status = status
	if status == TaskStatusRunning && t.StartedAt.IsZero() {
		t.StartedAt = time.Now()
	}
	if status == TaskStatusCompleted || status == TaskStatusFailed || status == TaskStatusCancelled {
		t.CompletedAt = time.Now()
	}
}

// GetProgress 获取进度百分比
func (t *Task) GetProgress() float64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.Size <= 0 {
		return 0
	}
	return float64(t.Current) / float64(t.Size) * 100
}

// TaskQueue 任务队列
type TaskQueue struct {
	mu       sync.RWMutex
	tasks    []*Task
	maxTasks int // 最大并发任务数
	Width    int
	Height   int
	Styles   TaskQueueStyles
	cursor   int            // 当前光标位置
	offset   int            // 滚动偏移
	selected map[string]bool // 选中的任务ID集合
}

// TaskQueueStyles 任务队列样式
type TaskQueueStyles struct {
	Title           lipgloss.Style
	Header          lipgloss.Style
	Item            lipgloss.Style
	ItemSelected    lipgloss.Style
	Progress        lipgloss.Style
	ProgressFill    lipgloss.Style
	StatusPending   lipgloss.Style
	StatusRunning   lipgloss.Style
	StatusPaused    lipgloss.Style
	StatusCompleted lipgloss.Style
	StatusFailed    lipgloss.Style
	StatusCancelled lipgloss.Style
	Size            lipgloss.Style
	Speed           lipgloss.Style
	Empty           lipgloss.Style
}

// DefaultTaskQueueStyles 默认任务队列样式
func DefaultTaskQueueStyles() TaskQueueStyles {
	return TaskQueueStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")).
			Bold(true).
			MarginBottom(1),
		Header: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")).
			Bold(true),
		Item: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
		ItemSelected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#334155")).
			Bold(true),
		Progress: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155")),
		ProgressFill: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")),
		StatusPending: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		StatusRunning: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")),
		StatusPaused: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B")),
		StatusCompleted: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#10B981")),
		StatusFailed: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EF4444")),
		StatusCancelled: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9CA3AF")),
		Size: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")),
		Speed: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#06B6D4")),
		Empty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")).
			Italic(true),
	}
}

// NewTaskQueue 创建新的任务队列
func NewTaskQueue(maxConcurrent int) *TaskQueue {
	if maxConcurrent <= 0 {
		maxConcurrent = 5
	}
	return &TaskQueue{
		tasks:    make([]*Task, 0),
		maxTasks: maxConcurrent,
		Styles:   DefaultTaskQueueStyles(),
		selected: make(map[string]bool),
	}
}

// SetSize 设置尺寸
func (q *TaskQueue) SetSize(width, height int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Width = width
	q.Height = height
}

// AddTask 添加任务
func (q *TaskQueue) AddTask(task *Task) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.tasks = append(q.tasks, task)
}

// RemoveTask 移除任务
func (q *TaskQueue) RemoveTask(taskID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, t := range q.tasks {
		if t.ID == taskID {
			q.tasks = append(q.tasks[:i], q.tasks[i+1:]...)
			if q.cursor >= len(q.tasks) && q.cursor > 0 {
				q.cursor--
			}
			return
		}
	}
}

// GetTask 获取任务
func (q *TaskQueue) GetTask(taskID string) *Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	for _, t := range q.tasks {
		if t.ID == taskID {
			return t
		}
	}
	return nil
}

// GetAllTasks 获取所有任务
func (q *TaskQueue) GetAllTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	result := make([]*Task, len(q.tasks))
	copy(result, q.tasks)
	return result
}

// GetPendingTasks 获取等待中的任务
func (q *TaskQueue) GetPendingTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var result []*Task
	for _, t := range q.tasks {
		if t.Status == TaskStatusPending {
			result = append(result, t)
		}
	}
	return result
}

// GetRunningTasks 获取运行中的任务
func (q *TaskQueue) GetRunningTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var result []*Task
	for _, t := range q.tasks {
		if t.Status == TaskStatusRunning {
			result = append(result, t)
		}
	}
	return result
}

// GetRunningCount 获取运行中的任务数量
func (q *TaskQueue) GetRunningCount() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	count := 0
	for _, t := range q.tasks {
		if t.Status == TaskStatusRunning {
			count++
		}
	}
	return count
}

// GetSelectedTask 获取当前选中的任务
func (q *TaskQueue) GetSelectedTask() *Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if len(q.tasks) == 0 || q.cursor < 0 || q.cursor >= len(q.tasks) {
		return nil
	}
	return q.tasks[q.cursor]
}

// MoveUp 向上移动选择
func (q *TaskQueue) MoveUp() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.cursor > 0 {
		q.cursor--
		if q.cursor < q.offset {
			q.offset = q.cursor
		}
	}
}

// MoveDown 向下移动选择
func (q *TaskQueue) MoveDown() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.cursor < len(q.tasks)-1 {
		q.cursor++
		visibleItems := q.Height - 4 // 减去标题和帮助行
		if visibleItems < 1 {
			visibleItems = 1
		}
		if q.cursor >= q.offset+visibleItems {
			q.offset = q.cursor - visibleItems + 1
		}
	}
}

// PageUp 向上翻页
func (q *TaskQueue) PageUp() {
	q.mu.Lock()
	defer q.mu.Unlock()
	visibleItems := q.Height - 4
	if visibleItems < 1 {
		visibleItems = 1
	}
	q.cursor -= visibleItems
	if q.cursor < 0 {
		q.cursor = 0
	}
	q.offset -= visibleItems
	if q.offset < 0 {
		q.offset = 0
	}
}

// PageDown 向下翻页
func (q *TaskQueue) PageDown() {
	q.mu.Lock()
	defer q.mu.Unlock()
	visibleItems := q.Height - 4
	if visibleItems < 1 {
		visibleItems = 1
	}
	q.cursor += visibleItems
	if q.cursor >= len(q.tasks) {
		q.cursor = len(q.tasks) - 1
	}
	if q.cursor < 0 {
		q.cursor = 0
	}
	// 调整偏移量
	if q.cursor >= q.offset+visibleItems {
		q.offset = q.cursor - visibleItems + 1
	}
}

// ClearCompleted 清除已完成的任务
func (q *TaskQueue) ClearCompleted() {
	q.mu.Lock()
	defer q.mu.Unlock()
	var remaining []*Task
	for _, t := range q.tasks {
		if t.Status != TaskStatusCompleted && t.Status != TaskStatusCancelled && t.Status != TaskStatusFailed {
			remaining = append(remaining, t)
		} else {
			delete(q.selected, t.ID)
		}
	}
	q.tasks = remaining
	if q.cursor >= len(q.tasks) {
		q.cursor = len(q.tasks) - 1
	}
	if q.cursor < 0 {
		q.cursor = 0
	}
}

// ToggleSelect 切换当前任务的选中状态
func (q *TaskQueue) ToggleSelect() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.tasks) == 0 || q.cursor < 0 || q.cursor >= len(q.tasks) {
		return
	}
	task := q.tasks[q.cursor]
	if q.selected[task.ID] {
		delete(q.selected, task.ID)
	} else {
		q.selected[task.ID] = true
	}
}

// SelectAll 全选当前页面的任务
func (q *TaskQueue) SelectAll() {
	q.mu.Lock()
	defer q.mu.Unlock()
	visibleItems := q.Height - 4
	if visibleItems < 1 {
		visibleItems = len(q.tasks)
	}
	endIdx := q.offset + visibleItems
	if endIdx > len(q.tasks) {
		endIdx = len(q.tasks)
	}
	for i := q.offset; i < endIdx; i++ {
		q.selected[q.tasks[i].ID] = true
	}
}

// ClearSelection 清除所有选中
func (q *TaskQueue) ClearSelection() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.selected = make(map[string]bool)
}

// GetSelectedTasks 获取所有选中的任务
func (q *TaskQueue) GetSelectedTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var result []*Task
	for _, t := range q.tasks {
		if q.selected[t.ID] {
			result = append(result, t)
		}
	}
	return result
}

// GetSelectedCount 获取选中数量
func (q *TaskQueue) GetSelectedCount() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.selected)
}

// IsSelected 检查任务是否被选中
func (q *TaskQueue) IsSelected(taskID string) bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.selected[taskID]
}

// PauseAll 暂停所有可暂停的任务（等待中和运行中）
func (q *TaskQueue) PauseAll() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	count := 0
	for _, t := range q.tasks {
		if t.CanPause() {
			t.Pause()
			count++
		}
	}
	return count
}

// CancelAll 取消所有可取消的任务（等待中、运行中、暂停中）
func (q *TaskQueue) CancelAll() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	count := 0
	for _, t := range q.tasks {
		if t.CanCancel() {
			t.Cancel()
			count++
		}
	}
	return count
}

// DeleteAll 删除所有已完成/失败/取消的任务
func (q *TaskQueue) DeleteAll() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	var remaining []*Task
	count := 0
	for _, t := range q.tasks {
		if t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled {
			delete(q.selected, t.ID)
			count++
		} else {
			remaining = append(remaining, t)
		}
	}
	q.tasks = remaining
	if q.cursor >= len(q.tasks) {
		q.cursor = len(q.tasks) - 1
	}
	if q.cursor < 0 {
		q.cursor = 0
	}
	return count
}

// GetRetryableTasks 获取所有可重试的任务（失败/取消）
func (q *TaskQueue) GetRetryableTasks() []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	var result []*Task
	for _, t := range q.tasks {
		if t.CanRetry() {
			result = append(result, t)
		}
	}
	return result
}

// PauseSelected 暂停选中的任务（等待中和运行中）
func (q *TaskQueue) PauseSelected() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	count := 0
	for _, t := range q.tasks {
		if q.selected[t.ID] && t.CanPause() {
			t.Pause()
			count++
		}
	}
	return count
}

// CancelSelected 取消选中的任务（等待中、运行中、暂停中）
func (q *TaskQueue) CancelSelected() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	count := 0
	for _, t := range q.tasks {
		if q.selected[t.ID] && t.CanCancel() {
			t.Cancel()
			count++
		}
	}
	return count
}

// DeleteSelected 删除选中的已完成/失败/取消的任务
func (q *TaskQueue) DeleteSelected() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	var remaining []*Task
	count := 0
	for _, t := range q.tasks {
		if q.selected[t.ID] && (t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled) {
			delete(q.selected, t.ID)
			count++
		} else {
			remaining = append(remaining, t)
		}
	}
	q.tasks = remaining
	if q.cursor >= len(q.tasks) {
		q.cursor = len(q.tasks) - 1
	}
	if q.cursor < 0 {
		q.cursor = 0
	}
	return count
}

// GetTaskCount 获取任务统计
func (q *TaskQueue) GetTaskCount() (total, pending, running, completed, failed int) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	for _, t := range q.tasks {
		total++
		switch t.Status {
		case TaskStatusPending:
			pending++
		case TaskStatusRunning:
			running++
		case TaskStatusCompleted:
			completed++
		case TaskStatusFailed, TaskStatusCancelled:
			failed++
		}
	}
	return
}

// MaxConcurrent 获取最大并发数
func (q *TaskQueue) MaxConcurrent() int {
	return q.maxTasks
}

// IsEmpty 检查队列是否为空
func (q *TaskQueue) IsEmpty() bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.tasks) == 0
}

// View 渲染任务队列视图
func (q *TaskQueue) View() string {
	q.mu.RLock()
	defer q.mu.RUnlock()

	var b strings.Builder

	// 标题和统计
	total, pending, running, completed, failed := q.getTaskCountLocked()
	selectedCount := len(q.selected)
	var title string
	if selectedCount > 0 {
		title = fmt.Sprintf("📋 任务队列 (共 %d 项: %d 等待, %d 进行中, %d 完成, %d 失败/取消) [已选 %d 项]",
			total, pending, running, completed, failed, selectedCount)
	} else {
		title = fmt.Sprintf("📋 任务队列 (共 %d 项: %d 等待, %d 进行中, %d 完成, %d 失败/取消)",
			total, pending, running, completed, failed)
	}
	b.WriteString(q.Styles.Title.Render(title))
	b.WriteString("\n\n")

	if len(q.tasks) == 0 {
		b.WriteString(q.Styles.Empty.Render("  暂无任务"))
		b.WriteString("\n")
		return b.String()
	}

	// 计算可见区域
	visibleItems := q.Height - 6 // 减去标题、帮助行等
	if visibleItems < 1 {
		visibleItems = len(q.tasks)
	}

	endIdx := q.offset + visibleItems
	if endIdx > len(q.tasks) {
		endIdx = len(q.tasks)
	}

	// 渲染任务列表
	for i := q.offset; i < endIdx; i++ {
		task := q.tasks[i]
		line := q.renderTask(task, i == q.cursor)
		b.WriteString(line)
		b.WriteString("\n")
	}

	// 滚动提示
	if q.offset > 0 || endIdx < len(q.tasks) {
		scrollInfo := fmt.Sprintf("\n  显示 %d-%d / %d", q.offset+1, endIdx, len(q.tasks))
		b.WriteString(q.Styles.Size.Render(scrollInfo))
	}

	return b.String()
}

// getTaskCountLocked 获取任务统计（需要在锁内调用）
func (q *TaskQueue) getTaskCountLocked() (total, pending, running, completed, failed int) {
	for _, t := range q.tasks {
		total++
		switch t.Status {
		case TaskStatusPending:
			pending++
		case TaskStatusRunning:
			running++
		case TaskStatusCompleted:
			completed++
		case TaskStatusFailed, TaskStatusCancelled:
			failed++
		case TaskStatusPaused:
			pending++ // 暂停的算在等待中
		}
	}
	return
}

// renderTask 渲染单个任务
func (q *TaskQueue) renderTask(task *Task, isCursor bool) string {
	var b strings.Builder

	// 多选标记
	if q.selected[task.ID] {
		b.WriteString("✓ ")
	} else {
		b.WriteString("  ")
	}

	// 光标指示器
	if isCursor {
		b.WriteString("▸ ")
	} else {
		b.WriteString("  ")
	}

	// 任务类型图标
	b.WriteString(task.Type.Icon())
	b.WriteString(" ")

	// 计算可用宽度
	// 总宽度 - 多选标记(2) - 光标(2) - 图标(3) - 状态(10) - 进度条(30) - 大小(20) - 间隔(5)
	maxNameWidth := q.Width - 72
	if maxNameWidth < 20 {
		maxNameWidth = 20
	}

	// 文件名（截断显示，支持中文）
	name := truncateStringByWidth(task.Name, maxNameWidth-3)
	if lipgloss.Width(task.Name) > maxNameWidth {
		name = name + "..."
	}
	name = padTaskString(name, maxNameWidth)

	// 状态（中文状态需要正确对齐）
	statusStr := task.Status.String()
	statusStr = padTaskString(statusStr, 8)
	statusStyle := q.getStatusStyle(task.Status)

	// 进度条宽度根据屏幕宽度调整
	progressBarWidth := 25
	if q.Width > 120 {
		progressBarWidth = 30
	}
	progressBar := q.renderProgressBar(task, progressBarWidth)

	// 大小
	sizeStr := fmt.Sprintf("%s/%s", formatTaskSize(task.Current), formatTaskSize(task.Size))

	// 组装行
	if isCursor {
		b.WriteString(q.Styles.ItemSelected.Render(name))
	} else {
		b.WriteString(q.Styles.Item.Render(name))
	}
	b.WriteString(" ")
	b.WriteString(statusStyle.Render(statusStr))
	b.WriteString(" ")
	b.WriteString(progressBar)
	b.WriteString(" ")
	b.WriteString(q.Styles.Size.Render(sizeStr))

	// 错误信息
	if task.Error != nil {
		errMsg := task.Error.Error()
		if len(errMsg) > 30 {
			errMsg = errMsg[:27] + "..."
		}
		b.WriteString(" ")
		b.WriteString(q.Styles.StatusFailed.Render("(" + errMsg + ")"))
	}

	return b.String()
}

// padTaskString 右填充字符串到指定显示宽度（支持中文）
func padTaskString(s string, width int) string {
	currentWidth := lipgloss.Width(s)
	if currentWidth >= width {
		return truncateStringByWidth(s, width)
	}
	return s + strings.Repeat(" ", width-currentWidth)
}

// renderProgressBar 渲染进度条
func (q *TaskQueue) renderProgressBar(task *Task, width int) string {
	percent := task.GetProgress()
	filled := int(float64(width) * percent / 100)
	if filled > width {
		filled = width
	}
	empty := width - filled

	bar := q.Styles.ProgressFill.Render(strings.Repeat("█", filled)) +
		q.Styles.Progress.Render(strings.Repeat("░", empty))

	return fmt.Sprintf("%s %5.1f%%", bar, percent)
}

// getStatusStyle 获取状态对应的样式
func (q *TaskQueue) getStatusStyle(status TaskStatus) lipgloss.Style {
	switch status {
	case TaskStatusPending:
		return q.Styles.StatusPending
	case TaskStatusRunning:
		return q.Styles.StatusRunning
	case TaskStatusPaused:
		return q.Styles.StatusPaused
	case TaskStatusCompleted:
		return q.Styles.StatusCompleted
	case TaskStatusFailed:
		return q.Styles.StatusFailed
	case TaskStatusCancelled:
		return q.Styles.StatusCancelled
	default:
		return q.Styles.Item
	}
}

// formatTaskSize 格式化任务文件大小
func formatTaskSize(size int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
		TB = 1024 * GB
	)

	switch {
	case size >= TB:
		return fmt.Sprintf("%.1fTB", float64(size)/TB)
	case size >= GB:
		return fmt.Sprintf("%.1fGB", float64(size)/GB)
	case size >= MB:
		return fmt.Sprintf("%.1fMB", float64(size)/MB)
	case size >= KB:
		return fmt.Sprintf("%.1fKB", float64(size)/KB)
	default:
		return fmt.Sprintf("%dB", size)
	}
}
