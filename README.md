# gongfeng-cli

面向 AI Agent 的腾讯工蜂命令行工具，通过工蜂 REST API v3 实现代码托管操作。输出按最小 token 消耗设计，帮助文本本身就是机器可读的命令参考。

## 安装

方式一（推荐，无需源码）：

```bash
go install github.com/studyzy/gongfeng-cli/cmd/gongfeng@latest
```

方式二，从源码构建：`make install` 安装到 `$GOPATH/bin`，`make build` 只在当前目录生成 `./gongfeng`。

```bash
git clone git@github.com:studyzy/gongfeng-cli.git && cd gongfeng-cli
make install
```

## 快速开始

```bash
gongfeng project list
gongfeng project show namespace/myproject   # 数字 ID 或 namespace/project 路径
gongfeng mr list --state=opened
gongfeng issue create --title "Bug: 登录失败" --description "详情..."

# 创建跨 fork MR：--project-id = 源分支所在项目（你的 fork）
#                  --target-project-id = 要合入的上游项目（整数 ID）
gongfeng --project-id me/repo mr create \
  --source-branch feature/xxx --target-branch main \
  --target-project-id 123456 --title "feat: 新功能"

# 合并 MR：参数是全局 id，不是网页 URL 里的 iid
gongfeng mr accept 42

gongfeng --help          # 完整命令参考
gongfeng mr list --help  # 单个命令的参数明细
```

## 认证与配置

### 凭据来源与优先级

优先级：**CLI flag > 环境变量 > `./.gongfeng.json` > `~/.gongfeng.json`**。

| 配置项 | CLI flag | 环境变量 | JSON 字段 | 默认值 |
|---|---|---|---|---|
| Private Token | `--token` | `GONGFENG_TOKEN` | `token` | — |
| 项目 ID | `--project-id` | `GONGFENG_PROJECT_ID` | `project_id` | — |
| API 地址 | `--base-url` | `GONGFENG_BASE_URL` | `base_url` | `https://git.code.tencent.com/` |
| 多站点列表 | — | — | 顶层数组 或 `sites` | — |

`--project-id` 支持整数 ID 或 `namespace/project` 路径；大多数命令需要它，也可写入配置文件。

### 登录

```bash
gongfeng auth login --token <private_token>                         # 写入 ~/.gongfeng.json
gongfeng auth login --token <private_token> --local                # 写入当前目录 .gongfeng.json
gongfeng auth login --token <t> --base-url https://a.example.com/  # 多站点：按 host 追加/更新一个站点
```

`auth login` 不需要预置凭据；`auth session` 可用 `--login`/`--email`/`--password` 换取 token。

### 配置文件

`~/.gongfeng.json`（全局）与 `./.gongfeng.json`（项目级）可共存，项目级优先。三种写法等价，按需选一种：

单站点（旧格式，完全兼容）：

```json
{
  "token": "your-private-token",
  "project_id": "namespace/project",
  "base_url": "https://your-gongfeng.example.com/"
}
```

多站点（最简写法，直接写数组）：

```json
[
  { "token": "token-a", "base_url": "https://gongfeng-a.example.com/" },
  { "token": "token-b", "base_url": "https://gongfeng-b.example.com/" }
]
```

需要在同一文件同时写 `project_id` 时，用对象写法：

```json
{
  "sites": [
    { "token": "token-a", "base_url": "https://gongfeng-a.example.com/" },
    { "token": "token-b", "base_url": "https://gongfeng-b.example.com/" }
  ],
  "project_id": "namespace/project"
}
```

`auth login --base-url <url>` 写出的就是上面的数组形式（同一 host 再次登录会更新 token）。

### 多站点自动选站

配了多个站点时，CLI 取每个站点 `base_url` 的 host（忽略端口与大小写），与当前目录 `git remote -v` 的 URL host 比较；SSH（`git@host:team/proj.git`）与 HTTPS 都能识别。规则：

- 只配了一个站点（或旧单对象格式）→ 直接使用，无需处于 git 仓库。
- 显式指定 `--token`、`--base-url`、`GONGFENG_TOKEN`、`GONGFENG_BASE_URL` 时优先级最高，跳过自动选站；仅给 `--base-url` 而未给 token 时，按 host 选中对应站点并采用它的 token。
- 多个站点但当前目录不在 git 仓库、或 remote 未匹配到任何站点 → 明确报错，不会静默连到错误站点；此时用 `--token`/`--base-url` 或环境变量强制指定。
- `./.gongfeng.json` 中的 `sites` 优先于 `~/.gongfeng.json`，可为某个项目覆盖同名 host 的凭据。
- 多站点场景不要在 shell 里常驻 `GONGFENG_TOKEN`：它会跳过自动选站并连到默认站点。

