package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigOptionalDefaultsNonStreamKeepAliveInterval(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("api-keys: []\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfigOptional(configPath, false)
	if err != nil {
		t.Fatalf("LoadConfigOptional() error = %v", err)
	}
	if cfg.NonStreamKeepAliveInterval != DefaultNonStreamKeepAliveIntervalSeconds {
		t.Fatalf("NonStreamKeepAliveInterval = %d, want %d", cfg.NonStreamKeepAliveInterval, DefaultNonStreamKeepAliveIntervalSeconds)
	}
}

func TestLoadConfigOptionalExplicitZeroDisablesNonStreamKeepAlive(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("nonstream-keepalive-interval: 0\n"), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadConfigOptional(configPath, false)
	if err != nil {
		t.Fatalf("LoadConfigOptional() error = %v", err)
	}
	if cfg.NonStreamKeepAliveInterval != 0 {
		t.Fatalf("NonStreamKeepAliveInterval = %d, want 0", cfg.NonStreamKeepAliveInterval)
	}
}

func TestParseConfigBytesDefaultsNonStreamKeepAliveInterval(t *testing.T) {
	cfg, err := ParseConfigBytes([]byte("api-keys: []\n"))
	if err != nil {
		t.Fatalf("ParseConfigBytes() error = %v", err)
	}
	if cfg.NonStreamKeepAliveInterval != DefaultNonStreamKeepAliveIntervalSeconds {
		t.Fatalf("NonStreamKeepAliveInterval = %d, want %d", cfg.NonStreamKeepAliveInterval, DefaultNonStreamKeepAliveIntervalSeconds)
	}
}
