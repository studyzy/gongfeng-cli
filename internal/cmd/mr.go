package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	gongfeng "github.com/studyzy/gongfeng-sdk-go"

	"github.com/studyzy/gongfeng-cli/internal/output"
)

// mr 子命令独有的 flag 变量
var (
	mrFlagState                 string
	mrFlagOrderBy               string
	mrFlagSort                  string
	mrFlagPage                  int
	mrFlagPerPage               int
	mrFlagSourceBranch          string
	mrFlagTargetBranch          string
	mrFlagTitle                 string
	mrFlagDescription           string
	mrFlagAssigneeID            int
	mrFlagReviewers             string
	mrFlagApproverRule          int
	mrFlagStateEvent            string
	mrFlagMergeMsg              string
	mrFlagTargetProjID          int
	mrFlagIID                   int
	mrFlagLabels                string
	mrFlagNecessaryReviewers    string
	mrFlagNecessaryApproverRule int
	mrFlagCreatedAfter          string
	mrFlagCreatedBefore         string
)

var mrCmd = &cobra.Command{
	Use:   "mr",
	Short: "合并请求管理",
	Long: `合并请求管理。

注意：所有子命令的 <mr_global_id> 参数指 MR 的【全局 id】，
而非项目内的 iid（在工蜂网页 URL 中看到的编号）。
可以用 ` + "`gongfeng --project-id=<pid> mr list`" + ` 输出中的 id 字段获取。`,
}

var mrListCmd = &cobra.Command{
	Use:   "list",
	Short: "获取 MR 列表",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		opts := &gongfeng.ListMergeRequestsOptions{
			ListOptions: gongfeng.ListOptions{
				Page:    mrFlagPage,
				PerPage: mrFlagPerPage,
			},
		}
		if mrFlagState != "" {
			opts.State = gongfeng.Ptr(mrFlagState)
		}
		if mrFlagOrderBy != "" {
			opts.OrderBy = gongfeng.Ptr(mrFlagOrderBy)
		}
		if mrFlagSort != "" {
			opts.Sort = gongfeng.Ptr(mrFlagSort)
		}
		if mrFlagIID != 0 {
			opts.IID = gongfeng.Ptr(mrFlagIID)
		}
		mrs, _, err := apiClient.MergeRequests.ListMergeRequests(context.Background(), projectID(), opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, mrs, !flagPretty)
	},
}

var mrShowCmd = &cobra.Command{
	Use:   "show <mr_global_id>",
	Short: "获取 MR 详情（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		mr, _, err := apiClient.MergeRequests.GetMergeRequest(context.Background(), projectID(), mrID)
		if err != nil {
			exitWithAPIError(err)
		}
		return printDetail(mr, "description")
	},
}

var mrCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建 MR",
	Long: `创建 MR。

--project-id 指定【源分支所在项目】（你自己的 fork 或主仓库）。
跨 fork 提交 MR 时，用 --target-project-id 指定要合入的目标项目，
此时源分支从 --project-id 项目读取，目标分支在 --target-project-id 项目。

示例：
  # 同仓库内创建
  gongfeng --project-id cls_team/repo mr create \
    --source-branch feature/x --target-branch master --title "feat: x"

  # fork → 上游（源分支在你的 fork，合入主仓库）
  gongfeng --project-id me/repo mr create \
    --source-branch feature/x --target-branch master \
    --target-project-id 123456 --title "feat: x"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		if mrFlagSourceBranch == "" {
			exitWithParamError("--source-branch is required", "Specify the source branch for the merge request")
		}
		if mrFlagTargetBranch == "" {
			exitWithParamError("--target-branch is required", "Specify the target branch for the merge request")
		}
		if mrFlagTitle == "" {
			exitWithParamError("--title is required", "Specify the title for the merge request")
		}
		opts := &gongfeng.CreateMergeRequestOptions{
			SourceBranch: gongfeng.Ptr(mrFlagSourceBranch),
			TargetBranch: gongfeng.Ptr(mrFlagTargetBranch),
			Title:        gongfeng.Ptr(mrFlagTitle),
		}
		if mrFlagDescription != "" {
			opts.Description = gongfeng.Ptr(mrFlagDescription)
		}
		if mrFlagAssigneeID != 0 {
			opts.AssigneeID = gongfeng.Ptr(mrFlagAssigneeID)
		}
		if mrFlagReviewers != "" {
			opts.Reviewers = gongfeng.Ptr(mrFlagReviewers)
		}
		if mrFlagApproverRule != 0 {
			opts.ApproverRule = gongfeng.Ptr(mrFlagApproverRule)
		}
		if mrFlagTargetProjID != 0 {
			opts.TargetProjectID = gongfeng.Ptr(mrFlagTargetProjID)
		}
		if mrFlagLabels != "" {
			opts.Labels = gongfeng.Ptr(mrFlagLabels)
		}
		if mrFlagNecessaryReviewers != "" {
			opts.NecessaryReviewers = gongfeng.Ptr(mrFlagNecessaryReviewers)
		}
		if mrFlagNecessaryApproverRule != 0 {
			opts.NecessaryApproverRule = gongfeng.Ptr(mrFlagNecessaryApproverRule)
		}
		mr, _, err := apiClient.MergeRequests.CreateMergeRequest(context.Background(), projectID(), opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return printDetail(mr, "description")
	},
}

var mrUpdateCmd = &cobra.Command{
	Use:   "update <mr_global_id>",
	Short: "更新 MR（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		opts := &gongfeng.UpdateMergeRequestOptions{}
		if mrFlagTitle != "" {
			opts.Title = gongfeng.Ptr(mrFlagTitle)
		}
		if mrFlagDescription != "" {
			opts.Description = gongfeng.Ptr(mrFlagDescription)
		}
		if mrFlagTargetBranch != "" {
			opts.TargetBranch = gongfeng.Ptr(mrFlagTargetBranch)
		}
		if mrFlagAssigneeID != 0 {
			opts.AssigneeID = gongfeng.Ptr(mrFlagAssigneeID)
		}
		if mrFlagStateEvent != "" {
			opts.StateEvent = gongfeng.Ptr(mrFlagStateEvent)
		}
		if mrFlagLabels != "" {
			opts.Labels = gongfeng.Ptr(mrFlagLabels)
		}
		mr, _, err := apiClient.MergeRequests.UpdateMergeRequest(context.Background(), projectID(), mrID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return printDetail(mr, "description")
	},
}

var mrAcceptCmd = &cobra.Command{
	Use:   "accept <mr_global_id>",
	Short: "合并 MR（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		opts := &gongfeng.AcceptMergeRequestOptions{}
		if mrFlagMergeMsg != "" {
			opts.MergeCommitMessage = gongfeng.Ptr(mrFlagMergeMsg)
		}
		mr, _, err := apiClient.MergeRequests.AcceptMergeRequest(context.Background(), projectID(), mrID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return printDetail(mr, "description")
	},
}

var mrChangesCmd = &cobra.Command{
	Use:   "changes <mr_global_id>",
	Short: "获取 MR 代码变更（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		changes, _, err := apiClient.MergeRequests.GetMergeRequestChanges(context.Background(), projectID(), mrID)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, changes, !flagPretty)
	},
}

var mrCommitsCmd = &cobra.Command{
	Use:   "commits <mr_global_id>",
	Short: "获取 MR 提交列表（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		opts := &gongfeng.ListMergeRequestCommitsOptions{
			ListOptions: gongfeng.ListOptions{
				Page:    mrFlagPage,
				PerPage: mrFlagPerPage,
			},
		}
		commits, _, err := apiClient.MergeRequests.ListMergeRequestCommits(context.Background(), projectID(), mrID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, commits, !flagPretty)
	},
}

var mrCommentsCmd = &cobra.Command{
	Use:   "comments <mr_global_id>",
	Short: "获取 MR 评论列表（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		opts := &gongfeng.ListMRCommentsOptions{
			ListOptions: gongfeng.ListOptions{
				Page:    mrFlagPage,
				PerPage: mrFlagPerPage,
			},
		}
		if mrFlagCreatedAfter != "" {
			opts.CreatedAfter = gongfeng.Ptr(mrFlagCreatedAfter)
		}
		if mrFlagCreatedBefore != "" {
			opts.CreatedBefore = gongfeng.Ptr(mrFlagCreatedBefore)
		}
		comments, _, err := apiClient.MergeRequests.ListMRComments(context.Background(), projectID(), mrID, opts)
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, comments, !flagPretty)
	},
}

var mrDownloadFilesCmd = &cobra.Command{
	Use:   "download-files <mr_global_id>",
	Short: "下载 MR 差异文件集（mr_global_id 为全局 id，非 iid）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		mrID := atoi(args[0], "mr_global_id")
		_, err := apiClient.MergeRequests.DownloadMergeRequestChangedFiles(context.Background(), projectID(), mrID, os.Stdout)
		if err != nil {
			exitWithAPIError(err)
		}
		return nil
	},
}

func init() {
	// list flags
	mrListCmd.Flags().StringVar(&mrFlagState, "state", "", "MR 状态过滤，不填返回全部（枚举：opened/closed/merged）")
	mrListCmd.Flags().StringVar(&mrFlagOrderBy, "order-by", "", "排序字段，默认 created_at（枚举：created_at/updated_at）")
	mrListCmd.Flags().StringVar(&mrFlagSort, "sort", "", "排序方向，默认 desc（枚举：asc/desc）")
	mrListCmd.Flags().IntVar(&mrFlagPage, "page", 0, "页码，默认 1")
	mrListCmd.Flags().IntVar(&mrFlagPerPage, "per-page", 0, "每页数量，1-100，默认 20")
	mrListCmd.Flags().IntVar(&mrFlagIID, "iid", 0, "项目内 MR 编号 iid 过滤")

	// create flags
	mrCreateCmd.Flags().StringVar(&mrFlagSourceBranch, "source-branch", "", "源分支（必需）")
	mrCreateCmd.Flags().StringVar(&mrFlagTargetBranch, "target-branch", "", "目标分支（必需）")
	mrCreateCmd.Flags().StringVar(&mrFlagTitle, "title", "", "MR 标题（必需）")
	mrCreateCmd.Flags().StringVar(&mrFlagDescription, "description", "", "MR 描述")
	mrCreateCmd.Flags().IntVar(&mrFlagAssigneeID, "assignee-id", 0, "指派人 ID")
	mrCreateCmd.Flags().StringVar(&mrFlagReviewers, "reviewers", "", "评审人 ID，逗号分隔（取值：id1,id2）")
	mrCreateCmd.Flags().IntVar(&mrFlagApproverRule, "approver-rule", 0, "审批规则，-1 全部通过/1 单人通过/2+ 多人通过（枚举：-1/1/2+）")
	mrCreateCmd.Flags().IntVar(&mrFlagTargetProjID, "target-project-id", 0, "目标项目 ID，跨 fork 提交 MR 时指定合入项目")
	mrCreateCmd.Flags().StringVar(&mrFlagLabels, "labels", "", "MR 标签，逗号分隔（取值：a,b,c）")
	mrCreateCmd.Flags().StringVar(&mrFlagNecessaryReviewers, "necessary-reviewers", "", "必要评审人 ID，逗号分隔（取值：id1,id2）")
	mrCreateCmd.Flags().IntVar(&mrFlagNecessaryApproverRule, "necessary-approver-rule", 0, "必要评审人规则，0 不需要/-1 全部/1 单人/2+ 多人（枚举：0/-1/1/2+）")

	// update flags
	mrUpdateCmd.Flags().StringVar(&mrFlagTitle, "title", "", "MR 标题")
	mrUpdateCmd.Flags().StringVar(&mrFlagDescription, "description", "", "MR 描述")
	mrUpdateCmd.Flags().StringVar(&mrFlagTargetBranch, "target-branch", "", "目标分支")
	mrUpdateCmd.Flags().IntVar(&mrFlagAssigneeID, "assignee-id", 0, "指派人 ID")
	mrUpdateCmd.Flags().StringVar(&mrFlagStateEvent, "state-event", "", "状态事件（枚举：close/reopen）")
	mrUpdateCmd.Flags().StringVar(&mrFlagLabels, "labels", "", "MR 标签，逗号分隔（取值：a,b,c）")

	// accept flags
	mrAcceptCmd.Flags().StringVar(&mrFlagMergeMsg, "merge-commit-message", "", "合并提交信息")

	// commits flags
	mrCommitsCmd.Flags().IntVar(&mrFlagPage, "page", 0, "页码，默认 1")
	mrCommitsCmd.Flags().IntVar(&mrFlagPerPage, "per-page", 0, "每页数量，1-100，默认 20")

	// comments flags
	mrCommentsCmd.Flags().IntVar(&mrFlagPage, "page", 0, "页码，默认 1")
	mrCommentsCmd.Flags().IntVar(&mrFlagPerPage, "per-page", 0, "每页数量，1-100，默认 20")
	mrCommentsCmd.Flags().StringVar(&mrFlagCreatedAfter, "created-after", "", "创建时间起始过滤（取值：yyyy-MM-dd'T'HH:mm:ssZ）")
	mrCommentsCmd.Flags().StringVar(&mrFlagCreatedBefore, "created-before", "", "创建时间截止过滤（取值：yyyy-MM-dd'T'HH:mm:ssZ）")

	mrCmd.AddCommand(mrListCmd, mrShowCmd, mrCreateCmd, mrUpdateCmd, mrAcceptCmd, mrChangesCmd, mrCommitsCmd, mrCommentsCmd, mrDownloadFilesCmd)
	rootCmd.AddCommand(mrCmd)
}
