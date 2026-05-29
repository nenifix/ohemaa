package tui

import (
	"fmt"
	"strings"
)

func (m *Model) renderHeader() string {
	return styleTitle.Render(" Ohemaa v1.0.0 ") + styleStatus.Render(m.status)
}

func (m *Model) renderSeparator() string {
	width := m.width - 2
	if width < 10 {
		width = 10
	}
	return styleStatus.Render(strings.Repeat("-", width))
}

func (m *Model) renderStatusBar() string {
	left := fmt.Sprintf(" Mode: %s", "chat")
	right := fmt.Sprintf("Workers: %d ", m.engine.ActiveCount())
	gap := m.width - len(left) - len(right) - 4
	if gap < 1 {
		gap = 1
	}
	return styleStatus.Render(left + strings.Repeat(" ", gap) + right)
}

func (m *Model) renderHelp() string {
	var lines []string
	lines = append(lines, styleTitle.Render(" Ohemaa Help"))
	lines = append(lines, styleStatus.Render("─"))
	lines = append(lines, styleOutput.Render("Ctrl+C    Exit"))
	lines = append(lines, styleOutput.Render("Enter     Send message"))
	lines = append(lines, styleOutput.Render("/help     Show commands"))
	lines = append(lines, styleOutput.Render("/new      New session"))
	lines = append(lines, styleOutput.Render("/status   System diagnostics"))
	lines = append(lines, styleOutput.Render("/stop     Kill all workers"))
	return strings.Join(lines, "\n")
}