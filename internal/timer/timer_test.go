package timer

import (
	"testing"
	"time"

	"pomogo/internal/config"
)

func TestNewEngine(t *testing.T) {
	cfg := config.DefaultConfig()
	engine := NewEngine(cfg)

	if engine.GetSessionType() != Focus {
		t.Errorf("Expected initial session type to be Focus, got %v", engine.GetSessionType())
	}

	if engine.GetStatus() != Idle {
		t.Errorf("Expected initial status to be Idle, got %v", engine.GetStatus())
	}

	if engine.GetRemaining() != cfg.FocusDuration {
		t.Errorf("Expected initial remaining to be %v, got %v", cfg.FocusDuration, engine.GetRemaining())
	}

	if engine.GetCompletedFocus() != 0 {
		t.Errorf("Expected initial completed focus to be 0, got %d", engine.GetCompletedFocus())
	}
}

func TestStart(t *testing.T) {
	cfg := config.DefaultConfig()
	engine := NewEngine(cfg)

	// Test starting from Idle
	err := engine.Start()
	if err != nil {
		t.Errorf("Start() returned error: %v", err)
	}
	if engine.GetStatus() != Running {
		t.Errorf("Expected status to be Running after Start(), got %v", engine.GetStatus())
	}

	// Test starting when already running (should be no-op)
	err = engine.Start()
	if err != nil {
		t.Errorf("Start() when running returned error: %v", err)
	}
	if engine.GetStatus() != Running {
		t.Errorf("Expected status to still be Running, got %v", engine.GetStatus())
	}
}

func TestPause(t *testing.T) {
	cfg := config.DefaultConfig()
	engine := NewEngine(cfg)

	// Test pausing when not running (should be no-op)
	err := engine.Pause()
	if err != nil {
		t.Errorf("Pause() when idle returned error: %v", err)
	}
	if engine.GetStatus() != Idle {
		t.Errorf("Expected status to still be Idle, got %v", engine.GetStatus())
	}

	// Start then pause
	engine.Start()
	err = engine.Pause()
	if err != nil {
		t.Errorf("Pause() returned error: %v", err)
	}
	if engine.GetStatus() != Paused {
		t.Errorf("Expected status to be Paused after Pause(), got %v", engine.GetStatus())
	}
}

func TestTick(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.TickInterval = time.Second
	cfg.FocusDuration = 5 * time.Second
	engine := NewEngine(cfg)

	// Test tick when not running
	completed, err := engine.Tick()
	if err != nil {
		t.Errorf("Tick() when idle returned error: %v", err)
	}
	if completed {
		t.Error("Expected Tick() to not complete when idle")
	}
	if engine.GetRemaining() != cfg.FocusDuration {
		t.Errorf("Expected remaining to be unchanged when idle, got %v", engine.GetRemaining())
	}

	// Start and tick
	engine.Start()
	completed, err = engine.Tick()
	if err != nil {
		t.Errorf("Tick() returned error: %v", err)
	}
	if completed {
		t.Error("Expected Tick() to not complete after one tick")
	}
	expectedRemaining := cfg.FocusDuration - cfg.TickInterval
	if engine.GetRemaining() != expectedRemaining {
		t.Errorf("Expected remaining to be %v, got %v", expectedRemaining, engine.GetRemaining())
	}
}

func TestTickCompletion(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.TickInterval = time.Second
	cfg.FocusDuration = 2 * time.Second
	engine := NewEngine(cfg)

	engine.Start()

	// First tick - not complete
	completed, _ := engine.Tick()
	if completed {
		t.Error("Expected first tick to not complete")
	}

	// Second tick - should complete
	completed, _ = engine.Tick()
	if !completed {
		t.Error("Expected second tick to complete")
	}

	if engine.GetStatus() != Completed {
		t.Errorf("Expected status to be Completed, got %v", engine.GetStatus())
	}

	if engine.GetRemaining() != 0 {
		t.Errorf("Expected remaining to be 0, got %v", engine.GetRemaining())
	}
}

func TestReset(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.TickInterval = time.Second
	cfg.FocusDuration = 5 * time.Second
	engine := NewEngine(cfg)

	// Start, tick, then reset
	engine.Start()
	engine.Tick()
	engine.Tick()

	err := engine.Reset()
	if err != nil {
		t.Errorf("Reset() returned error: %v", err)
	}

	if engine.GetStatus() != Idle {
		t.Errorf("Expected status to be Idle after Reset(), got %v", engine.GetStatus())
	}

	if engine.GetRemaining() != cfg.FocusDuration {
		t.Errorf("Expected remaining to be reset to %v, got %v", cfg.FocusDuration, engine.GetRemaining())
	}
}

