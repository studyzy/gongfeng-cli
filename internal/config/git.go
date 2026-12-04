package config

import (
	"net/url"
	"os/exec"
	"strings"
)

// RemoteHosts 返回当前工作目录所属 git 仓库所有 remote 的 host（去重、小写）。
// 不在 git 仓库中或 git 不可用时返回 nil。
func RemoteHosts() []string {
	out, err := exec.Command("git", "remote", "-v").Output()
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	var hosts []string
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		if h := hostOf(fields[1]); h != "" && !seen[h] {
			seen[h] = true
			hosts = append(hosts, h)
		}
	}
	return hosts
}

// hostOf 从 URL 中提取主机名，兼容 http(s)/ssh URL 与 scp 风格 git@host:path。
func hostOf(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return ""
		}
		return strings.ToLower(u.Hostname())
	}
	// scp 风格：[user@]host:path
	s := raw
	if i := strings.Index(s, "@"); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, ":"); i >= 0 {
		s = s[:i]
	}
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), "/"))
}
