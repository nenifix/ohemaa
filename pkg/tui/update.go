package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) handleResize(msg tea.WindowSizeMsg) {
	m.viewport.Width = msg.Width - 4
	m.viewport.Height = msg.Height - 6
	m.input.Width = msg.Width - 8
}

func (m *Model) appendMessage(msg string) {
	m.messages = append(m.messages, msg)
	content := ""
	for i, line := range m.messages {
		if i > 0 {
			content += "\n"
		}
		content += line
	}
	m.viewport.SetContent(content)
	m.viewport.GotoBottom()
}

func (m *Model) setStatus(status string) {
	m.status = status
}

func (m *Model) clearMessages() {
	m.messages = m.messages[:4]
	m.viewport.SetContent("")
}

func (m *Model) updateInputStyle() {
	m.input.Prompt = stylePrompt.Render(" > ")
	m.input.TextStyle = styleOutput
	m.input.PlaceholderStyle = styleStatus
}