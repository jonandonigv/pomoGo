package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"pomogo/internal/timer"
)

// Styles holds all UI styles
type Styles struct {
	Title            lipgloss.Style
	Timer            lipgloss.Style
	TimerPaused      lipgloss.Style
	ProgressBar      lipgloss.Style
	ProgressFill     lipgloss.Style
	Stats            lipgloss.Style
	Help             lipgloss.Style
	SessionFocus     lipgloss.Style
	SessionBreak     lipgloss.Style
	SessionLongBreak lipgloss.Style
	StatusRunning    lipgloss.Style
	StatusPaused     lipgloss.Style
	StatusIdle       lipgloss.Style
	Box              lipgloss.Style
}

// NewStyles creates a new Styles instance with default styling
func NewStyles() Styles {
	return Styles{
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1).
			MarginBottom(1),

		Timer: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#353C3A")).
			Padding(1, 3).
			MarginBottom(1),

		TimerPaused: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#6B6B6B")).
			Padding(1, 3).
			MarginBottom(1),

		ProgressBar: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B6B6B")).
			Background(lipgloss.Color("#353C3A")),

		ProgressFill: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Background(lipgloss.Color("#7D56F4")),

		Stats: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FAFAFA")).
			MarginTop(1).
			MarginBottom(1),

		Help: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B6B6B")).
			MarginTop(1),

		SessionFocus: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#04B575")),

		SessionBreak: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00AEFF")),

		SessionLongBreak: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF5F87")),

		StatusRunning: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")),

		StatusPaused: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFCC00")),

		StatusIdle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B6B6B")),

		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 2).
			Margin(1),
	}
}

// FormatDuration formats a duration as MM:SS
func FormatDuration(d time.Duration) string {
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// RenderTimer renders the timer display
func (s Styles) RenderTimer(remaining time.Duration, status timer.TimerStatus) string {
	timeStr := FormatDuration(remaining)

	if status == timer.Paused {
		return s.TimerPaused.Render(timeStr)
	}
	return s.Timer.Render(timeStr)
}

// RenderProgressBar renders a progress bar
func (s Styles) RenderProgressBar(progress float64, width int) string {
	if width < 3 {
		width = 20
	}

	fillWidth := int(float64(width-2) * progress)
	if fillWidth < 0 {
		fillWidth = 0
	}
	if fillWidth > width-2 {
		fillWidth = width - 2
	}

	emptyWidth := width - 2 - fillWidth

	bar := "[" +
		strings.Repeat("█", fillWidth) +
		strings.Repeat("░", emptyWidth) +
		"]"

	return s.ProgressBar.Render(bar)
}

// RenderSessionType renders the session type with appropriate styling
func (s Styles) RenderSessionType(sessionType timer.SessionType) string {
	switch sessionType {
	case timer.Focus:
		return s.SessionFocus.Render("Focus Session")
	case timer.ShortBreak:
		return s.SessionBreak.Render("Short Break")
	case timer.LongBreak:
		return s.SessionLongBreak.Render("Long Break")
	default:
		return "Unknown"
	}
}

// RenderStatus renders the timer status with appropriate styling
func (s Styles) RenderStatus(status timer.TimerStatus) string {
	switch status {
	case timer.Running:
		return s.StatusRunning.Render("Running")
	case timer.Paused:
		return s.StatusPaused.Render("Paused")
	case timer.Idle:
		return s.StatusIdle.Render("Idle")
	case timer.Completed:
		return s.StatusRunning.Render("Completed")
	default:
		return "Unknown"
	}
}

// RenderStats renders the statistics display
func (s Styles) RenderStats(completed int) string {
	return s.Stats.Render(fmt.Sprintf("Completed Pomodoros: %d", completed))
}

// RenderHelp renders the help text
func (s Styles) RenderHelp() string {
	help := "space: start/pause • r: reset • n: next • q: quit • ?: help"
	return s.Help.Render(help)
}

// RenderHelpScreen renders a detailed help screen
func (s Styles) RenderHelpScreen() string {
	help := `
Keyboard Controls:

  space    Start or pause the timer
  r        Reset the current session
  n        Skip to the next session
  q        Quit the application
  ?        Toggle this help screen

Pomodoro Rules:

  • Focus sessions last 25 minutes (configurable)
  • Short breaks last 5 minutes after each focus
  • Long breaks last 15-30 minutes after every 4 focus sessions
  • A break cannot start unless a focus session completes

Press any key to close this help screen.
`
	return s.Box.Render(help)
}
