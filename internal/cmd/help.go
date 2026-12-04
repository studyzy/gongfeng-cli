package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// addedCommandAnnotation 标记"后续补充"的命令。
// 这些命令在 --help / 参考卡中排在同组现有命令之后，避免打乱现有命令顺序。
const addedCommandAnnotation = "gongfeng-cli/added"

// argLegend 用一行说明参考卡的语法与位置参数语义，避免在每个命令里重复。
const argLegend = "Syntax: <arg> 为位置参数；无方括号的 flag 必填，[...] 可选；<*id> 为整数全局 id（非 iid）；<project_id> 也可传 namespace/project 路径；<sha>/<ref> 可为 commit hash/分支名/tag"

// globalNotes 用一行说明各全局标志的用途；替代原来在每份子命令帮助里重复 153 次的长说明。
const globalNotes = "Global notes: --project-id 供多数命令使用（也可写入配置）；--token/--base-url 覆盖凭据与站点；--json 强制 JSON；--pretty 仅供人类，AI 勿用"

// compactUsageTemplate 去掉 cobra 默认模板里重复的 Global Flags 块与
// "Use ... for more information" 尾巴。全局标志只在根参考卡的 Global: 行写一次。
// 该模板设在 root 上，所有子命令通过 UsageTemplate() 继承。
const compactUsageTemplate = `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if .HasAvailableSubCommands}}

Available Commands:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}
`

// addedCommand 给命令打上后续补充标记。
func addedCommand(c *cobra.Command) *cobra.Command {
	if c.Annotations == nil {
		c.Annotations = make(map[string]string)
	}
	c.Annotations[addedCommandAnnotation] = "true"
	return c
}

// isAddedCommand 判断命令是否为后续补充的命令。
func isAddedCommand(c *cobra.Command) bool {
	return c.Annotations[addedCommandAnnotation] == "true"
}

// sortCommandsForHelp 让每个命令层级的现有命令保持 Cobra 的字母序在前，
// 后续补充的命令按字母序排在后面。
// Cobra 的 Commands() 返回内部切片并会先按名称排序，这里做一次稳定分区；
// 分区后 commandsAreSorted 仍为 true，不会被重新按名称排序打乱。
func sortCommandsForHelp(root *cobra.Command) {
	cmds := root.Commands()
	sort.SliceStable(cmds, func(i, j int) bool {
		return !isAddedCommand(cmds[i]) && isAddedCommand(cmds[j])
	})
	for _, c := range cmds {
		if c.HasSubCommands() {
			sortCommandsForHelp(c)
		}
	}
}

// groupPriority 定义命令分组的显示优先级，数字越小越靠前
var groupPriority = map[string]int{
	"project": 1,
	"mr":      2,
	"branch":  3,
	"commit":  4,
	"issue":   5,
	"review":  6,
}

// specLine 表示一条命令参考行
type specLine struct {
	group string
	text  string
}

// buildSpecLines 遍历命令树，为每个叶子命令生成参考行，并按优先级排序
func buildSpecLines(root *cobra.Command) []specLine {
	sortCommandsForHelp(root)
	var lines []specLine
	walkSpecCommands(root, "", "", &lines)
	sortSpecLines(lines)
	return lines
}

// sortSpecLines 按 groupPriority 对参考行排序
func sortSpecLines(lines []specLine) {
	sort.SliceStable(lines, func(i, j int) bool {
		pi := getGroupPriority(lines[i].group)
		pj := getGroupPriority(lines[j].group)
		if pi != pj {
			return pi < pj
		}
		return lines[i].group < lines[j].group
	})
}

// getGroupPriority 返回分组的显示优先级
func getGroupPriority(group string) int {
	if p, ok := groupPriority[group]; ok {
		return p
	}
	return 100
}

// walkSpecCommands 递归遍历命令树，收集叶子命令的参考行
func walkSpecCommands(cmd *cobra.Command, prefix string, group string, lines *[]specLine) {
	for _, child := range cmd.Commands() {
		if child.Hidden || child.Name() == "help" || child.Name() == "completion" {
			continue
		}

		fullPath := child.Name()
		if prefix != "" {
			fullPath = prefix + " " + child.Name()
		}

		currentGroup := group
		if currentGroup == "" {
			currentGroup = child.Name()
		}

		if child.HasSubCommands() {
			walkSpecCommands(child, fullPath, currentGroup, lines)
		} else {
			line := commandToLine(child, fullPath)
			*lines = append(*lines, specLine{group: currentGroup, text: line})
		}
	}
}

