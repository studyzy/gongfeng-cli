// Package cmd 中的 extra.go 补齐此前没有对应 CLI 子命令的 SDK 方法，
// 以及仅在语义化命令里被写死、无法自由设置的 SDK 参数（reviewer_event）。
//
// 所有命令都通过 addedCommand() 标记，--help / 参考卡中排在同组现有命令之后。
package cmd

import (
	"context"
	"net/http"
	"os"

	"github.com/spf13/cobra"
	gongfeng "github.com/studyzy/gongfeng-sdk-go"

	"github.com/studyzy/gongfeng-cli/internal/output"
)

// stripTokenTransport 去掉 PRIVATE-TOKEN 请求头。
// auth session 通过 login/email/password 换取 token，不能携带（占位的）预置凭据。
type stripTokenTransport struct{ base http.RoundTripper }

func (t stripTokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Del("PRIVATE-TOKEN")
	return t.base.RoundTrip(clone)
}

// initSessionClient 为 auth session 构造无预置凭据的客户端。
// SDK 的 NewClient 要求 token 非空，因此用占位值并在传输层去掉 PRIVATE-TOKEN 头。
func initSessionClient() error {
	baseURL := flagBaseURL
	if baseURL == "" {
		baseURL = os.Getenv("GONGFENG_BASE_URL")
	}
	var opts []gongfeng.ClientOptionFunc
	if baseURL != "" {
		opts = append(opts, gongfeng.WithBaseURL(baseURL))
	}
	opts = append(opts, gongfeng.WithHTTPClient(&http.Client{
		Transport: stripTokenTransport{base: http.DefaultTransport},
	}))
	client, err := gongfeng.NewClient("session-login", opts...)
	if err != nil {
		output.PrintError(os.Stderr, "client_error",
			"Failed to create API client: "+err.Error(),
			"Check your token and base URL configuration.")
		os.Exit(output.ExitAPIError)
	}
	apiClient = client
	return nil
}

// extra 子命令独有的 flag 变量
var (
	exMemberUserID        int
	exMemberAccessLevel   int
	exMRCommentBody       string
	exRepoArchiveSHA      string
	exCompareFrom         string
	exCompareTo           string
	exCompareStraight     bool
	exReviewerID          int
	exNecessaryReviewerID int
	exReviewerEvent       string
	exReviewSummary       string
	exSessionLogin        string
	exSessionEmail        string
	exSessionPassword     string
)

// --- branch ---

var exBranchProtectedShowCmd = addedCommand(&cobra.Command{
	Use:   "protected-show <branch_name>",
	Short: "获取保护分支详情",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		branch, _, err := apiClient.Branches.GetProtectedBranch(context.Background(), projectID(), args[0])
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, branch, !flagPretty)
	},
})

// --- group ---

var exGroupMemberAddCmd = addedCommand(&cobra.Command{
	Use:   "member-add <group_id>",
	Short: "添加项目组成员",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		gid := atoi(args[0], "group_id")
		if exMemberUserID == 0 {
			exitWithParamError("--user-id is required", "Specify the user ID to add")
		}
		opts := &gongfeng.AddGroupMemberOptions{UserID: gongfeng.Ptr(exMemberUserID)}
		if cmd.Flags().Changed("access-level") {
			opts.AccessLevel = gongfeng.Ptr(gongfeng.AccessLevelValue(exMemberAccessLevel))
		}
		member, _, err := apiClient.Groups.AddGroupMember(context.Background(), gid, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, member, !flagPretty)
	},
})

var exGroupMemberUpdateCmd = addedCommand(&cobra.Command{
	Use:   "member-update <group_id> <user_id>",
	Short: "编辑项目组成员权限",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		gid := atoi(args[0], "group_id")
		userID := atoi(args[1], "user_id")
		opts := &gongfeng.EditGroupMemberOptions{}
		if cmd.Flags().Changed("access-level") {
			opts.AccessLevel = gongfeng.Ptr(gongfeng.AccessLevelValue(exMemberAccessLevel))
		}
		member, _, err := apiClient.Groups.EditGroupMember(context.Background(), gid, userID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, member, !flagPretty)
	},
})

var exGroupMemberDeleteCmd = addedCommand(&cobra.Command{
	Use:   "member-delete <group_id> <user_id>",
	Short: "删除项目组成员",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		gid := atoi(args[0], "group_id")
		userID := atoi(args[1], "user_id")
		_, err := apiClient.Groups.DeleteGroupMember(context.Background(), gid, userID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, &output.SuccessResponse{Success: true}, !flagPretty)
	},
})

// --- issue ---

