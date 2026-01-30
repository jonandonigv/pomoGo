package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration
type Config struct {
	FocusDuration      time.Duration `yaml:"focus_duration"`
	ShortBreakDuration time.Duration `yaml:"short_break_duration"`
	LongBreakDuration  time.Duration `yaml:"long_break_duration"`
	LongBreakInterval  int           `yaml:"long_break_interval"`
	AutoStartNext      bool          `yaml:"auto_start_next"`
	TickInterval       time.Duration `yaml:"tick_interval"`
	SoundEnabled       bool          `yaml:"sound_enabled"`
	SoundFile          string        `yaml:"sound_file"`
}

// DefaultConfig returns the default configuration values
func DefaultConfig() Config {
	return Config{
		FocusDuration:      25 * time.Minute,
		ShortBreakDuration: 5 * time.Minute,
		LongBreakDuration:  15 * time.Minute,
		LongBreakInterval:  4,
		AutoStartNext:      false,
		TickInterval:       time.Second,
		SoundEnabled:       false,
		SoundFile:          "",
	}
}

// Load loads configuration with the following priority:
// 1. CLI flags (highest priority)
// 2. Config file
// 3. Defaults (lowest priority)
func Load() (Config, error) {
	cfg := DefaultConfig()

	// Try to load from config file first
	if err := loadFromFile(&cfg); err != nil && !os.IsNotExist(err) {
		return cfg, fmt.Errorf("failed to load config file: %w", err)
	}

	// Override with CLI flags
	if err := loadFromFlags(&cfg); err != nil {
		return cfg, fmt.Errorf("failed to parse CLI flags: %w", err)
	}

	return cfg, nil
}

// loadFromFile loads configuration from the config file if it exists
func loadFromFile(cfg *Config) error {
	configPath := getConfigPath()

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(data, cfg)
}

// getConfigPath returns the path to the config file
func getConfigPath() string {
	if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
		return filepath.Join(xdgConfig, "pomodoro", "config.yaml")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return filepath.Join(home, ".config", "pomodoro", "config.yaml")
}

// loadFromFlags parses CLI flags and updates the config
func loadFromFlags(cfg *Config) error {
	var (
		focusDuration      string
		shortBreakDuration string
		longBreakDuration  string
		longBreakInterval  int
		autoStartNext      bool
		tickInterval       string
		soundEnabled       bool
		soundFile          string
	)

	// Create a new flag set to avoid conflicts in tests
	fs := flag.NewFlagSet("pomogo", flag.ContinueOnError)
	fs.StringVar(&focusDuration, "focus-duration", "", "Focus session duration (e.g., 25m)")
	fs.StringVar(&shortBreakDuration, "short-break", "", "Short break duration (e.g., 5m)")
	fs.StringVar(&longBreakDuration, "long-break", "", "Long break duration (e.g., 15m)")
	fs.IntVar(&longBreakInterval, "long-break-interval", 0, "Number of focus sessions before long break")
	fs.BoolVar(&autoStartNext, "auto-start", false, "Auto-start next session")
	fs.StringVar(&tickInterval, "tick-interval", "", "Timer tick interval (e.g., 1s)")
	fs.BoolVar(&soundEnabled, "sound", false, "Enable sound notifications")
	fs.StringVar(&soundFile, "sound-file", "", "Path to sound file")

	// Only parse if not already parsed (avoid double parsing)
	if !flag.Parsed() {
		flag.Parse()
	}

	// Parse and apply duration flags
	if focusDuration != "" {
		d, err := time.ParseDuration(focusDuration)
		if err != nil {
			return fmt.Errorf("invalid focus duration: %w", err)
		}
		cfg.FocusDuration = d
	}

	if shortBreakDuration != "" {
		d, err := time.ParseDuration(shortBreakDuration)
		if err != nil {
			return fmt.Errorf("invalid short break duration: %w", err)
		}
		cfg.ShortBreakDuration = d
	}

	if longBreakDuration != "" {
		d, err := time.ParseDuration(longBreakDuration)
		if err != nil {
			return fmt.Errorf("invalid long break duration: %w", err)
		}
		cfg.LongBreakDuration = d
	}

	if longBreakInterval > 0 {
		cfg.LongBreakInterval = longBreakInterval
	}

	if tickInterval != "" {
		d, err := time.ParseDuration(tickInterval)
		if err != nil {
			return fmt.Errorf("invalid tick interval: %w", err)
		}
		cfg.TickInterval = d
	}

	// Only override bool flags if they were explicitly set
	// Check if the flag was actually provided by looking at command line args
	for i, arg := range os.Args[1:] {
		if arg == "--auto-start" || arg == "-auto-start" {
			cfg.AutoStartNext = autoStartNext
		}
		if arg == "--sound" || arg == "-sound" {
			cfg.SoundEnabled = soundEnabled
		}
		// Handle -auto-start=true or --auto-start=true format
		if i < len(os.Args)-2 {
			nextArg := os.Args[i+2]
			if (arg == "--auto-start" || arg == "-auto-start") && nextArg == "true" {
				cfg.AutoStartNext = true
			}
			if (arg == "--sound" || arg == "-sound") && nextArg == "true" {
				cfg.SoundEnabled = true
			}
		}
	}

	if soundFile != "" {
		cfg.SoundFile = soundFile
	}

	return nil
}
