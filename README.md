# pomoGo

A Terminal User Interface (TUI) Pomodoro Timer built in Go using [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).

![Pomodoro Technique](https://img.shields.io/badge/Pomodoro-Technique-FF6B6B)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8)
![License](https://img.shields.io/badge/License-MIT-green)

## What is the Pomodoro Technique?

The Pomodoro Technique is a time management method developed by Francesco Cirillo in the late 1980s. It uses a timer to break work into intervals, traditionally 25 minutes in length, separated by short breaks.

**The Rules:**
1. Work for 25 minutes (one "Pomodoro")
2. Take a 5-minute short break
3. Repeat steps 1-2 for 4 cycles
4. Take a longer 15-30 minute break
5. Start again from step 1

## Features

- **Clean TUI Interface** - Beautiful terminal UI with progress bars and color-coded sessions
- **Keyboard Driven** - No mouse required, perfect for terminal workflows
- **Configurable** - Customize durations, intervals, and behavior via config file or CLI flags
- **Pure Logic Engine** - Timer logic is decoupled from UI for testability
- **Session Tracking** - Automatically tracks completed Pomodoros and enforces break rules
- **Auto-start Option** - Optionally auto-start the next session
- **Sound Notifications** - Optional sound alerts when sessions complete (configurable)

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/yourusername/pomoGo.git
cd pomoGo

# Build the binary
go build -o pomoGo

# (Optional) Install to your PATH
mv pomoGo /usr/local/bin/
```

### Requirements

- Go 1.21 or later
- Terminal with Unicode support (for best experience)

## Usage

### Basic Usage

```bash
# Run with default settings (25m focus, 5m short break, 15m long break)
./pomoGo

# Run with custom durations
./pomoGo --focus-duration=30m --short-break=10m --long-break=20m

# Enable auto-start and sound
./pomoGo --auto-start --sound
```

### Keyboard Controls

| Key | Action |
|-----|--------|
| `Space` | Start / Pause the timer |
| `r` | Reset the current session |
| `n` | Skip to the next session |
| `q` | Quit the application |
| `?` | Toggle help screen |

### Configuration

pomoGo can be configured via a YAML config file or CLI flags. CLI flags take precedence over the config file.

**Config file location:**
- Linux/macOS: `~/.config/pomodoro/config.yaml`
- With XDG: `$XDG_CONFIG_HOME/pomodoro/config.yaml`

**Example config.yaml:**

```yaml
# Duration settings
focus_duration: 25m
short_break_duration: 5m
long_break_duration: 15m

# Long break after every N focus sessions
long_break_interval: 4

# Auto-start next session when current completes
auto_start_next: false

# Timer tick interval (how often the display updates)
tick_interval: 1s

# Sound notifications
sound_enabled: false
sound_file: /path/to/your/sound.wav
```

**CLI Flags:**

```bash
./pomoGo \
  --focus-duration=30m \
  --short-break=10m \
  --long-break=20m \
  --long-break-interval=4 \
  --auto-start \
  --tick-interval=1s \
  --sound \
  --sound-file=/path/to/sound.wav
```

## Architecture

pomoGo follows a clean architecture with clear separation of concerns:

```
main.go
├── internal/model/     # Bubble Tea Model (Update/View/Init)
├── internal/timer/     # Pure logic timer engine (no UI code)
├── internal/config/    # Configuration management
└── internal/ui/        # Lip Gloss styling and rendering
```

**Key Design Principles:**
- UI reacts to state; it does not drive business logic
- Timer engine is pure Go with no UI dependencies (testable)
- State transitions are deterministic and enforced by the engine
- Configuration is isolated and easily modifiable

## Development

### Building

```bash
go build -o pomoGo
```

### Testing

```bash
go test ./...
```

### Linting

```bash
go vet ./...
gofmt -w .
```

### Project Structure

```
.
├── main.go              # Entry point
├── internal/
│   ├── model/           # Bubble Tea model and program loop
│   ├── timer/           # Timer engine (pure logic)
│   ├── config/          # Configuration handling
│   └── ui/              # Lip Gloss styles and rendering
├── config.yaml          # Example configuration
├── Agents.md            # AI agent instructions
├── Project.md           # Detailed project specification
└── README.md            # This file
```

## Pomodoro Rules Enforcement

pomoGo strictly enforces Pomodoro Technique rules:

1. **Break cannot start unless focus completes** - You must complete a focus session before taking a break
2. **Focus cannot start during a break** - Break sessions must complete before starting new focus
3. **Long breaks every N sessions** - Automatically schedules long breaks after every 4 focus sessions (configurable)
4. **Session counters persist** - Completed focus count is maintained until reset

## Future Enhancements

- [ ] Daily statistics view
- [ ] Task labeling per Pomodoro
- [ ] Export to CSV
- [ ] Persistence across restarts
- [ ] Remote sync (e.g., GitHub Gist)

## Non-Goals

pomoGo intentionally does NOT implement:
- GUI (this is strictly a TUI application)
- Calendar integration
- User accounts or cloud sync
- Complex project management features

## Contributing

Contributions are welcome! Please ensure:
1. Code follows Go conventions
2. All tests pass (`go test ./...`)
3. Code is formatted (`gofmt -w .`)
4. Timer logic remains in the timer engine (no UI code)
5. Pomodoro rules are enforced in the state machine

## License

MIT License - see LICENSE file for details

## Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - The TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - The styling library
- [Charm](https://charm.sh/) - For creating amazing terminal tools

## Related

- [Pomodoro Technique](https://en.wikipedia.org/wiki/Pomodoro_Technique) - Official technique description
- [pomoGo Project Specification](./Project.md) - Detailed design document
