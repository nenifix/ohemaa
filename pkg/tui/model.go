package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nenifix/ohemaa/pkg/commands"
	"github.com/nenifix/ohemaa/pkg/db"
	"github.com/nenifix/ohemaa/pkg/graph"
	"github.com/nenifix/ohemaa/pkg/telegram"
)

var (
	styleBg       = lipgloss.NewStyle().Background(lipgloss.Color("#0D1117"))
	styleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#58a6ff")).Background(lipgloss.Color("#0D1117"))
	stylePrompt   = lipgloss.NewStyle().Foreground(lipgloss.Color("#d4a843")).Background(lipgloss.Color("#0D1117"))
	styleOutput   = lipgloss.NewStyle().Foreground(lipgloss.Color("#c9d1d9")).Background(lipgloss.Color("#0D1117"))
	styleStatus   = lipgloss.NewStyle().Foreground(lipgloss.Color("#484f58")).Background(lipgloss.Color("#0D1117"))
	styleBorder   = lipgloss.NewStyle().BorderStyle(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#30363d")).Background(lipgloss.Color("#0D1117"))
)

type Model struct {
	db        *db.DB
	engine    *graph.Engine
	registry  *commands.Registry
	bot       *telegram.Bot
	input     textinput.Model
	viewport  viewport.Model
	messages  []string
	width     int
	height    int
	status    string
	quitting  bool
}

type Config struct {
	HomeDir   string
	DBPath    string
	MCPConfig string
	Version   string
}

func Run(cfg *Config, database *db.DB, engine *graph.Engine, registry *commands.Registry, bot *telegram.Bot) {
	input := textinput.New()
	input.Placeholder = "Type message or /command..."
	input.Focus()
	input.Prompt = stylePrompt.Render(" > ")
	input.Width = 80

	vp := viewport.New(80, 20)

	m := &Model{
		db:       database,
		engine:   engine,
		registry: registry,
		bot:      bot,
		input:    input,
		viewport: vp,
		messages: []string{
			styleTitle.Render(" Ohemaa v1.0.0"),
			styleStatus.Render(" Developed by nenifix.com"),
			styleStatus.Render(" Type /help for commands, Ctrl+C to exit"),
			"",
		},
		status: "Ready",
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(stderr(), "TUI error: %v\n", err)
	}
}

func (m *Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit
		case tea.KeyEnter:
			input := strings.TrimSpace(m.input.Value())
			if input == "" {
				return m, nil
			}
			m.messages = append(m.messages, stylePrompt.Render(" > ")+input)
			m.input.SetValue("")
			if strings.HasPrefix(input, "/") {
				isCmd, err := m.registry.Execute(nil, input)
				if err != nil {
					m.messages = append(m.messages, styleOutput.Render("Error: "+err.Error()))
				} else if isCmd {
					m.messages = append(m.messages, styleOutput.Render("Command executed."))
				}
			} else {
				m.messages = append(m.messages, styleOutput.Render("Processing: "+input))
				m.messages = append(m.messages, styleOutput.Render("[AI response would appear here]"))
			}
			m.viewport.SetContent(strings.Join(m.messages, "\n"))
			m.viewport.GotoBottom()
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport.Width = msg.Width - 4
		m.viewport.Height = msg.Height - 6
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) View() string {
	if m.quitting {
		return styleOutput.Render("Goodbye.\n")
	}

	header := styleTitle.Render(" Ohemaa v1.0.0 ") + styleStatus.Render("v1.0.0")
	line := strings.Repeat("-", m.width-2)
	border := styleBorder.Render(
		header + "\n" +
			styleStatus.Render(line) + "\n\n" +
			m.viewport.View() + "\n\n" +
			styleStatus.Render(line) + "\n" +
			m.input.View() + "\n" +
			styleStatus.Render(" "+m.status),
	)
	return border
}

func stderr() *strings.Builder {
	return &strings.Builder{}
}