// commandToLine 将 Cobra 命令转换为一行紧凑参考文本
func commandToLine(cmd *cobra.Command, path string) string {
	var b strings.Builder
	b.WriteString("gongfeng ")
	b.WriteString(path)

	for _, argName := range extractArgNames(cmd.Use) {
		b.WriteString(" <")
		b.WriteString(argName)
		b.WriteString(">")
	}

	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		if isGlobalFlag(f.Name) {
			return
		}
		b.WriteString(" ")
		b.WriteString(formatFlag(f))
	})

	if cmd.Short != "" {
		b.WriteString("  # ")
		b.WriteString(cmd.Short)
	}

	return b.String()
}

// formatFlag 将一个 flag 格式化为紧凑文本。
//   - bool flag 不带值；取值型 flag 必带 <...> 占位（枚举值/显式取值提示/类型）
//   - 必填 flag 不加方括号，可选 flag 加方括号
func formatFlag(f *pflag.Flag) string {
	hint := extractFlagHint(f.Usage)
	var body string
	switch {
	case f.Value.Type() == "bool":
		body = "--" + f.Name
	case hint != "":
		body = "--" + f.Name + "=<" + hint + ">"
	default:
		body = "--" + f.Name + "=<" + f.Value.Type() + ">"
	}
	if isFlagRequired(f) {
		return body
	}
	return "[" + body + "]"
}

// extractFlagHint 只从显式标记中提取取值提示：
//
//	（枚举：a/b/c） 多选一枚举
//	（取值：...）   取值格式 / 多值组合
//
// 其余全角括号里的中文说明（必需、举例、语义说明等）一律忽略，
// 不再被误当成取值塞进 <...>。
func extractFlagHint(usage string) string {
	for _, marker := range []string{"（枚举：", "（取值："} {
		start := strings.Index(usage, marker)
		if start < 0 {
			continue
		}
		rest := usage[start+len(marker):]
		if end := strings.Index(rest, "）"); end >= 0 {
			return strings.TrimSpace(rest[:end])
		}
	}
	return ""
}

// isFlagRequired 判断标志是否为必填
func isFlagRequired(f *pflag.Flag) bool {
	return strings.Contains(f.Usage, "必需") || strings.Contains(f.Usage, "必填")
}

// isGlobalFlag 判断是否为全局标志
func isGlobalFlag(name string) bool {
	switch name {
	case "token", "base-url", "project-id", "pretty", "json":
		return true
	default:
		return false
	}
}

// buildGlobalLine 从 root 的持久标志生成 Global: 行，避免硬编码漏列。
func buildGlobalLine(root *cobra.Command) string {
	var parts []string
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		parts = append(parts, formatFlag(f))
	})
	return "Global: " + strings.Join(parts, " ")
}

// printSpecOutput 输出完整的参考卡文本
func printSpecOutput(w *os.File, root *cobra.Command, lines []specLine) {
	fmt.Fprintf(w, "gongfeng - %s\n", root.Short)
	fmt.Fprintln(w, buildGlobalLine(root))
	fmt.Fprintln(w, globalNotes)
	fmt.Fprintln(w, argLegend)

	lastGroup := ""
	for _, l := range lines {
		if l.group != lastGroup {
			fmt.Fprintln(w)
			fmt.Fprintf(w, "# %s\n", l.group)
			lastGroup = l.group
		}
		fmt.Fprintln(w, l.text)
	}
}

// extractArgNames 按顺序列出 Use 字段里的全部位置参数名（可能不止一个）。
func extractArgNames(use string) []string {
	var names []string
	for {
		start := strings.Index(use, "<")
		if start < 0 {
			break
		}
		use = use[start+len("<"):]
		end := strings.Index(use, ">")
		if end < 0 {
			break
		}
		names = append(names, use[:end])
		use = use[end+len(">"):]
	}
	return names
}
