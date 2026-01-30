package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.FocusDuration != 25*time.Minute {
		t.Errorf("Expected FocusDuration to be 25m, got %v", cfg.FocusDuration)
	}

	if cfg.ShortBreakDuration != 5*time.Minute {
		t.Errorf("Expected ShortBreakDuration to be 5m, got %v", cfg.ShortBreakDuration)
	}

	if cfg.LongBreakDuration != 15*time.Minute {
		t.Errorf("Expected LongBreakDuration to be 15m, got %v", cfg.LongBreakDuration)
	}

	if cfg.LongBreakInterval != 4 {
		t.Errorf("Expected LongBreakInterval to be 4, got %d", cfg.LongBreakInterval)
	}

	if cfg.AutoStartNext != false {
		t.Errorf("Expected AutoStartNext to be false, got %v", cfg.AutoStartNext)
	}

	if cfg.TickInterval != time.Second {
		t.Errorf("Expected TickInterval to be 1s, got %v", cfg.TickInterval)
	}

	if cfg.SoundEnabled != false {
		t.Errorf("Expected SoundEnabled to be false, got %v", cfg.SoundEnabled)
	}
}

func TestLoadFromFile(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()

	configContent := `
focus_duration: 30m
short_break_duration: 10m
long_break_duration: 20m
long_break_interval: 3
auto_start_next: true
tick_interval: 500ms
sound_enabled: true
sound_file: /path/to/sound.wav
`

	// Temporarily set XDG_CONFIG_HOME to our temp directory
	oldXDG := os.Getenv("XDG_CONFIG_HOME")
	os.Setenv("XDG_CONFIG_HOME", tmpDir)
	defer os.Setenv("XDG_CONFIG_HOME", oldXDG)

	// Create the pomodoro subdirectory
	pomodoroDir := filepath.Join(tmpDir, "pomodoro")
	err := os.MkdirAll(pomodoroDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create pomodoro directory: %v", err)
	}

	configPath := filepath.Join(pomodoroDir, "config.yaml")
	err = os.WriteFile(configPath, []byte(configContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	// Test loading from file directly
	cfg := DefaultConfig()
	err = loadFromFile(&cfg)
	if err != nil {
		t.Errorf("loadFromFile() returned error: %v", err)
	}

	if cfg.FocusDuration != 30*time.Minute {
		t.Errorf("Expected FocusDuration to be 30m from file, got %v", cfg.FocusDuration)
	}

	if cfg.ShortBreakDuration != 10*time.Minute {
		t.Errorf("Expected ShortBreakDuration to be 10m from file, got %v", cfg.ShortBreakDuration)
	}

	if cfg.LongBreakDuration != 20*time.Minute {
		t.Errorf("Expected LongBreakDuration to be 20m from file, got %v", cfg.LongBreakDuration)
	}

	if cfg.LongBreakInterval != 3 {
		t.Errorf("Expected LongBreakInterval to be 3 from file, got %d", cfg.LongBreakInterval)
	}

	if cfg.AutoStartNext != true {
		t.Errorf("Expected AutoStartNext to be true from file, got %v", cfg.AutoStartNext)
	}

	if cfg.TickInterval != 500*time.Millisecond {
		t.Errorf("Expected TickInterval to be 500ms from file, got %v", cfg.TickInterval)
	}

	if cfg.SoundEnabled != true {
		t.Errorf("Expected SoundEnabled to be true from file, got %v", cfg.SoundEnabled)
	}

	if cfg.SoundFile != "/path/to/sound.wav" {
		t.Errorf("Expected SoundFile to be /path/to/sound.wav from file, got %v", cfg.SoundFile)
	}
}

func TestLoadFromFileNotExist(t *testing.T) {
	// Set XDG_CONFIG_HOME to a temp directory that doesn't have a config file
	tmpDir := t.TempDir()
	oldXDG := os.Getenv("XDG_CONFIG_HOME")
	os.Setenv("XDG_CONFIG_HOME", tmpDir)
	defer os.Setenv("XDG_CONFIG_HOME", oldXDG)

	cfg := DefaultConfig()
	err := loadFromFile(&cfg)

	// Should return an error (file not found), but cfg should remain unchanged
	if err == nil {
		t.Error("Expected error when config file doesn't exist")
	}

	// Should still have default values
	if cfg.FocusDuration != 25*time.Minute {
		t.Errorf("Expected default FocusDuration when no config file, got %v", cfg.FocusDuration)
	}
}

func TestGetConfigPath(t *testing.T) {
	// Test with XDG_CONFIG_HOME set
	tmpDir := t.TempDir()
	oldXDG := os.Getenv("XDG_CONFIG_HOME")
	os.Setenv("XDG_CONFIG_HOME", tmpDir)
	defer os.Setenv("XDG_CONFIG_HOME", oldXDG)

	path := getConfigPath()
	expected := filepath.Join(tmpDir, "pomodoro", "config.yaml")
	if path != expected {
		t.Errorf("Expected config path %s, got %s", expected, path)
	}

	// Test without XDG_CONFIG_HOME (should use home directory)
	os.Unsetenv("XDG_CONFIG_HOME")
	path = getConfigPath()
	home, _ := os.UserHomeDir()
	expected = filepath.Join(home, ".config", "pomodoro", "config.yaml")
	if path != expected {
		t.Errorf("Expected config path %s, got %s", expected, path)
	}
}
