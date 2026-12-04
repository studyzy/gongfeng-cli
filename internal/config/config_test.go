package config

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// setupEnv 把 HOME 与当前工作目录隔离到临时目录，避免读到真实用户配置。
func setupEnv(t *testing.T) (home, work string) {
	t.Helper()
	home = t.TempDir()
	work = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GONGFENG_TOKEN", "")
	t.Setenv("GONGFENG_BASE_URL", "")
	t.Setenv("GONGFENG_PROJECT_ID", "")

	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	return home, work
}

func writeConfig(t *testing.T, path string, v interface{}) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func initGitRepo(t *testing.T, dir, remoteURL string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "origin", remoteURL},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func TestResolveLegacySingle(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]string{
		"token":      "tok",
		"base_url":   "https://a.example.com/",
		"project_id": "ns/p",
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok" || cfg.BaseURL != "https://a.example.com/" || cfg.ProjectID != "ns/p" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestResolveLocalOverridesHome(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]string{
		"token": "home-tok", "base_url": "https://a.example.com/", "project_id": "ns/home",
	})
	writeConfig(t, filepath.Join(work, ".gongfeng.json"), map[string]string{
		"token": "local-tok", "project_id": "ns/local",
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "local-tok" || cfg.BaseURL != "https://a.example.com/" || cfg.ProjectID != "ns/local" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestResolveFlagOverride(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	cfg, err := Resolve(Overrides{Token: "flag-tok", BaseURL: "https://a.example.com/"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "flag-tok" || cfg.BaseURL != "https://a.example.com/" {
		t.Fatalf("flag override ignored: %+v", cfg)
	}
}

func TestResolveEnvOverride(t *testing.T) {
	home, _ := setupEnv(t)
	t.Setenv("GONGFENG_TOKEN", "env-tok")
	t.Setenv("GONGFENG_BASE_URL", "https://env.example.com/")
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "env-tok" || cfg.BaseURL != "https://env.example.com/" {
		t.Fatalf("env override ignored: %+v", cfg)
	}
}

func TestResolveSingleSite(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{{Token: "tok-b", BaseURL: "https://b.example.com/"}},
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok-b" || cfg.BaseURL != "https://b.example.com/" {
		t.Fatalf("single site not selected: %+v", cfg)
	}
}

func TestResolveBaseURLSelectsSite(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	cfg, err := Resolve(Overrides{BaseURL: "https://b.example.com/"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok-b" {
		t.Fatalf("base_url did not select site b: %+v", cfg)
	}
}

func TestResolveBaseURLNoMatch(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	_, err := Resolve(Overrides{BaseURL: "https://unknown.example.com/"})
	if err == nil || !strings.Contains(err.Error(), "does not match any configured") {
		t.Fatalf("expected no-match error, got %v", err)
	}
}

func TestResolveMultipleSitesByRemote(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	initGitRepo(t, work, "git@b.example.com:team/proj.git")

	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok-b" || cfg.BaseURL != "https://b.example.com/" {
		t.Fatalf("wrong site selected: %+v", cfg)
	}
}

func TestResolveMultipleSitesHTTPSRemote(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/api/v3"},
		},
	})
	initGitRepo(t, work, "https://b.example.com/team/proj.git")

	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok-b" {
		t.Fatalf("wrong site selected: %+v", cfg)
	}
}

func TestResolveNoMatchingSite(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	initGitRepo(t, work, "git@unknown.example.com:team/proj.git")

	_, err := Resolve(Overrides{})
	if err == nil || !strings.Contains(err.Error(), "no configured gongfeng site matches") {
		t.Fatalf("expected no-match error, got %v", err)
	}
}

func TestResolveNotInGitRepo(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{
			{Token: "tok-a", BaseURL: "https://a.example.com/"},
			{Token: "tok-b", BaseURL: "https://b.example.com/"},
		},
	})
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	_, err := Resolve(Overrides{})
	if err == nil || !strings.Contains(err.Error(), "no git remote found") {
		t.Fatalf("expected missing-remote error, got %v", err)
	}
}

