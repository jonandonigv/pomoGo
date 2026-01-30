# Agents.md - AI Agent Instructions for pomoGo

## Project Overview

**pomoGo** is a Terminal User Interface (TUI) Pomodoro Timer built in Go using:
- **Bubble Tea** - State management and event handling
- **Lip Gloss** - Layout and styling

The application strictly implements the Pomodoro Technique with configurable timers, keyboard-driven controls, and a clean terminal interface.

## Core Architecture

### Technology Stack
- Language: Go (latest stable)
- Framework: Bubble Tea (TUI framework)
- Styling: Lip Gloss
- Config: YAML

### Key Design Principles
1. **UI reacts to state; it does not drive business logic**
2. **Clear separation of concerns** between UI, timer engine, and configuration
3. **Deterministic state transitions** enforced by state machine
4. **Testability** of core timing logic
5. **Minimal but expressive UI**

### Architecture Layers (bottom to top)
1. **Configuration** - File + CLI flags
2. **Timer Engine** - Pure logic layer (no UI code)
3. **Model** - Application state
4. **Bubble Tea Program** - Update/View loop
5. **main()** - Entry point

## State Model

### Session Types
```go
type SessionType int
const (
    Focus SessionType = iota
    ShortBreak
    LongBreak
)
```

### Timer Status
```go
type TimerStatus int
const (
    Idle TimerStatus = iota
    Running
    Paused
    Completed
)
```

### State Invariants
- `remaining <= total`
- `completedFocus` increments **only** on successful focus completion
- Break cannot start unless focus session completes
- Focus session cannot start while break is active

### Session Flow
```
Focus → Short Break → Focus → ... → Long Break (every N sessions)
```

## Pomodoro Rules

The application enforces these constraints:

1. **Focus Session** (default: 25 minutes)
2. **Short Break** after each focus session (default: 5 minutes)
3. **Long Break** after N focus sessions (default: every 4 sessions, 15-30 minutes)

Rules:
- A break cannot start unless a focus session completes
- A focus session cannot start while a break is active
- Session counters persist until reset
- If `completedFocus % longBreakInterval == 0`, trigger Long Break
- Otherwise trigger Short Break

## Configuration

### Configurable Parameters
```go
type Config struct {
    FocusDuration       time.Duration
    ShortBreakDuration time.Duration
    LongBreakDuration  time.Duration
    LongBreakInterval  int
    AutoStartNext      bool
    TickInterval       time.Duration
    SoundEnabled       bool
    SoundFile          string
}
```

### Configuration Priority (highest to lowest)
1. CLI flags
2. Config file (`~/.config/pomodoro/config.yaml`)
3. Defaults

### Example Config
```yaml
focus_duration: 25m
short_break_duration: 5m
long_break_duration: 15m
long_break_interval: 4
auto_start_next: false
sound_enabled: true
```

## Keyboard Controls

| Key | Action |
|-----|--------|
| `space` | Start / Pause |
| `r` | Reset current session |
| `n` | Skip to next session (optional) |
| `q` | Quit |
| `?` | Help |

Key bindings are configurable.

## UI Layout (Lip Gloss)

### Sections
1. **Header** - Session type and progress
2. **Timer Display** - MM:SS (large font style)
3. **Progress Bar** - Visual completion
4. **Stats** - Completed Pomodoros
5. **Footer** - Key hints

### Styling Principles
- High contrast
- Minimal color palette
- ANSI-safe
- Responsive to terminal resize

## Development Guidelines

### Code Organization
- **No UI code in timer engine** - Keep timing logic pure
- **No timing math in Update()** - Delegate to timer engine
- **State transitions are pure functions** - Testable and deterministic
- **Configuration isolated** - Easy to modify without touching core logic

### Testing Strategy

#### Unit Tests
- Timer transitions
- Pomodoro rule enforcement
- Configuration parsing

#### Property Tests
- Remaining time never negative
- Invalid state transitions rejected

#### Manual Tests
- Terminal resizing
- Suspend / resume

### Accessibility & UX Requirements
- No mouse dependency
- Colorblind-safe defaults
- Optional sound alerts
- Clear paused vs running indicators

## Non-Goals

Do NOT implement:
- GUI (this is strictly TUI)
- Calendar integration
- User accounts

## Future Enhancements (Post-MVP)

- Daily statistics view
- Task labeling per Pomodoro
- Export to CSV
- Remote sync (e.g., GitHub Gist)
- Persistence across restarts (completed focus count, current session state)

## File Structure Convention

```
.
├── main.go              # Entry point
├── internal/
│   ├── model/           # Bubble Tea model
│   ├── timer/           # Timer engine (pure logic)
│   ├── config/          # Configuration handling
│   └── ui/              # Lip Gloss styles and rendering
├── config.yaml          # Example config
└── README.md            # User documentation
```

## Agent Instructions

When working on this codebase:

1. **Respect the architecture** - Keep timer logic in timer engine, UI in UI layer
2. **Follow Go conventions** - Use standard Go formatting and idioms
3. **Maintain testability** - Write pure functions that can be unit tested
4. **Enforce Pomodoro rules** - Rules belong in state machine, not UI
5. **Use Bubble Tea patterns** - Follow the Model-Update-View pattern
6. **Keep it minimal** - This is a focused tool, avoid feature creep
7. **Document invariants** - State invariants must be clear and enforced

## Commands

### Build
```bash
go build -o pomoGo
```

### Run
```bash
go run main.go
# or with flags
go run main.go --focus-duration=30m --short-break=10m
```

### Test
```bash
go test ./...
```

### Lint
```bash
go vet ./...
gofmt -w .
```
