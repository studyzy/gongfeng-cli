package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	gongfeng "github.com/studyzy/gongfeng-sdk-go"
)

// sdkOptionTypes 列出 SDK 中所有作为请求参数的 Options 结构体。
// 新增 SDK 版本若引入新的参数字段，下面的覆盖测试会直接失败，提醒补 CLI flag。
var sdkOptionTypes = []interface{}{
	gongfeng.CreateBranchOptions{}, gongfeng.ListBranchesOptions{}, gongfeng.CreateCommitStatusOptions{}, gongfeng.ListCommitStatusesOptions{},
	gongfeng.CreateCommitCommentOptions{}, gongfeng.GetCommitDiffOptions{}, gongfeng.ListCommitCommentsOptions{}, gongfeng.ListCommitsOptions{},
	gongfeng.ListCommitRefsOptions{}, gongfeng.CreateGroupOptions{}, gongfeng.EditGroupOptions{}, gongfeng.ListGroupsOptions{},
	gongfeng.ListGroupMembersOptions{}, gongfeng.AddGroupMemberOptions{}, gongfeng.EditGroupMemberOptions{}, gongfeng.CreateIssueOptions{},
	gongfeng.UpdateIssueOptions{}, gongfeng.ListIssuesOptions{}, gongfeng.CreateLabelOptions{}, gongfeng.UpdateLabelOptions{},
	gongfeng.DeleteLabelOptions{}, gongfeng.ListLabelsOptions{}, gongfeng.CreateMergeRequestOptions{}, gongfeng.AcceptMergeRequestOptions{},
	gongfeng.ListMergeRequestCommitsOptions{}, gongfeng.CreateMRCommentOptions{}, gongfeng.ListMRCommentsOptions{}, gongfeng.UpdateMergeRequestOptions{},
	gongfeng.ListMergeRequestsOptions{}, gongfeng.CreateMilestoneOptions{}, gongfeng.EditMilestoneOptions{}, gongfeng.ListMilestonesOptions{},
	gongfeng.ListMilestoneIssuesOptions{}, gongfeng.ListNamespacesOptions{}, gongfeng.CreateMergeRequestNoteOptions{}, gongfeng.ListMergeRequestNotesOptions{},
	gongfeng.UpdateMergeRequestNoteOptions{}, gongfeng.CreateIssueNoteOptions{}, gongfeng.ListIssueNotesOptions{}, gongfeng.UpdateIssueNoteOptions{},
	gongfeng.CreateReviewNoteOptions{}, gongfeng.ListReviewNotesOptions{}, gongfeng.UpdateReviewNoteOptions{}, gongfeng.ListProjectsOptions{},
	gongfeng.CreateProjectOptions{}, gongfeng.ListProjectMembersOptions{}, gongfeng.AddProjectMemberOptions{}, gongfeng.EditProjectMemberOptions{},
	gongfeng.UpdateProjectOptions{}, gongfeng.ShareProjectOptions{}, gongfeng.ListProjectEventsOptions{}, gongfeng.ListProjectStarsOptions{},
	gongfeng.ListReleasesOptions{}, gongfeng.CreateReleaseOptions{}, gongfeng.UpdateReleaseOptions{}, gongfeng.ArchiveOptions{},
	gongfeng.ListTreeOptions{}, gongfeng.GetFileOptions{}, gongfeng.GetRawFileOptions{}, gongfeng.CreateFileOptions{},
	gongfeng.UpdateFileOptions{}, gongfeng.DeleteFileOptions{}, gongfeng.CompareOptions{}, gongfeng.InviteMRReviewerOptions{},
	gongfeng.RemoveMRReviewerOptions{}, gongfeng.SubmitMRReviewSummaryOptions{}, gongfeng.CreateCommitReviewOptions{}, gongfeng.ListCommitReviewsOptions{},
	gongfeng.InviteCommitReviewerOptions{}, gongfeng.RemoveCommitReviewerOptions{}, gongfeng.SubmitCommitReviewSummaryOptions{}, gongfeng.UpdateCommitReviewOptions{},
	gongfeng.GetSessionOptions{}, gongfeng.ListTagsOptions{}, gongfeng.CreateTagOptions{}, gongfeng.ListUsersOptions{},
	gongfeng.ListWatchedProjectsOptions{}, gongfeng.CreateSSHKeyOptions{}, gongfeng.CreateEmailOptions{}, gongfeng.GetUserByEmailOptions{},
	gongfeng.ListWatchersOptions{}, gongfeng.WatchProjectOptions{}, gongfeng.AddWebhookOptions{}, gongfeng.ListWebhooksOptions{},
	gongfeng.EditWebhookOptions{},
}

