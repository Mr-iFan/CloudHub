package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// Run 启动 TUI 应用
func Run() error {
	m := NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("运行 TUI 失败: %w", err)
	}

	return nil
}
