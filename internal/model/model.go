package model

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"pomogo/internal/config"
	"pomogo/internal/timer"
	"pomogo/internal/ui"
)

// TickMsg is sent on each timer tick
type TickMsg time.Time

// Model represents the Bubble Tea application model
type Model struct {
	engine   *timer.Engine
	config   config.Config
	styles   ui.Styles
	width    int
	height   int
	showHelp bool
	quitting bool
}

// NewModel creates a new Bubble Tea model
func NewModel(cfg config.Config) Model {
	return Model{
		engine:   timer.NewEngine(cfg),
		config:   cfg,
		styles:   ui.NewStyles(),
		width:    80,
		height:   24,
		showHelp: false,
		quitting: false,
	}
}

// Init initializes the Bubble Tea program
func (m Model) Init() tea.Cmd {
	return tickCmd(m.config.TickInterval)
}

// tickCmd returns a command that sends a TickMsg after the given duration
func tickCmd(interval time.Duration) tea.Cmd {
	return tea.Tick(interval, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case TickMsg:
		return m.handleTick()

	default:
		return m, nil
	}
}

// handleKeyMsg handles keyboard input
func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Handle quit first
	if msg.String() == "q" && !m.showHelp {
		m.quitting = true
		return m, tea.Quit
	}

	// Toggle help screen
	if msg.String() == "?" {
		m.showHelp = !m.showHelp
		return m, nil
	}

	// If help is shown, any key closes it
	if m.showHelp {
		m.showHelp = false
		return m, nil
	}

	// Handle timer controls
	switch msg.String() {
	case " ":
		// Space: start/pause
		if m.engine.CanPause() {
			m.engine.Pause()
		} else if m.engine.CanStart() {
			m.engine.Start()
		}

	case "r":
		// r: reset
		if m.engine.CanReset() {
			m.engine.Reset()
		}

	case "n":
		// n: next session
		if m.engine.CanSkip() {
			m.engine.NextSession()
		}
	}

	return m, nil
}

// handleTick handles timer ticks
func (m Model) handleTick() (tea.Model, tea.Cmd) {
	completed, _ := m.engine.Tick()

	if completed {
		// Session completed - transition to next
		if m.config.AutoStartNext {
			m.engine.NextSession()
			m.engine.Start()
		} else {
			m.engine.NextSession()
		}
	}

	return m, tickCmd(m.config.TickInterval)
}

// View renders the UI
func (m Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	if m.showHelp {
		return m.styles.RenderHelpScreen()
	}

	// Build the UI components
	title := m.styles.Title.Render("pomoGo")
	sessionType := m.styles.RenderSessionType(m.engine.GetSessionType())
	status := m.styles.RenderStatus(m.engine.GetStatus())
	timer := m.styles.RenderTimer(m.engine.GetRemaining(), m.engine.GetStatus())

	// Progress bar
	progressBarWidth := m.width - 4
	if progressBarWidth < 10 {
		progressBarWidth = 10
	}
	progressBar := m.styles.RenderProgressBar(m.engine.GetProgress(), progressBarWidth)

	stats := m.styles.RenderStats(m.engine.GetCompletedFocus())
	help := m.styles.RenderHelp()

	// Layout
	header := lipgloss.JoinHorizontal(lipgloss.Left, title, "  ", sessionType, " • ", status)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		header,
		"",
		timer,
		progressBar,
		stats,
		"",
		help,
	)

	// Center the content
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