## 命令参考与帮助

`gongfeng --help` 输出紧凑参考卡，是唯一权威命令参考；`<group> <leaf> --help` 输出该命令的参数明细；`gongfeng --version` 打印版本号。分组：

`auth · project · mr · commit · commit-status · branch · tag · issue · release · review · repo · group · namespace · label · milestone · note · fork · user · watcher · webhook · skill`

帮助文本的约定（面向 AI，内容优先、不做样式）：

- `<arg>` 是位置参数；无方括号的 flag 必填，`[...]` 可选；布尔 flag 不带值，出现即为 true。
- `--x=<v>` 中 `<v>` 是取值提示：枚举值（如 `--state=<pending/success/error/failure>`）、取值格式（如 `--color=<#RRGGBB>`）或类型（`<int>` / `<string>`）。
- 枚举以 `（枚举：a/b/c）` 标记并列出全部可选值，取值格式以 `（取值：...）` 标记；取值依据为工蜂官方 SDK 文档。官方文档未列出可选值的参数会明确标注，不虚构枚举。
- 全局标志只在参考卡首行 `Global:` 列出一次，子命令帮助不再重复；`Global notes:` 与 `Syntax:` 两行给出用途与语法图例。
- 位置参数中的 `<*id>` 均为整数全局 id（非 iid）；`<project_id>` 也可传路径；`<sha>` / `<ref>` 可为 commit hash、分支名或 tag。

## 输出格式

- 列表命令：默认紧凑 JSON（无缩进）。
- 详情命令：默认 Markdown（YAML frontmatter + 正文），`--json` 强制 JSON。
- `--pretty`：带缩进的 JSON，仅供人类阅读；AI Agent 不应使用（浪费 token），隐含 `--json`。
- 错误：stderr 上的紧凑 JSON，含 `error` / `message` / `hint` 字段，并对应退出码（认证 1 / 未找到 2 / 参数 3 / API 4）。

## AI Coding 工具集成

```bash
gongfeng skill init
```

交互式选择 Cursor / Codex / Claude Code 等工具（需 TTY），在对应目录写入 `SKILL.md`；内容与 `gongfeng --help` 的参考卡一致，让 AI Agent 自动发现 CLI 用法。

## SDK

工蜂 Go SDK 独立为 [gongfeng-sdk-go](https://github.com/studyzy/gongfeng-sdk-go)：

```bash
go get github.com/studyzy/gongfeng-sdk-go@latest
```

## 开发

```bash
make build            # 构建 ./gongfeng
make install          # 安装到 $GOPATH/bin
make test             # go test -race + 覆盖率
make coverage         # 生成 HTML 覆盖率报告
make lint             # fmt-check + vet + golangci-lint
make fmt              # gofmt -w + goimports -w
make ci               # 本地复现 CI：lint + test + build
make tidy             # go mod tidy
make clean            # 清理构建产物
make release-check    # 校验 .goreleaser.yml
make release-snapshot # 本地快照构建到 dist/
```

`make ci` 依次跑 `gofmt` / `goimports` / `go vet` / `golangci-lint` / `go test -race`（含覆盖率）/ `go build`。CI 由 [.github/workflows/ci.yml](.github/workflows/ci.yml) 定义，push / PR 到 main 时并行运行 build、test、lint 三个 Job。

## 发布

推送 `v*` tag 时 [.github/workflows/release.yml](.github/workflows/release.yml) 通过 [GoReleaser](https://goreleaser.com) 构建并发布到 GitHub Releases：

```bash
git tag v0.1.0
git push origin v0.1.0
```

产物：`gongfeng_<version>_linux_x86_64.tar.gz`、`gongfeng_<version>_macos_arm64.tar.gz`、`gongfeng_<version>_windows_x86_64.zip`、`checksums.txt`（SHA-256）。配置见 [.goreleaser.yml](.goreleaser.yml)，本地试跑 `make release-snapshot`。

## 许可证

Apache License 2.0