var exIssueSubscriptionCmd = addedCommand(&cobra.Command{
	Use:   "subscription <issue_id>",
	Short: "查询缺陷订阅状态",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		issueID := atoi(args[0], "issue_id")
		subscribed, _, err := apiClient.Issues.GetIssueSubscription(context.Background(), projectID(), issueID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, map[string]bool{"subscribed": subscribed}, !flagPretty)
	},
})

// --- mr ---

var exMRCreateCommentCmd = addedCommand(&cobra.Command{
	Use:   "create-comment <mr_id>",
	Short: "创建 MR 评论（merge_requests 评论接口）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_id")
		if exMRCommentBody == "" {
			exitWithParamError("--body is required", "Specify the comment body")
		}
		opts := &gongfeng.CreateMRCommentOptions{Body: gongfeng.Ptr(exMRCommentBody)}
		comment, _, err := apiClient.MergeRequests.CreateMRComment(context.Background(), projectID(), mrID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, comment, !flagPretty)
	},
})

var exMRSubscriptionCmd = addedCommand(&cobra.Command{
	Use:   "subscription <mr_id>",
	Short: "查询 MR 订阅状态",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_id")
		sub, _, err := apiClient.MergeRequests.GetMRSubscription(context.Background(), projectID(), mrID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, sub, !flagPretty)
	},
})

var exMRSubscribeCmd = addedCommand(&cobra.Command{
	Use:   "subscribe <mr_id>",
	Short: "订阅 MR",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_id")
		sub, _, err := apiClient.MergeRequests.SubscribeMR(context.Background(), projectID(), mrID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, sub, !flagPretty)
	},
})

var exMRUnsubscribeCmd = addedCommand(&cobra.Command{
	Use:   "unsubscribe <mr_id>",
	Short: "取消订阅 MR",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_id")
		sub, _, err := apiClient.MergeRequests.UnsubscribeMR(context.Background(), projectID(), mrID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, sub, !flagPretty)
	},
})

// --- project ---

var exProjectMemberAddCmd = addedCommand(&cobra.Command{
	Use:   "member-add",
	Short: "添加项目成员",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		if exMemberUserID == 0 {
			exitWithParamError("--user-id is required", "Specify the user ID to add")
		}
		opts := &gongfeng.AddProjectMemberOptions{UserID: gongfeng.Ptr(exMemberUserID)}
		if cmd.Flags().Changed("access-level") {
			opts.AccessLevel = gongfeng.Ptr(gongfeng.AccessLevelValue(exMemberAccessLevel))
		}
		member, _, err := apiClient.Projects.AddProjectMember(context.Background(), projectID(), opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, member, !flagPretty)
	},
})

var exProjectMemberUpdateCmd = addedCommand(&cobra.Command{
	Use:   "member-update <user_id>",
	Short: "编辑项目成员权限",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		userID := atoi(args[0], "user_id")
		opts := &gongfeng.EditProjectMemberOptions{}
		if cmd.Flags().Changed("access-level") {
			opts.AccessLevel = gongfeng.Ptr(gongfeng.AccessLevelValue(exMemberAccessLevel))
		}
		member, _, err := apiClient.Projects.EditProjectMember(context.Background(), projectID(), userID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, member, !flagPretty)
	},
})

var exProjectMemberDeleteCmd = addedCommand(&cobra.Command{
	Use:   "member-delete <user_id>",
	Short: "删除项目成员",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		userID := atoi(args[0], "user_id")
		_, err := apiClient.Projects.DeleteProjectMember(context.Background(), projectID(), userID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, &output.SuccessResponse{Success: true}, !flagPretty)
	},
})

// --- repo ---

var exRepoArchiveCmd = addedCommand(&cobra.Command{
	Use:   "archive",
	Short: "下载仓库归档（zip 字节流）",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		opts := &gongfeng.ArchiveOptions{}
		if exRepoArchiveSHA != "" {
			opts.SHA = gongfeng.Ptr(exRepoArchiveSHA)
		}
		_, err := apiClient.Repositories.Archive(context.Background(), projectID(), os.Stdout, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return nil
	},
})

var exRepoCompareDownloadCmd = addedCommand(&cobra.Command{
	Use:   "compare-download",
	Short: "下载两个分支/Tag/SHA 的差异文件集",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		if exCompareFrom == "" {
			exitWithParamError("--from is required", "Specify the source ref")
		}
		if exCompareTo == "" {
			exitWithParamError("--to is required", "Specify the target ref")
		}
		opts := &gongfeng.CompareOptions{
			From: gongfeng.Ptr(exCompareFrom),
			To:   gongfeng.Ptr(exCompareTo),
		}
		if cmd.Flags().Changed("straight") {
			opts.Straight = gongfeng.Ptr(exCompareStraight)
		}
		_, err := apiClient.Repositories.DownloadCompareChangedFiles(context.Background(), projectID(), os.Stdout, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return nil
	},
})

