package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_KeepsEliteCountOne(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "cfg.yaml")
	body := []byte("ga:\n  selection:\n    elite_count: 1\n")
	if err := os.WriteFile(p, body, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GA.Selection.EliteCount != 1 {
		t.Fatalf("EliteCount=%d, want 1", cfg.GA.Selection.EliteCount)
	}
}
