package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// specCard 返回紧凑参考卡的全部命令行（含 Global/Syntax 由 printSpecOutput 单独处理）。
func specCard() string {
	var b strings.Builder
	for _, l := range buildSpecLines(rootCmd) {
		b.WriteString(l.text + "\n")
	}
	return b.String()
}

// cardLineFor 按命令前缀取参考卡中的一行。
func cardLineFor(prefix string) string {
	for _, l := range buildSpecLines(rootCmd) {
		if strings.HasPrefix(l.text, prefix) {
			return l.text
		}
	}
	return ""
}

// TestGlobalLineListsAllPersistentFlags 保证全局标志不会在参考卡里漏列。
func TestGlobalLineListsAllPersistentFlags(t *testing.T) {
	line := buildGlobalLine(rootCmd)
	for _, want := range []string{
		"--project-id=<int|namespace/project>",
		"--token=<string>",
		"--base-url=<string>",
		"--json",
		"--pretty",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("Global 行缺少 %q: %s", want, line)
		}
	}
}

// TestReferenceCardEnumValues 锁定官方 SDK 文档规定的全部枚举值。
// 新增 SDK 参数或改动枚举时必须同步这里的期望值。
func TestReferenceCardEnumValues(t *testing.T) {
	cases := []struct {
		cmd  string
		want []string
	}{
		{"gongfeng commit-status create", []string{"--state=<pending/success/error/failure>"}},
		{"gongfeng commit refs", []string{"--type=<branch/tag/all>"}},
		{"gongfeng commit create-comment", []string{"--line-type=<old/new>"}},
		{"gongfeng commit list", []string{"--since=<yyyy-MM-dd'T'HH:mm:ssZ>", "--until=<yyyy-MM-dd'T'HH:mm:ssZ>"}},
		{"gongfeng repo create-file", []string{"--encoding=<text/base64>"}},
		{"gongfeng repo update-file", []string{"--encoding=<text/base64>"}},
		{"gongfeng repo archive", []string{"--sha=<sha|branch|tag>"}},
		{"gongfeng project create", []string{"--visibility-level=<0/10/20>"}},
		{"gongfeng project update", []string{"--visibility-level=<0/10/20>", "--tag-create-push-level=<0/30/40>"}},
		{"gongfeng project list", []string{"--visibility-levels=<0,10,20>", "--order-by=<id/name/path/created_at/updated_at/last_activity_at>", "--sort=<asc/desc>"}},
		{"gongfeng project owned", []string{"--visibility-levels=<0,10,20>"}},
		{"gongfeng project search", []string{"--visibility-levels=<0,10,20>"}},
		{"gongfeng project share", []string{"--group-access=<10/15/20/30/40/50>"}},
		{"gongfeng project member-add", []string{"--access-level=<10/15/20/30/40/50>"}},
		{"gongfeng group member-add", []string{"--access-level=<10/15/20/30/40/50>"}},
		{"gongfeng issue create", []string{"--grade=<1-10>"}},
		{"gongfeng issue list", []string{"--grade=<1-10>", "--resolve-state=<resolved/accepted/denied>", "--order-by=<created_at/updated_at>", "--state=<opened/closed>", "--sort=<asc/desc>"}},
		{"gongfeng issue my-list", []string{"--resolve-state=<resolved/accepted/denied>"}},
		{"gongfeng issue update", []string{"--resolve-state=<resolved/accepted/denied>", "--grade=<1-10>", "--state-event=<close/reopen>"}},
		{"gongfeng label create", []string{"--color=<#RRGGBB>"}},
		{"gongfeng label update", []string{"--color=<#RRGGBB>"}},
		{"gongfeng label list", []string{"--order-by=<name/created_at>", "--sort=<asc/desc>"}},
		{"gongfeng milestone create", []string{"--due-date=<YYYY-MM-DD>"}},
		{"gongfeng milestone list", []string{"--order-by=<id/due_date/created_at/updated_at>", "--state=<active/closed>"}},
		{"gongfeng milestone update", []string{"--due-date=<YYYY-MM-DD>", "--state-event=<active/close>"}},
		{"gongfeng mr create", []string{"--approver-rule=<-1/1/2+>", "--necessary-approver-rule=<0/-1/1/2+>", "--labels=<a,b,c>"}},
		{"gongfeng mr list", []string{"--state=<opened/closed/merged>", "--order-by=<created_at/updated_at>", "--sort=<asc/desc>"}},
		{"gongfeng mr update", []string{"--state-event=<close/reopen>"}},
		{"gongfeng mr comments", []string{"--created-after=<yyyy-MM-dd'T'HH:mm:ssZ>"}},
		{"gongfeng review commit-create", []string{"--approver-rule=<-1/1/2+>", "--necessary-approver-rule=<0/-1/1/2+>", "--reviewer-ids=<id1,id2>"}},
		{"gongfeng review commit-list", []string{"--state=<approving/change_required/closed>", "--order-by=<created_at/updated_at>"}},
		{"gongfeng review submit", []string{"--reviewer-event=<comment/approve/require_change/deny>"}},
		{"gongfeng review commit-submit", []string{"--reviewer-event=<comment/approve/require_change/deny>"}},
		{"gongfeng note mr-create", []string{"--reviewer-state=<approved/change_required/change_denied>", "--line-type=<old/new>"}},
		{"gongfeng note mr-update", []string{"--reviewer-state=<approved/change_required/change_denied>"}},
		{"gongfeng note review-create", []string{"--reviewer-state=<approved/change_required/change_denied>"}},
		{"gongfeng note review-update", []string{"--reviewer-state=<approved/change_required/change_denied>"}},
		{"gongfeng webhook create", []string{"--secret-token=<string>"}},
		{"gongfeng webhook update", []string{"--secret-token=<string>"}},
	}
	for _, tc := range cases {
		line := cardLineFor(tc.cmd)
		if line == "" {
			t.Errorf("参考卡中找不到命令 %q", tc.cmd)
			continue
		}
		for _, want := range tc.want {
			if !strings.Contains(line, want) {
				t.Errorf("%q 缺少 %q\n实际: %s", tc.cmd, want, line)
			}
		}
	}
}