func TestNextSession(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.LongBreakInterval = 4
	engine := NewEngine(cfg)

	// Complete first focus session
	engine.Start()
	engine.remaining = 0
	engine.status = Completed

	// Should go to short break
	engine.NextSession()
	if engine.GetSessionType() != ShortBreak {
		t.Errorf("Expected ShortBreak after first focus, got %v", engine.GetSessionType())
	}
	if engine.GetCompletedFocus() != 1 {
		t.Errorf("Expected 1 completed focus, got %d", engine.GetCompletedFocus())
	}

	// Complete short break
	engine.remaining = 0
	engine.status = Completed
	engine.NextSession()
	if engine.GetSessionType() != Focus {
		t.Errorf("Expected Focus after short break, got %v", engine.GetSessionType())
	}

	// Complete 2 more focus sessions (we already have 1, so this makes 3 total)
	for i := 0; i < 2; i++ {
		engine.remaining = 0
		engine.status = Completed
		engine.NextSession() // To break
		engine.remaining = 0
		engine.status = Completed
		engine.NextSession() // To focus
	}

	// Now we should have 3 completed focus sessions
	if engine.GetCompletedFocus() != 3 {
		t.Errorf("Expected 3 completed focus, got %d", engine.GetCompletedFocus())
	}

	// Complete the 4th focus session (this should trigger long break)
	engine.remaining = 0
	engine.status = Completed
	engine.NextSession()

	// Should go to long break (every 4 sessions)
	if engine.GetSessionType() != LongBreak {
		t.Errorf("Expected LongBreak after 4th focus, got %v", engine.GetSessionType())
	}
}

func TestProgress(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.FocusDuration = 10 * time.Second
	engine := NewEngine(cfg)

	// Initial progress should be 0
	progress := engine.GetProgress()
	if progress != 0.0 {
		t.Errorf("Expected initial progress to be 0.0, got %f", progress)
	}

	// Set remaining to half
	engine.remaining = 5 * time.Second
	progress = engine.GetProgress()
	if progress != 0.5 {
		t.Errorf("Expected progress to be 0.5, got %f", progress)
	}

	// Set remaining to 0
	engine.remaining = 0
	progress = engine.GetProgress()
	if progress != 1.0 {
		t.Errorf("Expected progress to be 1.0, got %f", progress)
	}
}

func TestCanStart(t *testing.T) {
	cfg := config.DefaultConfig()
	engine := NewEngine(cfg)

	if !engine.CanStart() {
		t.Error("Expected CanStart() to be true when idle")
	}

	engine.Start()
	if engine.CanStart() {
		t.Error("Expected CanStart() to be false when running")
	}

	engine.Pause()
	if !engine.CanStart() {
		t.Error("Expected CanStart() to be true when paused")
	}

	engine.remaining = 0
	engine.status = Completed
	if engine.CanStart() {
		t.Error("Expected CanStart() to be false when completed")
	}
}

func TestCanPause(t *testing.T) {
	cfg := config.DefaultConfig()
	engine := NewEngine(cfg)

	if engine.CanPause() {
		t.Error("Expected CanPause() to be false when idle")
	}

	engine.Start()
	if !engine.CanPause() {
		t.Error("Expected CanPause() to be true when running")
	}

	engine.Pause()
	if engine.CanPause() {
		t.Error("Expected CanPause() to be false when paused")
	}
}

func TestSessionTypeString(t *testing.T) {
	tests := []struct {
		input    SessionType
		expected string
	}{
		{Focus, "Focus"},
		{ShortBreak, "Short Break"},
		{LongBreak, "Long Break"},
		{SessionType(999), "Unknown"},
	}

	for _, test := range tests {
		result := test.input.String()
		if result != test.expected {
			t.Errorf("SessionType(%d).String() = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestTimerStatusString(t *testing.T) {
	tests := []struct {
		input    TimerStatus
		expected string
	}{
		{Idle, "Idle"},
		{Running, "Running"},
		{Paused, "Paused"},
		{Completed, "Completed"},
		{TimerStatus(999), "Unknown"},
	}

	for _, test := range tests {
		result := test.input.String()
		if result != test.expected {
			t.Errorf("TimerStatus(%d).String() = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestRemainingNeverNegative(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.TickInterval = 5 * time.Second
	cfg.FocusDuration = 3 * time.Second
	engine := NewEngine(cfg)

	engine.Start()
	completed, _ := engine.Tick()

	if !completed {
		t.Error("Expected tick to complete when tick > duration")
	}

	if engine.GetRemaining() < 0 {
		t.Errorf("Remaining time should never be negative, got %v", engine.GetRemaining())
	}

	if engine.GetRemaining() != 0 {
		t.Errorf("Expected remaining to be 0 after over-tick, got %v", engine.GetRemaining())
	}
}