func TestLocalSiteOverridesGlobal(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{{Token: "global-tok", BaseURL: "https://a.example.com/"}},
	})
	writeConfig(t, filepath.Join(work, ".gongfeng.json"), map[string]interface{}{
		"sites": []Site{{Token: "local-tok", BaseURL: "https://a.example.com/"}},
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "local-tok" {
		t.Fatalf("local site should win: %+v", cfg)
	}
}

func TestHostOf(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://gongfeng.example.com/", "gongfeng.example.com"},
		{"https://gongfeng.example.com/api/v3", "gongfeng.example.com"},
		{"https://gongfeng.example.com:8443/", "gongfeng.example.com"},
		{"http://GONGFENG.Example.COM/", "gongfeng.example.com"},
		{"git@gongfeng.example.com:team/proj.git", "gongfeng.example.com"},
		{"ssh://git@gongfeng.example.com:2222/team/proj.git", "gongfeng.example.com"},
		{"gongfeng.example.com:team/proj.git", "gongfeng.example.com"},
		{"", ""},
	}
	for _, c := range cases {
		if got := hostOf(c.in); got != c.want {
			t.Errorf("hostOf(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSaveLoginUpsertAndMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gongfeng.json")
	writeConfig(t, path, map[string]string{
		"token": "old", "base_url": "https://a.example.com/", "project_id": "ns/p",
	})

	if err := SaveLogin(path, "tok-b", "https://b.example.com/"); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Sites) != 2 {
		t.Fatalf("expected 2 sites, got %+v", cfg.Sites)
	}
	if cfg.Token != "" || cfg.BaseURL != "" {
		t.Fatalf("legacy top-level fields should be migrated away: %+v", cfg)
	}
	if cfg.ProjectID != "ns/p" {
		t.Fatalf("project_id lost: %+v", cfg)
	}
	if cfg.Sites[0].Token != "old" || cfg.Sites[1].Token != "tok-b" {
		t.Fatalf("unexpected sites: %+v", cfg.Sites)
	}

	// 同 host 再登录应更新而非追加
	if err := SaveLogin(path, "tok-b2", "https://b.example.com/other"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = LoadFile(path)
	if len(cfg.Sites) != 2 || cfg.Sites[1].Token != "tok-b2" {
		t.Fatalf("site not updated in place: %+v", cfg.Sites)
	}

	// 已有多站点时不带 --base-url 应报错，避免破坏配置
	if err := SaveLogin(path, "x", ""); err == nil {
		t.Fatal("expected error when saving single token over multi-site config")
	}
}

func TestSaveProjectIDPreservesSites(t *testing.T) {
	_, work := setupEnv(t)
	path := filepath.Join(work, ".gongfeng.json")
	writeConfig(t, path, map[string]interface{}{
		"sites": []Site{{Token: "tok", BaseURL: "https://a.example.com/"}},
	})
	if err := SaveProjectID("ns/p"); err != nil {
		t.Fatal(err)
	}
	cfg, _ := LoadFile(path)
	if cfg.ProjectID != "ns/p" || len(cfg.Sites) != 1 {
		t.Fatalf("sites lost on SaveProjectID: %+v", cfg)
	}
}

func TestResolveBareArraySingleSite(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), []Site{
		{Token: "tok-b", BaseURL: "https://b.example.com/"},
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok-b" || cfg.BaseURL != "https://b.example.com/" {
		t.Fatalf("bare array single site not selected: %+v", cfg)
	}
}

func TestResolveBareArrayByRemote(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), []Site{
		{Token: "tok-a", BaseURL: "https://a.example.com/"},
		{Token: "tok-b", BaseURL: "https://b.example.com/"},
	})
	initGitRepo(t, work, "git@b.example.com:team/proj.git")

	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "tok-b" || cfg.BaseURL != "https://b.example.com/" {
		t.Fatalf("wrong site selected from bare array: %+v", cfg)
	}
}

// TestResolveUserExampleBareArray 使用用户给出的最简数组验证两个站点的自动选择。
func TestResolveUserExampleBareArray(t *testing.T) {
	home, _ := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), []Site{
		{Token: "AAAA", BaseURL: "http://git.code.tencent.com/"},
		{Token: "BBBBB", BaseURL: "https://git.woa.com/"},
	})
	repoA, repoB := t.TempDir(), t.TempDir()
	initGitRepo(t, repoA, "git@git.code.tencent.com:team/proj.git")
	initGitRepo(t, repoB, "https://git.woa.com/team/proj.git")

	for _, c := range []struct{ dir, want string }{
		{repoA, "AAAA"},
		{repoB, "BBBBB"},
	} {
		if err := os.Chdir(c.dir); err != nil {
			t.Fatal(err)
		}
		cfg, err := Resolve(Overrides{})
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Token != c.want {
			t.Fatalf("in %s: got token %q, want %q", c.dir, cfg.Token, c.want)
		}
	}
}

func TestResolveBareArrayLocalOverridesHome(t *testing.T) {
	home, work := setupEnv(t)
	writeConfig(t, filepath.Join(home, ".gongfeng.json"), []Site{
		{Token: "global-tok", BaseURL: "https://a.example.com/"},
	})
	writeConfig(t, filepath.Join(work, ".gongfeng.json"), []Site{
		{Token: "local-tok", BaseURL: "https://a.example.com/"},
	})
	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "local-tok" {
		t.Fatalf("local bare array should win: %+v", cfg)
	}
}

func TestSaveLoginWritesBareArray(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".gongfeng.json")
	if err := SaveLogin(path, "tok-a", "https://a.example.com/"); err != nil {
		t.Fatal(err)
	}
	assertBareArray(t, path, 1)

	if err := SaveLogin(path, "tok-b", "https://b.example.com/"); err != nil {
		t.Fatal(err)
	}
	assertBareArray(t, path, 2)

	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Sites[0].Token != "tok-a" || cfg.Sites[1].Token != "tok-b" {
		t.Fatalf("unexpected sites: %+v", cfg.Sites)
	}
}

func assertBareArray(t *testing.T, path string, want int) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if trimmed := bytes.TrimSpace(data); len(trimmed) == 0 || trimmed[0] != '[' {
		t.Fatalf("expected top-level JSON array, got: %s", data)
	}
	var sites []Site
	if err := json.Unmarshal(data, &sites); err != nil {
		t.Fatal(err)
	}
	if len(sites) != want {
		t.Fatalf("expected %d sites, got %d", want, len(sites))
	}
}