// 少数字段来自位置参数或历史命名，与 tag 推导出的 flag 名不同。
// 值为 "" 表示该字段由位置参数提供，不需要 flag。
var sdkFieldFlagAliases = map[string]string{
	"assignee_ids": "assignee-id",
	"summary":      "message",
}
var sdkFieldSkip = map[string]bool{
	"EditGroupOptions.ID": true, // 由 <group_id> 位置参数提供
}

// TestSDKOptionFieldsHaveCLIFlags 保证 SDK 的每个请求参数都能在命令行找到设置入口。
func TestSDKOptionFieldsHaveCLIFlags(t *testing.T) {
	flags := collectCLIFlags(rootCmd)
	seen := map[string]bool{}
	for _, v := range sdkOptionTypes {
		typ := reflect.TypeOf(v)
		collectExpectedFlags(typ, typ.Name(), seen, func(name string) {
			if !flags[name] {
				t.Errorf("SDK 参数 %s.%s 对应的 CLI flag --%s 不存在", typ.Name(), name, name)
			}
		})
	}
}

func collectCLIFlags(root *cobra.Command) map[string]bool {
	out := map[string]bool{}
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
			fs.VisitAll(func(f *pflag.Flag) { out[f.Name] = true })
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(root)
	return out
}

func collectExpectedFlags(typ reflect.Type, owner string, seen map[string]bool, emit func(string)) {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Anonymous {
			collectExpectedFlags(f.Type, owner, seen, emit)
			continue
		}
		key := owner + "." + f.Name
		if sdkFieldSkip[key] {
			continue
		}
		name := ""
		for _, tag := range []string{"url", "json"} {
			if v := f.Tag.Get(tag); v != "" {
				name = strings.Split(v, ",")[0]
				break
			}
		}
		// ListProjectEventsOptions.UserIDOrName 无 tag，CLI 用 --user
		if key == "ListProjectEventsOptions.UserIDOrName" {
			name = "user"
		}
		if name == "" {
			name = kebabCase(f.Name)
		}
		if alias, ok := sdkFieldFlagAliases[name]; ok {
			name = alias
		}
		name = strings.ReplaceAll(name, "_", "-")
		if !seen[name] {
			seen[name] = true
			emit(name)
		}
	}
}

func kebabCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r - 'A' + 'a')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// resetCommandFlags 把所有 flag 恢复到默认值，避免共享的 flag 变量在测试间串值。
func resetCommandFlags() {
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
			fs.VisitAll(func(f *pflag.Flag) {
				_ = f.Value.Set(f.DefValue)
				f.Changed = false
			})
		}
		for _, child := range c.Commands() {
			walk(child)
		}
	}
	walk(rootCmd)
}