// --- review ---

var exReviewSubmitCmd = addedCommand(&cobra.Command{
	Use:   "submit <mr_id>",
	Short: "提交 MR 评审意见（可指定评审人事件）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_id")
		if exReviewerEvent == "" {
			exitWithParamError("--reviewer-event is required", "Specify one of comment/approve/require_change/deny")
		}
		opts := &gongfeng.SubmitMRReviewSummaryOptions{ReviewerEvent: gongfeng.Ptr(exReviewerEvent)}
		if exReviewSummary != "" {
			opts.Summary = gongfeng.Ptr(exReviewSummary)
		}
		_, _, err := apiClient.Reviews.SubmitMRReviewSummary(context.Background(), projectID(), mrID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, &output.SuccessResponse{Success: true}, !flagPretty)
	},
})

var exReviewCommitSubmitCmd = addedCommand(&cobra.Command{
	Use:   "commit-submit <review_id>",
	Short: "提交 Commit 评审意见（可指定评审人事件）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		reviewID := atoi(args[0], "review_id")
		if exReviewerEvent == "" {
			exitWithParamError("--reviewer-event is required", "Specify one of comment/approve/require_change/deny")
		}
		opts := &gongfeng.SubmitCommitReviewSummaryOptions{ReviewerEvent: gongfeng.Ptr(exReviewerEvent)}
		if exReviewSummary != "" {
			opts.Summary = gongfeng.Ptr(exReviewSummary)
		}
		_, _, err := apiClient.Reviews.SubmitCommitReviewSummary(context.Background(), projectID(), reviewID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, &output.SuccessResponse{Success: true}, !flagPretty)
	},
})

var exReviewCommitDownloadCmd = addedCommand(&cobra.Command{
	Use:   "commit-download <review_id>",
	Short: "下载 Commit 评审差异文件集",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		reviewID := atoi(args[0], "review_id")
		_, err := apiClient.Reviews.DownloadCommitReviewChangedFiles(context.Background(), projectID(), reviewID, os.Stdout)
		if err != nil {
			exitWithAPIError(err)
		}
		return nil
	},
})

var exReviewCommitInviteCmd = addedCommand(&cobra.Command{
	Use:   "commit-invite <review_id>",
	Short: "邀请 Commit 评审人",
	Long:  "--reviewer-id 与 --necessary-reviewer-id 至少填一个（官方文档：二者必须有一个有值）。",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		reviewID := atoi(args[0], "review_id")
		if exReviewerID == 0 && exNecessaryReviewerID == 0 {
			exitWithParamError("--reviewer-id or --necessary-reviewer-id is required", "Specify a reviewer user ID")
		}
		opts := &gongfeng.InviteCommitReviewerOptions{}
		if exReviewerID != 0 {
			opts.ReviewerID = gongfeng.Ptr(exReviewerID)
		}
		if exNecessaryReviewerID != 0 {
			opts.NecessaryReviewerID = gongfeng.Ptr(exNecessaryReviewerID)
		}
		_, err := apiClient.Reviews.InviteCommitReviewer(context.Background(), projectID(), reviewID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, &output.SuccessResponse{Success: true}, !flagPretty)
	},
})

var exReviewCommitRemoveCmd = addedCommand(&cobra.Command{
	Use:   "commit-remove <review_id>",
	Short: "移除 Commit 评审人",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		reviewID := atoi(args[0], "review_id")
		if exReviewerID == 0 {
			exitWithParamError("--reviewer-id is required", "Specify the reviewer user ID to remove")
		}
		opts := &gongfeng.RemoveCommitReviewerOptions{ReviewerID: gongfeng.Ptr(exReviewerID)}
		_, err := apiClient.Reviews.RemoveCommitReviewer(context.Background(), projectID(), reviewID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, &output.SuccessResponse{Success: true}, !flagPretty)
	},
})

// --- auth ---

