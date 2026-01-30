package timer

import (
	"time"

	"pomogo/internal/config"
)

// SessionType represents the type of Pomodoro session
type SessionType int

const (
	Focus SessionType = iota
	ShortBreak
	LongBreak
)

// String returns the string representation of a session type
func (s SessionType) String() string {
	switch s {
	case Focus:
		return "Focus"
	case ShortBreak:
		return "Short Break"
	case LongBreak:
		return "Long Break"
	default:
		return "Unknown"
	}
}

// TimerStatus represents the current state of the timer
type TimerStatus int

const (
	Idle TimerStatus = iota
	Running
	Paused
	Completed
)

// String returns the string representation of a timer status
func (t TimerStatus) String() string {
	switch t {
	case Idle:
		return "Idle"
	case Running:
		return "Running"
	case Paused:
		return "Paused"
	case Completed:
		return "Completed"
	default:
		return "Unknown"
	}
}

// Engine represents the timer logic engine
type Engine struct {
	sessionType    SessionType
	status         TimerStatus
	remaining      time.Duration
	total          time.Duration
	completedFocus int
	config         config.Config
}

// NewEngine creates a new timer engine with the given configuration
func NewEngine(cfg config.Config) *Engine {
	return &Engine{
		sessionType:    Focus,
		status:         Idle,
		remaining:      cfg.FocusDuration,
		total:          cfg.FocusDuration,
		completedFocus: 0,
		config:         cfg,
	}
}

// Start transitions the timer from Idle or Paused to Running
func (e *Engine) Start() error {
	if e.status == Running {
		return nil // Already running, no-op
	}

	if e.status == Completed {
		return nil // Cannot start a completed session
	}

	e.status = Running
	return nil
}

// Pause transitions the timer from Running to Paused
func (e *Engine) Pause() error {
	if e.status != Running {
		return nil // Can only pause when running
	}

	e.status = Paused
	return nil
}

// Tick decrements the remaining time by the configured tick interval
// Returns true if the session completed during this tick
func (e *Engine) Tick() (completed bool, err error) {
	if e.status != Running {
		return false, nil
	}

	e.remaining -= e.config.TickInterval

	// Ensure remaining never goes negative
	if e.remaining <= 0 {
		e.remaining = 0
		e.status = Completed
		return true, nil
	}

	return false, nil
}

// Reset resets the current session to its initial state
func (e *Engine) Reset() error {
	e.status = Idle
	e.remaining = e.total
	return nil
}

// NextSession transitions to the next appropriate session
// Returns the new session type
func (e *Engine) NextSession() SessionType {
	if e.sessionType == Focus && e.status == Completed {
		// Focus session completed - increment counter
		e.completedFocus++

		// Determine which break to take
		if e.completedFocus%e.config.LongBreakInterval == 0 {
			e.sessionType = LongBreak
			e.total = e.config.LongBreakDuration
		} else {
			e.sessionType = ShortBreak
			e.total = e.config.ShortBreakDuration
		}
	} else if (e.sessionType == ShortBreak || e.sessionType == LongBreak) && e.status == Completed {
		// Break completed - go back to focus
		e.sessionType = Focus
		e.total = e.config.FocusDuration
	} else if e.status != Completed {
		// Skip to next session even if not completed
		if e.sessionType == Focus {
			e.completedFocus++
			if e.completedFocus%e.config.LongBreakInterval == 0 {
				e.sessionType = LongBreak
				e.total = e.config.LongBreakDuration
			} else {
				e.sessionType = ShortBreak
				e.total = e.config.ShortBreakDuration
			}
		} else {
			e.sessionType = Focus
			e.total = e.config.FocusDuration
		}
	}

	e.remaining = e.total
	e.status = Idle

	return e.sessionType
}

// GetSessionType returns the current session type
func (e *Engine) GetSessionType() SessionType {
	return e.sessionType
}

// GetStatus returns the current timer status
func (e *Engine) GetStatus() TimerStatus {
	return e.status
}

// GetRemaining returns the remaining time
func (e *Engine) GetRemaining() time.Duration {
	return e.remaining
}

// GetTotal returns the total duration for the current session
func (e *Engine) GetTotal() time.Duration {
	return e.total
}

// GetCompletedFocus returns the number of completed focus sessions
func (e *Engine) GetCompletedFocus() int {
	return e.completedFocus
}

// GetProgress returns the completion percentage (0.0 to 1.0)
func (e *Engine) GetProgress() float64 {
	if e.total == 0 {
		return 0.0
	}

	elapsed := e.total - e.remaining
	progress := float64(elapsed) / float64(e.total)

	if progress < 0 {
		return 0.0
	}
	if progress > 1 {
		return 1.0
	}

	return progress
}

// CanStart returns true if the timer can be started
func (e *Engine) CanStart() bool {
	return e.status == Idle || e.status == Paused
}

// CanPause returns true if the timer can be paused
func (e *Engine) CanPause() bool {
	return e.status == Running
}

// CanReset returns true if the timer can be reset
func (e *Engine) CanReset() bool {
	return e.status != Completed
}

// CanSkip returns true if the session can be skipped
func (e *Engine) CanSkip() bool {
	return true // Always allow skipping
}