// TestNewParamsReachSDK 验证补上的参数确实写进了 SDK 请求（query 或 JSON body）。
func TestNewParamsReachSDK(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		resp      string
		wantQuery map[string]string
		wantBody  map[string]interface{}
	}{
		{
			name:     "commit-status create --block",
			args:     []string{"commit-status", "create", "abc123", "--state", "success", "--block"},
			resp:     "{}",
			wantBody: map[string]interface{}{"block": true, "state": "success"},
		},
		{
			name: "issue my-list filters",
			args: []string{"issue", "my-list", "--iid", "7", "--resolve-state", "resolved",
				"--grade", "3", "--labels", "bug", "--milestone", "m1", "--created-after", "A", "--created-before", "B"},
			resp: "[]",
			wantQuery: map[string]string{
				"iid": "7", "resolve_state": "resolved", "grade": "3", "labels": "bug",
				"milestone": "m1", "created_after": "A", "created_before": "B",
			},
		},
		{
			name:      "label list --order-by --sort",
			args:      []string{"label", "list", "--order-by", "name", "--sort", "desc"},
			resp:      "[]",
			wantQuery: map[string]string{"order_by": "name", "sort": "desc"},
		},
		{
			name:      "milestone list filters",
			args:      []string{"milestone", "list", "--iid", "5", "--state", "active", "--order-by", "due_date", "--sort", "asc"},
			resp:      "[]",
			wantQuery: map[string]string{"iid": "5", "state": "active", "order_by": "due_date", "sort": "asc"},
		},
		{
			name:      "mr list --iid",
			args:      []string{"mr", "list", "--iid", "9"},
			resp:      "[]",
			wantQuery: map[string]string{"iid": "9"},
		},
		{
			name: "mr create new params",
			args: []string{"mr", "create", "--source-branch", "a", "--target-branch", "b", "--title", "t",
				"--labels", "l1,l2", "--necessary-reviewers", "3,4", "--necessary-approver-rule", "2"},
			resp: "{}",
			wantBody: map[string]interface{}{
				"labels": "l1,l2", "necessary_reviewers": "3,4", "necessary_approver_rule": float64(2),
			},
		},
		{
			name:     "mr update --labels",
			args:     []string{"mr", "update", "1", "--labels", "x,y"},
			resp:     "{}",
			wantBody: map[string]interface{}{"labels": "x,y"},
		},
		{
			name:      "mr comments time filters",
			args:      []string{"mr", "comments", "1", "--created-after", "A", "--created-before", "B"},
			resp:      "[]",
			wantQuery: map[string]string{"created_after": "A", "created_before": "B"},
		},
		{
			name: "project owned filters",
			args: []string{"project", "owned", "--order-by", "name", "--sort", "asc",
				"--archived=false", "--with-push", "--visibility-levels", "20"},
			resp: "[]",
			wantQuery: map[string]string{
				"order_by": "name", "sort": "asc", "archived": "false",
				"with_push": "true", "visibility_levels": "20",
			},
		},
		{
			name: "project create feature flags",
			args: []string{"project", "create", "--name", "n", "--issues-enabled=false",
				"--merge-requests-enabled", "--wiki-enabled", "--public"},
			resp: "{}",
			wantBody: map[string]interface{}{
				"issues_enabled": false, "merge_requests_enabled": true,
				"wiki_enabled": true, "public": true,
			},
		},
		{
			name: "project update limits",
			args: []string{"project", "update", "--limit-file-size", "12.5", "--limit-lfs-file-size", "20",
				"--tag-name-regex", "v.*", "--tag-create-push-level", "0"},
			resp: "{}",
			wantBody: map[string]interface{}{
				"limit_file_size": 12.5, "limit_lfs_file_size": float64(20),
				"tag_name_regex": "v.*", "tag_create_push_level": float64(0),
			},
		},
		{
			name:      "project search filters",
			args:      []string{"project", "search", "foo", "--page", "2", "--per-page", "10", "--abandoned"},
			resp:      "[]",
			wantQuery: map[string]string{"search": "foo", "page": "2", "per_page": "10", "abandoned": "true"},
		},
		{
			name:     "webhook create --review-events --secret-token",
			args:     []string{"webhook", "create", "--url", "http://x", "--review-events", "--secret-token", "tok"},
			resp:     "{}",
			wantBody: map[string]interface{}{"review_events": true, "token": "tok"},
		},
		{
			name:     "webhook update --review-events --secret-token",
			args:     []string{"webhook", "update", "1", "--review-events=false", "--secret-token", "tok2"},
			resp:     "{}",
			wantBody: map[string]interface{}{"review_events": false, "token": "tok2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetCommandFlags()
			mux := setupTest(t)
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tt.wantQuery {
					if got := r.URL.Query().Get(k); got != v {
						t.Errorf("query %s = %q, want %q", k, got, v)
					}
				}
				if len(tt.wantBody) > 0 {
					var body map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode body: %v", err)
					}
					for k, v := range tt.wantBody {
						if body[k] != v {
							t.Errorf("body %s = %v, want %v", k, body[k], v)
						}
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.resp))
			})
			if _, err := executeCommand(tt.args...); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestAddedCommandsReachSDK 验证新增命令确实调用了对应的 SDK 方法并带上了参数。