var exAuthSessionCmd = addedCommand(&cobra.Command{
	Use:   "session",
	Short: "通过登录凭据获取私有令牌",
	Long:  "调用 POST /session，用 login/email/password 换取 private_token。\n注意：密码作为命令行参数会出现在进程列表中，请谨慎使用。",
	RunE: func(cmd *cobra.Command, args []string) error {
		if exSessionLogin == "" && exSessionEmail == "" && exSessionPassword == "" {
			exitWithParamError("credentials required", "Provide --login/--email/--password")
		}
		opts := &gongfeng.GetSessionOptions{}
		if exSessionLogin != "" {
			opts.Login = gongfeng.Ptr(exSessionLogin)
		}
		if exSessionEmail != "" {
			opts.Email = gongfeng.Ptr(exSessionEmail)
		}
		if exSessionPassword != "" {
			opts.Password = gongfeng.Ptr(exSessionPassword)
		}
		session, _, err := apiClient.Session.GetSession(context.Background(), opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, session, !flagPretty)
	},
})

func init() {
	// branch
	branchCmd.AddCommand(exBranchProtectedShowCmd)

	// group members
	exGroupMemberAddCmd.Flags().IntVar(&exMemberUserID, "user-id", 0, "用户 ID（必需）")
	exGroupMemberAddCmd.Flags().IntVar(&exMemberAccessLevel, "access-level", 0, "权限级别（枚举：10/15/20/30/40/50）")
	exGroupMemberUpdateCmd.Flags().IntVar(&exMemberAccessLevel, "access-level", 0, "权限级别（枚举：10/15/20/30/40/50）")
	groupCmd.AddCommand(exGroupMemberAddCmd, exGroupMemberUpdateCmd, exGroupMemberDeleteCmd)

	// issue
	issueCmd.AddCommand(exIssueSubscriptionCmd)

	// mr
	exMRCreateCommentCmd.Flags().StringVar(&exMRCommentBody, "body", "", "评论内容（必需）")
	mrCmd.AddCommand(exMRCreateCommentCmd, exMRSubscriptionCmd, exMRSubscribeCmd, exMRUnsubscribeCmd)

	// project members
	exProjectMemberAddCmd.Flags().IntVar(&exMemberUserID, "user-id", 0, "用户 ID（必需）")
	exProjectMemberAddCmd.Flags().IntVar(&exMemberAccessLevel, "access-level", 0, "权限级别（枚举：10/15/20/30/40/50）")
	exProjectMemberUpdateCmd.Flags().IntVar(&exMemberAccessLevel, "access-level", 0, "权限级别（枚举：10/15/20/30/40/50）")
	projectCmd.AddCommand(exProjectMemberAddCmd, exProjectMemberUpdateCmd, exProjectMemberDeleteCmd)

	// repo
	exRepoArchiveCmd.Flags().StringVar(&exRepoArchiveSHA, "sha", "", "commit hash/分支名/tag（取值：sha|branch|tag）")
	exRepoCompareDownloadCmd.Flags().StringVar(&exCompareFrom, "from", "", "源分支/Tag/SHA（必需）")
	exRepoCompareDownloadCmd.Flags().StringVar(&exCompareTo, "to", "", "目标分支/Tag/SHA（必需）")
	exRepoCompareDownloadCmd.Flags().BoolVar(&exCompareStraight, "straight", false, "直接比较模式，布尔值；true 两点比较/false 三点比较，默认 false")
	repoCmd.AddCommand(exRepoArchiveCmd, exRepoCompareDownloadCmd)

	// review
	for _, c := range []*cobra.Command{exReviewSubmitCmd, exReviewCommitSubmitCmd} {
		c.Flags().StringVar(&exReviewerEvent, "reviewer-event", "", "评审人事件（枚举：comment/approve/require_change/deny）（必需）")
		c.Flags().StringVar(&exReviewSummary, "message", "", "评审意见")
	}
	exReviewCommitInviteCmd.Flags().IntVar(&exReviewerID, "reviewer-id", 0, "评审人用户 ID")
	exReviewCommitInviteCmd.Flags().IntVar(&exNecessaryReviewerID, "necessary-reviewer-id", 0, "必要评审人用户 ID")
	exReviewCommitRemoveCmd.Flags().IntVar(&exReviewerID, "reviewer-id", 0, "评审人用户 ID（必需）")
	reviewCmd.AddCommand(
		exReviewSubmitCmd, exReviewCommitSubmitCmd, exReviewCommitDownloadCmd,
		exReviewCommitInviteCmd, exReviewCommitRemoveCmd,
	)

	// auth
	exAuthSessionCmd.Flags().StringVar(&exSessionLogin, "login", "", "登录用户名")
	exAuthSessionCmd.Flags().StringVar(&exSessionEmail, "email", "", "用户邮箱")
	exAuthSessionCmd.Flags().StringVar(&exSessionPassword, "password", "", "用户密码")
	authCmd.AddCommand(exAuthSessionCmd)
}
