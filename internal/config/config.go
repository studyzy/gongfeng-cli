// Package config 管理 gongfeng-cli 的凭据加载与持久化，支持四级优先链：
// CLI flags > 环境变量 > 当前目录 .gongfeng.json > 用户主目录 ~/.gongfeng.json
//
// 配置文件既支持旧的单站点写法 {token, base_url, project_id}，也支持
// 多站点写法 {"sites":[{token, base_url}, ...], "project_id": ...}。
// 配置多个站点时，按当前工作目录 git remote 的 host 与各站点 base_url 的
// host 自动匹配，选用对应站点的 token 与 URL。
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Site 表示一个工蜂站点的连接凭据。base_url 的 host 用于与 git remote 匹配。
type Site struct {
	Token   string `json:"token,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
}

// Config 表示 .gongfeng.json 的内容。
// Token/BaseURL/ProjectID 为旧格式单站点字段，Sites 为新格式站点数组。
type Config struct {
	Token     string `json:"token,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	BaseURL   string `json:"base_url,omitempty"`
	Sites     []Site `json:"sites,omitempty"`
}

// Overrides 是优先级最高的显式覆盖（CLI flags）。
type Overrides struct {
	Token     string
	BaseURL   string
	ProjectID string
}

// Resolve 加载配置并解析出最终生效的单站点配置。
//
// 优先级：Overrides > 环境变量 > ./.gongfeng.json > ~/.gongfeng.json。
// 解析规则：
//   - 显式 token（flag/env/旧顶层字段）优先，直接采用，不做自动选站；
//   - 仅显式指定 base_url 时，按 host 在站点数组中选一个并采用其 token；
//   - 否则 0 个站点沿用旧行为、1 个站点直接采用，多个站点按 git remote host 匹配；
//   - 多站点且无法匹配时返回错误，不静默回退到错误站点。
func Resolve(ov Overrides) (*Config, error) {
	home, err := loadConfigFile(false)
	if err != nil {
		return nil, err
	}
	local, err := loadConfigFile(true)
	if err != nil {
		return nil, err
	}

	// 合并扁平字段（旧格式 / 项目级覆盖）
	cfg := &Config{}
	mergeFlat(cfg, home)
	mergeFlat(cfg, local)
	if v := os.Getenv("GONGFENG_TOKEN"); v != "" {
		cfg.Token = v
	}
	if v := os.Getenv("GONGFENG_BASE_URL"); v != "" {
		cfg.BaseURL = v
	}
	if v := os.Getenv("GONGFENG_PROJECT_ID"); v != "" {
		cfg.ProjectID = v
	}
	if ov.Token != "" {
		cfg.Token = ov.Token
	}
	if ov.BaseURL != "" {
		cfg.BaseURL = ov.BaseURL
	}
	if ov.ProjectID != "" {
		cfg.ProjectID = ov.ProjectID
	}

	// 本地站点排在全局站点之前，同名 host 时项目级覆盖优先
	sites := collectSites(local, home)

	// 显式 token（flag/env/旧顶层字段）：直接采用，跳过自动选站
	if cfg.Token != "" {
		return cfg, nil
	}

	// 仅显式 base_url：作为站点选择器，采用匹配站点的 token
	if cfg.BaseURL != "" {
		if s := siteByHost(sites, cfg.BaseURL); s != nil {
			cfg.Token = s.Token
			return cfg, nil
		}
		return nil, fmt.Errorf("base_url %q does not match any configured gongfeng site; pass --token as well, or add the site via 'auth login --base-url <url>'", cfg.BaseURL)
	}

	switch len(sites) {
	case 0:
		// 无站点、无覆盖：返回空凭据，由调用方按旧逻辑报认证错误
		return cfg, nil
	case 1:
		cfg.Token = sites[0].Token
		cfg.BaseURL = sites[0].BaseURL
		return cfg, nil
	}

	hosts := RemoteHosts()
	if len(hosts) == 0 {
		return nil, fmt.Errorf("no git remote found in the current directory; cannot choose among %d configured gongfeng sites; pass --token/--base-url or run 'auth login --base-url <url>'", len(sites))
	}
	for _, s := range sites {
		if h := hostOf(s.BaseURL); h != "" && contains(hosts, h) {
			cfg.Token = s.Token
			cfg.BaseURL = s.BaseURL
			return cfg, nil
		}
	}
	return nil, fmt.Errorf("no configured gongfeng site matches the git remote of the current directory (remote hosts: %v); add a matching site via 'auth login --token <t> --base-url <url>' or pass --token/--base-url", hosts)
}