func TestAddedCommandsReachSDK(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		resp      string
		wantBody  map[string]interface{}
		wantQuery map[string]string
	}{
		{
			name:     "mr create-comment",
			args:     []string{"mr", "create-comment", "1", "--body", "hi"},
			resp:     "{}",
			wantBody: map[string]interface{}{"body": "hi"},
		},
		{
			name:     "review submit arbitrary reviewer_event",
			args:     []string{"review", "submit", "1", "--reviewer-event", "comment", "--message", "ok"},
			resp:     "{}",
			wantBody: map[string]interface{}{"reviewer_event": "comment", "summary": "ok"},
		},
		{
			name:     "project member-add",
			args:     []string{"project", "member-add", "--user-id", "5", "--access-level", "30"},
			resp:     "{}",
			wantBody: map[string]interface{}{"user_id": float64(5), "access_level": float64(30)},
		},
		{
			name:     "review commit-invite",
			args:     []string{"review", "commit-invite", "1", "--necessary-reviewer-id", "4"},
			resp:     "{}",
			wantBody: map[string]interface{}{"necessary_reviewer_id": float64(4)},
		},
		{
			name:      "repo archive --sha",
			args:      []string{"repo", "archive", "--sha", "main"},
			resp:      "", // 归档是二进制流，返回空 body
			wantQuery: map[string]string{"sha": "main"},
		},
		{
			name:     "auth session credentials",
			args:     []string{"auth", "session", "--login", "alice", "--password", "s3cret"},
			resp:     "{}",
			wantBody: map[string]interface{}{"login": "alice", "password": "s3cret"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetCommandFlags()
			mux := setupTest(t)
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				for k, v := range tt.wantQuery {
					if got := r.URL.Query().Get(k); got != v {
						t.Errorf("query %s = %q, want %q", k, got, v)
					}
				}
				if len(tt.wantBody) > 0 {
					var body map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode body: %v", err)
					}
					for k, v := range tt.wantBody {
						if body[k] != v {
							t.Errorf("body %s = %v, want %v", k, body[k], v)
						}
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tt.resp))
			})
			if _, err := executeCommand(tt.args...); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestAuthSessionWithoutPresetToken 验证 auth session 在无任何预置 token 时也能调用 SDK，
// 且不会携带占位的 PRIVATE-TOKEN 头。
func TestAuthSessionWithoutPresetToken(t *testing.T) {
	resetCommandFlags()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "" {
			t.Errorf("PRIVATE-TOKEN 头应被移除，实际为 %q", got)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body["login"] != "alice" || body["password"] != "p" {
			t.Errorf("session 请求体 = %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"private_token":"tok-from-session"}`))
	}))
	defer server.Close()

	setupTest(t)
	oldClient := apiClient
	t.Cleanup(func() {
		apiClient = oldClient
		flagBaseURL = ""
	})
	flagBaseURL = server.URL
	if err := initSessionClient(); err != nil {
		t.Fatalf("initSessionClient: %v", err)
	}

	// 命令直接写 os.Stdout，需重定向才能取到输出
	oldStdout := os.Stdout
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = pw
	t.Cleanup(func() { os.Stdout = oldStdout })
	if _, err := executeCommand("auth", "session", "--login", "alice", "--password", "p"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = pw.Close()
	captured, _ := io.ReadAll(pr)
	if !strings.Contains(string(captured), "tok-from-session") {
		t.Errorf("返回中未包含 private_token: %s", captured)
	}
}

// TestHelpKeepsExistingCommandsFirst 验证 --help / 参考卡中现有命令在前、新增命令在后。
func TestHelpKeepsExistingCommandsFirst(t *testing.T) {
	resetCommandFlags()
	setupTest(t)

	// Cobra 默认 help（子命令的 Available Commands 列表）
	out, err := executeCommand("group", "--help")
	if err != nil {
		t.Fatalf("group --help: %v", err)
	}
	start := strings.Index(out, "Available Commands:")
	if start < 0 {
		t.Fatalf("no Available Commands section:\n%s", out)
	}
	section := out[start:]
	if end := strings.Index(section, "\n\nFlags:"); end >= 0 {
		section = section[:end]
	}
	lastExisting, firstAdded := -1, -1
	for i, line := range strings.Split(section, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		switch name {
		case "create", "delete", "list", "members", "show", "update":
			lastExisting = i
		case "member-add", "member-delete", "member-update":
			if firstAdded < 0 {
				firstAdded = i
			}
		}
	}
	if lastExisting < 0 || firstAdded < 0 {
		t.Fatalf("unexpected Available Commands section:\n%s", out)
	}
	if lastExisting > firstAdded {
		t.Errorf("新增命令排在现有命令之前：lastExisting=%d firstAdded=%d\n%s", lastExisting, firstAdded, out)
	}

	// 自定义参考卡（gongfeng --help / skill init 使用）
	lines := buildSpecLines(rootCmd)
	lastExisting, firstAdded = -1, -1
	for i, l := range lines {
		if !strings.HasPrefix(l.text, "gongfeng group ") {
			continue
		}
		if strings.HasPrefix(l.text, "gongfeng group member-") {
			if firstAdded < 0 {
				firstAdded = i
			}
		} else {
			lastExisting = i
		}
	}
	if lastExisting < 0 || firstAdded < 0 || lastExisting > firstAdded {
		t.Errorf("参考卡中新增命令没有全部排在现有命令之后：lastExisting=%d firstAdded=%d", lastExisting, firstAdded)
	}
}
