package cmd

import (
	"path/filepath"
	"testing"

	"github.com/studyzy/gongfeng-cli/internal/config"
)

func readLoginConfig(t *testing.T, path string) *config.Config {
	t.Helper()
	cfg, err := config.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		t.Fatal("config file missing")
	}
	return cfg
}

func TestAuthLoginWritesSingleToken(t *testing.T) {
	setupTest(t)
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	flagLocal, flagBaseURL = false, ""
	t.Cleanup(func() { flagLocal, flagBaseURL = false, "" })

	if _, err := executeCommand("auth", "login", "--token", "tok-legacy"); err != nil {
		t.Fatalf("login: %v", err)
	}
	cfg := readLoginConfig(t, filepath.Join(dir, ".gongfeng.json"))
	if cfg.Token != "tok-legacy" || len(cfg.Sites) != 0 {
		t.Fatalf("legacy login changed shape: %+v", cfg)
	}
}

func TestAuthLoginBaseURLAddsSites(t *testing.T) {
	setupTest(t)
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	flagLocal, flagBaseURL = false, ""
	t.Cleanup(func() { flagLocal, flagBaseURL = false, "" })

	for _, args := range [][]string{
		{"auth", "login", "--token", "tok-a", "--base-url", "https://a.example.com/"},
		{"auth", "login", "--token", "tok-b", "--base-url", "https://b.example.com/"},
	} {
		if _, err := executeCommand(args...); err != nil {
			t.Fatalf("login %v: %v", args, err)
		}
	}

	cfg := readLoginConfig(t, filepath.Join(dir, ".gongfeng.json"))
	if len(cfg.Sites) != 2 {
		t.Fatalf("expected 2 sites, got %+v", cfg.Sites)
	}
	if cfg.Sites[0].Token != "tok-a" || cfg.Sites[1].Token != "tok-b" {
		t.Fatalf("unexpected sites: %+v", cfg.Sites)
	}
	if cfg.Token != "" || cfg.BaseURL != "" {
		t.Fatalf("top-level single-site fields should be empty: %+v", cfg)
	}
}
