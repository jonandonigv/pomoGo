# What is the Pomodoro Technique?

The Pomodoro technique is a time management method in which you do focused work during 25 minute intervals, known as pomodors and take five minute break.

## How does Pomodoro work?

1. Get your to-do list and a timer
2. Set your timer for 25 minutes, and focus on a single task until the timer rings.
3. When your session ends, mark off one Pomodoro and record what you completed.
4. Then enjoy a five minute break.
5. After four pomodoros, take a longer, more restorative 15-30 minute break.

The 25 minute work sprints are the core of the method, but Pomodoro practice also includes three rules for getting the most out of each interval:
1. **Break down complex projects**: If a task requires more than four pomodoros, it needs to be divided into smaller, actionable steps.
2. **Small task go together**: Any task that will take less than one pomodoro should be combined with other simple task.
3. **Once a Pomodoro is set, it must ring:** The Pomodoro is an indivisible unit of time and can not be broken, especially not to check incoming email, team chats, or text messages. Any ideas, task, or request that come up should be noted to return to later.
In the event of an unavoidable disruption, take your five minute break and start again.

# TUI Pomodoro Timer (Go + Bubble Tea)

## 1. Purpose & Scope

This document describes the design of a **Terminal User Interface (TUI) Pomodoro Timer** implemented in **Go**, using:

- **Bubble Tea** for state management and event handling
    
- **Lip Gloss** for layout and styling
    

The application strictly adheres to the **Pomodoro Technique**, while remaining **highly configurable**, **keyboard-driven**, and **portable** across Unix-like systems.

The design emphasizes:

- Clear separation of concerns
    
- Deterministic state transitions
    
- Testability of core timing logic
    
- Minimal but expressive UI
    

---

## 2. Pomodoro Technique Constraints

The application enforces the canonical Pomodoro workflow:

1. **Focus Session** (default: 25 minutes)
    
2. **Short Break** after each focus session (default: 5 minutes)
    
3. **Long Break** after N focus sessions (default: every 4 sessions, 15–30 minutes)
    

Rules enforced by the system:

- A break cannot start unless a focus session completes
    
- A focus session cannot start while a break is active
    
- Session counters persist until reset
    

These constraints are embedded in the **state machine**, not the UI layer.

---

## 3. High-Level Architecture

```
┌────────────┐
│   main()   │
└─────┬──────┘
      │
┌─────▼──────────────┐
│ Bubble Tea Program │
└─────┬──────────────┘
      │
┌─────▼──────────────┐
│     Model          │
│  (App State)       │
└─────┬──────────────┘
      │
┌─────▼──────────────┐
│   Timer Engine     │
│ (Pure Logic)       │
└─────┬──────────────┘
      │
┌─────▼──────────────┐
│ Configuration      │
│  (File + Flags)    │
└────────────────────┘
```

Key idea: **UI reacts to state; it does not drive business logic**.

---

## 4. Core State Model

### 4.1 Session Types

```go
type SessionType int

const (
    Focus SessionType = iota
    ShortBreak
    LongBreak
)
```

### 4.2 Timer Status

```go
type TimerStatus int

const (
    Idle TimerStatus = iota
    Running
    Paused
    Completed
)
```

### 4.3 Application Model

```go
type Model struct {
    sessionType    SessionType
    status         TimerStatus

    remaining      time.Duration
    total          time.Duration

    completedFocus int

    config         Config

    width, height  int
}
```

Invariants:

- `remaining <= total`
    
- `completedFocus` increments **only** on successful focus completion
    

---

## 5. Timer Engine (Pure Logic Layer)

The timer engine is isolated from Bubble Tea to allow:

- Deterministic testing
    
- Reuse in other interfaces (CLI, GUI)
    

### Responsibilities

- Tick handling
    
- Session transitions
    
- Pomodoro rule enforcement
    

### State Transition Logic

```
Focus → Short Break → Focus → ... → Long Break
```

Rules:

- If `completedFocus % longBreakInterval == 0`, trigger Long Break
    
- Otherwise trigger Short Break
    

No UI code exists in this layer.

---

## 6. Configuration System

### 6.1 Configurable Parameters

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

### 6.2 Configuration Sources (Priority Order)

1. CLI flags
    
2. Config file (`~/.config/pomodoro/config.yaml`)
    
3. Defaults
    

### Example YAML

```yaml
focus_duration: 25m
short_break_duration: 5m
long_break_duration: 15m
long_break_interval: 4
auto_start_next: false
sound_enabled: true
```

---

## 7. Bubble Tea Update Loop

### Messages

```go
type TickMsg time.Time
type StartMsg struct{}
type PauseMsg struct{}
type ResetMsg struct{}
type SessionCompleteMsg struct{}
```

### Update Responsibilities

- Translate key input → intent
    
- Dispatch timer commands
    
- Apply **pure state transitions**
    

No timing math occurs directly in the `Update()` function.

---

## 8. Keyboard Controls

|Key|Action|
|---|---|
|`space`|Start / Pause|
|`r`|Reset current session|
|`n`|Skip to next session (optional)|
|`q`|Quit|
|`?`|Help|

Key bindings are configurable.

---

## 9. UI Layout (Lip Gloss)

### Sections

1. **Header** – Session type and progress
    
2. **Timer Display** – MM:SS (large font style)
    
3. **Progress Bar** – Visual completion
    
4. **Stats** – Completed Pomodoros
    
5. **Footer** – Key hints
    

### Styling Principles

- High contrast
    
- Minimal color palette
    
- ANSI-safe
    
- Responsive to terminal resize
    

---

## 10. Accessibility & UX

- No mouse dependency
    
- Colorblind-safe defaults
    
- Optional sound alerts
    
- Clear paused vs running indicators
    

---

## 11. Persistence (Optional Extension)

Persist across restarts:

- Completed focus count
    
- Current session + remaining time
    

Simple JSON or BoltDB-backed store.

---

## 12. Testing Strategy

### Unit Tests

- Timer transitions
    
- Pomodoro rule enforcement
    
- Configuration parsing
    

### Property Tests

- Remaining time never negative
    
- Invalid state transitions rejected
    

### Manual Tests

- Terminal resizing
    
- Suspend / resume
    

---

## 13. Future Enhancements

- Daily statistics view
    
- Task labeling per Pomodoro
    
- Export to CSV
    
- Remote sync (e.g., GitHub Gist)
    

---

## 14. Non-Goals

- No GUI
    
- No calendar integration
    
- No user accounts
    

---

## 15. Summary

This design treats the Pomodoro timer as a **state machine with strict invariants**, using Bubble Tea purely as a reactive shell. The result is a robust, testable, and extensible TUI application that faithfully implements the Pomodoro technique while remaining pleasant to use.