// SaveConfig 将配置写入指定路径的 JSON 文件，自动创建父目录，文件权限 0600。
// 仅含站点列表时写成顶层数组（最简形式）；含 project_id 等字段时写成对象。
func SaveConfig(cfg *Config, filePath string) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	var v interface{} = cfg
	if cfg.Token == "" && cfg.BaseURL == "" && cfg.ProjectID == "" && len(cfg.Sites) > 0 {
		v = cfg.Sites
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0600)
}

// GetConfigPath 返回配置文件路径：local=true 返回 ./.gongfeng.json，否则返回 ~/.gongfeng.json
func GetConfigPath(local bool) (string, error) {
	if local {
		return ".gongfeng.json", nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gongfeng.json"), nil
}

// SaveProjectID 将 project_id 保存到当前目录的 .gongfeng.json，保留已有的其他字段
func SaveProjectID(projectID string) error {
	path, _ := GetConfigPath(true)
	cfg := &Config{}
	if existing, err := LoadFile(path); err != nil {
		return err
	} else if existing != nil {
		cfg = existing
	}
	cfg.ProjectID = projectID
	return SaveConfig(cfg, path)
}

// SaveLogin 把一次 auth login 的结果写入 path。
// baseURL 非空时把该站点按 host 追加/更新进 sites，并把旧顶层 token/base_url
// 迁移为站点条目（否则顶层 token 会作为显式覆盖绕过自动选站）。
// baseURL 为空时按旧格式写单 token；若已有多站点则报错，避免破坏配置。
func SaveLogin(path, token, baseURL string) error {
	cfg := &Config{}
	if existing, err := LoadFile(path); err != nil {
		return err
	} else if existing != nil {
		cfg = existing
	}

	if baseURL == "" {
		if len(cfg.Sites) > 0 {
			return fmt.Errorf("config already contains multiple sites; pass --base-url to add or update one")
		}
		cfg.Token = token
		return SaveConfig(cfg, path)
	}

	if hostOf(baseURL) == "" {
		return fmt.Errorf("invalid base_url %q: cannot determine host", baseURL)
	}

	// 迁移旧单站点顶层字段：否则它会作为显式 token 覆盖绕过自动选站
	oldToken, oldURL := cfg.Token, cfg.BaseURL
	if oldToken != "" {
		cfg.Token, cfg.BaseURL = "", ""
		if oldURL != "" && siteByHost(cfg.Sites, oldURL) == nil {
			cfg.Sites = append([]Site{{Token: oldToken, BaseURL: oldURL}}, cfg.Sites...)
		}
	}

	newSite := Site{Token: token, BaseURL: baseURL}
	for i := range cfg.Sites {
		if hostOf(cfg.Sites[i].BaseURL) == hostOf(baseURL) {
			cfg.Sites[i] = newSite
			return SaveConfig(cfg, path)
		}
	}
	cfg.Sites = append(cfg.Sites, newSite)
	return SaveConfig(cfg, path)
}

// LoadFile 读取并解析指定路径的配置文件；文件不存在时返回 (nil, nil)。
// 支持三种写法：顶层站点数组、{"sites":[...], ...} 对象、旧单站点对象。
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var sites []Site
		if err := json.Unmarshal(trimmed, &sites); err != nil {
			return nil, err
		}
		return &Config{Sites: sites}, nil
	}
	cfg := &Config{}
	if err := json.Unmarshal(trimmed, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func loadConfigFile(local bool) (*Config, error) {
	path, err := GetConfigPath(local)
	if err != nil {
		// 无法确定主目录时不阻断（沿用旧行为）
		return nil, nil
	}
	return LoadFile(path)
}

func mergeFlat(dst, src *Config) {
	if src == nil {
		return
	}
	if src.Token != "" {
		dst.Token = src.Token
	}
	if src.ProjectID != "" {
		dst.ProjectID = src.ProjectID
	}
	if src.BaseURL != "" {
		dst.BaseURL = src.BaseURL
	}
}

// collectSites 按传入顺序汇总站点并按 host 去重（先出现者优先），
// 使项目级配置能覆盖全局同名 host 的站点，且同 host 的重复条目不会被误判为多站点。
func collectSites(cfgs ...*Config) []Site {
	var out []Site
	seen := make(map[string]bool)
	for _, c := range cfgs {
		if c == nil {
			continue
		}
		for _, s := range c.Sites {
			if s.Token == "" || s.BaseURL == "" {
				continue
			}
			h := hostOf(s.BaseURL)
			if h == "" || seen[h] {
				continue
			}
			seen[h] = true
			out = append(out, s)
		}
	}
	return out
}

func siteByHost(sites []Site, rawURL string) *Site {
	h := hostOf(rawURL)
	if h == "" {
		return nil
	}
	for i := range sites {
		if hostOf(sites[i].BaseURL) == h {
			return &sites[i]
		}
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