// TestReferenceCardNoMisleadingPlaceholders 保证"必需"、中文说明、布尔 flag
// 都不会被渲染成值占位符，且取值型 flag 都带类型/枚举提示。
func TestReferenceCardNoMisleadingPlaceholders(t *testing.T) {
	card := specCard()
	for _, bad := range []string{
		"<必需>", "必需：", "<包括重试>", "<不接收通知>", "<如 base64>",
		"[--all=<", "[--mute=<", "--token=", "--project-id=",
	} {
		if strings.Contains(card, bad) {
			t.Errorf("参考卡仍含误导性片段 %q", bad)
		}
	}
	// 布尔 flag 不带值；取值型 flag 至少带 <...>
	for _, want := range []string{"[--all]", "[--mute]", "[--push-events]", "[--straight]"} {
		if !strings.Contains(card, want) {
			t.Errorf("布尔 flag 渲染不正确，缺少 %q", want)
		}
	}
	for _, want := range []string{"[--page=<int>]", "[--per-page=<int>]", "--body=<string>", "--name=<string>"} {
		if !strings.Contains(card, want) {
			t.Errorf("取值型 flag 缺少类型占位，缺少 %q", want)
		}
	}
}

// TestReferenceCardKeepsAllPositionalArgs 保证多个位置参数不会被截断。
func TestReferenceCardKeepsAllPositionalArgs(t *testing.T) {
	cases := []struct{ cmd, want string }{
		{"gongfeng note issue-show", "<issue_id> <note_id>"},
		{"gongfeng note issue-update", "<issue_id> <note_id>"},
		{"gongfeng note mr-show", "<mr_id> <note_id>"},
		{"gongfeng note mr-update", "<mr_id> <note_id>"},
		{"gongfeng note review-show", "<review_id> <note_id>"},
		{"gongfeng note review-update", "<review_id> <note_id>"},
		{"gongfeng group member-delete", "<group_id> <user_id>"},
		{"gongfeng group member-update", "<group_id> <user_id>"},
	}
	for _, tc := range cases {
		if line := cardLineFor(tc.cmd); !strings.Contains(line, tc.want) {
			t.Errorf("%q 丢失位置参数 %q\n实际: %s", tc.cmd, tc.want, line)
		}
	}
}

// TestCompactSubcommandHelp 保证子命令帮助不再重复全局标志块，
// 但保留 Available Commands 列表（命令排序测试依赖它）。
func TestCompactSubcommandHelp(t *testing.T) {
	resetCommandFlags()
	leaf, err := executeCommand("mr", "list", "--help")
	if err != nil {
		t.Fatalf("mr list --help: %v", err)
	}
	if strings.Contains(leaf, "Global Flags:") {
		t.Errorf("leaf 帮助仍含重复的 Global Flags 块:\n%s", leaf)
	}
	if !strings.Contains(leaf, "Usage:") || !strings.Contains(leaf, "--state string") {
		t.Errorf("leaf 帮助缺少 Usage 或 flag 说明:\n%s", leaf)
	}

	group, err := executeCommand("group", "--help")
	if err != nil {
		t.Fatalf("group --help: %v", err)
	}
	if !strings.Contains(group, "Available Commands:") {
		t.Errorf("group 帮助缺少 Available Commands:\n%s", group)
	}
	if strings.Contains(group, "Global Flags:") || strings.Contains(group, "for more information") {
		t.Errorf("group 帮助仍含重复样板:\n%s", group)
	}
}

// TestSkillReferenceIncludesGlobalFlags 保证 SKILL.md 带上全局标志与语法说明，
// 且不再为每个分组套 Markdown 围栏（省 token）。
func TestSkillReferenceIncludesGlobalFlags(t *testing.T) {
	ref := buildCommandReferenceMarkdown(rootCmd)
	for _, want := range []string{
		"Global:", "Global notes:", "Syntax:", "--token=<string>", "--base-url=<string>",
		"--state=<pending/success/error/failure>", "--secret-token=<string>",
	} {
		if !strings.Contains(ref, want) {
			t.Errorf("SKILL.md 命令参考缺少 %q", want)
		}
	}
	for _, bad := range []string{"```bash", "### "} {
		if strings.Contains(ref, bad) {
			t.Errorf("SKILL.md 命令参考仍含 Markdown 样板 %q", bad)
		}
	}
}

// TestReviewInviteAcceptsEitherReviewerID 验证 help 里声明的"二选一"约束与实现一致。
func TestReviewInviteAcceptsEitherReviewerID(t *testing.T) {
	resetCommandFlags()
	mux := setupTest(t)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if _, ok := body["reviewer_id"]; ok {
			t.Errorf("仅给 necessary-reviewer-id 时不应发送 reviewer_id: %v", body)
		}
		if body["necessary_reviewer_id"] != float64(4) {
			t.Errorf("body necessary_reviewer_id = %v, want 4: %v", body["necessary_reviewer_id"], body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	})
	if _, err := executeCommand("review", "invite", "1", "--necessary-reviewer-id", "4"); err != nil {
		t.Fatalf("review invite: %v", err)
	}
}
