# gongfeng-cli

面向 AI Agent 的腾讯工蜂命令行工具，通过工蜂 API 实现代码托管核心操作。输出针对最小 token 消耗优化，列表默认紧凑 JSON、详情默认 Markdown。

## 安装

### 方式一：go install（推荐）

```bash
go install github.com/studyzy/gongfeng-cli/cmd/gongfeng@latest
```

### 方式二：从源码构建并安装

```bash
git clone git@github.com:studyzy/gongfeng-cli.git
cd gongfeng-cli
make install   # 编译并安装到 $GOPATH/bin
```

### 方式三：仅构建二进制

```bash
git clone git@github.com:studyzy/gongfeng-cli.git
cd gongfeng-cli
make build     # 在当前目录生成 ./gongfeng
```

## 认证

使用工蜂 Private Token 进行认证。

```bash
# 命令行登录（写入 ~/.gongfeng.json）
gongfeng auth login --token <your_private_token>

# 写入当前目录 .gongfeng.json
gongfeng auth login --token <your_private_token> --local

# 多站点：按 host 追加/更新一个站点，写入最简数组（同一 host 再次登录会更新 token）
gongfeng auth login --token <token_a> --base-url https://gongfeng-a.example.com/
gongfeng auth login --token <token_b> --base-url https://gongfeng-b.example.com/

# 或设置环境变量
export GONGFENG_TOKEN=<your_private_token>
```

凭据也可以直接写入配置文件 `~/.gongfeng.json` 或当前目录的 `.gongfeng.json`。

**凭据优先级**：环境变量 > `./.gongfeng.json` > `~/.gongfeng.json`，CLI flag（`--token`）可在调用时再次覆盖。

### 自定义工蜂站点地址（支持多站点）

如需连接私有部署的工蜂实例，可通过环境变量、配置文件或 `--base-url` 指定：

```bash
# 环境变量
export GONGFENG_BASE_URL=https://your-gongfeng.example.com/
```

单站点可写入配置文件：

```json
{
  "token": "your-token",
  "base_url": "https://your-gongfeng.example.com/"
}
```

一个人可能同时拥有多个工蜂站点。最简单的写法是把 `~/.gongfeng.json` 直接写成
站点数组，CLI 会根据 **当前工作目录所属 git 仓库的 remote host** 自动选用匹配的
站点，使用该站点的 `token` 与 `base_url`：

```json
[
  { "token": "token-a", "base_url": "https://gongfeng-a.example.com/" },
  { "token": "token-b", "base_url": "https://gongfeng-b.example.com/" }
]
```

`auth login --token <t> --base-url <url>` 也写成这种数组形式。
若还需要在同一个文件里写 `project_id`，改用带 `sites` 的对象写法（两者等价）：

```json
{
  "sites": [
    { "token": "token-a", "base_url": "https://gongfeng-a.example.com/" },
    { "token": "token-b", "base_url": "https://gongfeng-b.example.com/" }
  ],
  "project_id": "namespace/project"
}
```

匹配规则：取每个站点 `base_url` 的 host（忽略端口、大小写），与 `git remote -v`
中的 URL host 比较；SSH（`git@gongfeng-b.example.com:team/proj.git`）与
HTTPS（`https://gongfeng-b.example.com/team/proj.git`）均可识别。若当前项目仓库的
remote 指向 `gongfeng-b.example.com`，则自动用站点 b 的凭据连接。

规则说明：

- 只配了一个站点（或沿用旧的单对象格式）→ 直接使用，无需处于 git 仓库。
- 配了多个站点但当前目录不在 git 仓库、或 remote 未匹配到任何站点 → 明确报错，
  不会静默连到错误站点；此时可用 `--token`/`--base-url` 或环境变量强制指定。
- 显式指定 `--token`、`--base-url`、`GONGFENG_TOKEN`、`GONGFENG_BASE_URL` 时优先级
  最高，跳过自动选站（旧行为完全保留）。仅给 `--base-url` 而未给 token 时，会按
  host 选中对应站点并采用它的 token。
- `./.gongfeng.json`（项目级）中的 `sites` 优先于 `~/.gongfeng.json`（全局），可
  用于为某个项目覆盖同名 host 的站点凭据。
- 注意：`GONGFENG_TOKEN`（或 `--token`）属于显式覆盖。多站点场景下若 shell 里常驻
  该环境变量，会跳过自动选站并连到默认站点；建议此时不要全局导出它。

| 配置项 | 环境变量 | JSON 字段 | 默认值 |
|--------|----------|-----------|--------|
| Private Token | `GONGFENG_TOKEN` | `token` | — |
| 项目 ID | `GONGFENG_PROJECT_ID` | `project_id` | — |
| API 地址 | `GONGFENG_BASE_URL` | `base_url` | `https://git.code.tencent.com/` |
| 多站点列表 | — | 顶层数组 或 `sites` | — |

## 基本用法

```bash
# 查询项目列表
gongfeng project list

# 查看项目详情（支持 namespace/project 路径或数字 ID）
gongfeng project show namespace/myproject

# 查询 MR 列表
gongfeng mr list

# 创建 MR（同仓库内）
gongfeng mr create --source-branch feature/xxx --target-branch main --title "feat: 新功能"

# 创建跨 fork MR：源分支在你的 fork，合入上游主仓库
#   --project-id            = 源分支所在项目（你的 fork）
#   --target-project-id     = 目标项目 ID（要合入的上游仓库）
gongfeng --project-id me/repo mr create \
  --source-branch feature/xxx --target-branch main \
  --target-project-id 123456 --title "feat: 新功能"

# 合并 MR（参数为全局 id，非 iid）
gongfeng mr accept 42

# 查询分支列表
gongfeng branch list

# 查询提交列表
gongfeng commit list

# 查询缺陷列表
gongfeng issue list

# 创建缺陷
gongfeng issue create --title "Bug: 登录失败" --description "详情..."

# 查看所有命令参考（AI 自发现）
gongfeng --help
```

## 命令一览

以 `gongfeng --help` 实际输出为准，下表用于快速概览：

```
gongfeng
├── auth           login | session
├── project        list | owned | show | create | update | delete | search
│                  members | member-show | share | shares | unshare
│                  events | star | unstar | star-status | stars
│                  member-add | member-update | member-delete
├── mr             list | show | create | update | accept
│                  changes | commits | comments | download-files
│                  create-comment | subscription | subscribe | unsubscribe
├── commit         list | show | diff | refs | comments | create-comment
├── commit-status  list | create | result
├── branch         list | show | create | delete | protected-show
├── tag            list | show | create | delete
├── issue          list | my-list | show | create | update
│                  subscribe | unsubscribe | subscription
├── release        list | show | create | update | delete
├── review         invite | remove | mr-show | approve | reject | mr-reopen | mr-cancel
│                  commit-list | commit-show | commit-create | commit-update
│                  commit-approve | commit-reject | commit-reopen
│                  submit | commit-submit | commit-download | commit-invite | commit-remove
├── repo           tree | file | create-file | update-file | delete-file
│                  compare | raw | commit-blob | archive | compare-download
├── group          list | show | create | update | delete | members
│                  member-add | member-update | member-delete
├── namespace      list
├── label          list | create | update | delete
├── milestone      list | show | create | update | delete | issues
├── note           mr-list | mr-show | mr-create | mr-update
│                  issue-list | issue-show | issue-create | issue-update
│                  review-list | review-show | review-create | review-update
├── fork           create | link | unlink
├── user           list | show | me | watched
│                  ssh-keys | ssh-key-show | ssh-key-create | ssh-key-delete
│                  emails | email-show | email-create | email-delete
│                  find-by-email
├── watcher        list | status | watch | unwatch
├── webhook        list | show | create | update | delete
└── skill          init
```

`gongfeng --version` 打印版本号。

## 全局标志

| 标志 | 说明 |
|------|------|
| `--project-id <id>` | 项目 ID 或 `namespace/project` 路径（覆盖配置）。支持整数 ID 或字符串路径 |
| `--token <token>` | 工蜂 Private Token（覆盖配置） |
| `--base-url <url>` | 工蜂实例 URL（覆盖配置；`auth login` 时用于新增/更新对应站点；多站点时按 host 选站） |
| `--json` | 强制 JSON 输出（列表默认已是 JSON，详情默认 Markdown 更省 token） |
| `--pretty` | 输出带缩进的 JSON，仅供人类阅读；AI Agent 不应使用（浪费 token），隐含 `--json` |

## 帮助说明（面向 AI Agent）

`gongfeng --help` 输出紧凑参考卡，`<cmd> --help` 输出该命令的参数明细：

- `<arg>` 为位置参数；无方括号的 flag 必填，`[...]` 可选。
- `--x=<v>` 中 `<v>` 是取值提示：枚举值（如 `--state=<pending/success/error/failure>`）、取值格式（如 `--color=<#RRGGBB>`）或 flag 类型（`<int>`/`<string>`）。布尔 flag 不带值，出现即为 true。
- 枚举以 `（枚举：a/b/c）` 标记，全部可选值都写进帮助；取值格式以 `（取值：...）` 标记。取值依据为工蜂官方 SDK 文档。
- 全局标志只在参考卡首行 `Global:` 列出一次，子命令帮助不再重复。`gongfeng skill init` 生成的 SKILL.md 使用同一份参考卡。

## 配置文件

配置文件为 `~/.gongfeng.json`（全局）或 `./.gongfeng.json`（项目级），两者可共存，项目级优先。

单站点（旧格式，仍完全兼容）：

```json
{
  "token": "your-private-token",
  "project_id": "namespace/project",
  "base_url": "https://git.code.tencent.com/"
}
```

多站点（新格式，最简写法）：

```json
[
  { "token": "token-a", "base_url": "https://gongfeng-a.example.com/" },
  { "token": "token-b", "base_url": "https://gongfeng-b.example.com/" }
]
```

需要在同一文件写 `project_id` 时，用 `{"sites":[...], "project_id":"..."}` 对象写法。

## 输出格式

- **列表命令**：默认输出紧凑 JSON（无缩进），最小化 token 消耗
- **详情命令**：默认输出 Markdown 格式，加 `--json` 可切换为 JSON
- **人类阅读**：使用 `--pretty` 输出带缩进的 JSON

## AI Coding 工具集成

为 Cursor / Codex / Claude Code 等 AI Coding 工具一键生成 SKILL 指令文件：

```bash
gongfeng skill init
```

命令会扫描当前目录、交互式选择需要生成的工具，并在对应位置写入 `SKILL.md`，让 AI Agent 自动发现 gongfeng CLI 的使用规范。

## SDK

工蜂 Go SDK 已独立为单独的模块，可直接引入使用：

```bash
go get github.com/studyzy/gongfeng-sdk-go@latest
```

详见 [gongfeng-sdk-go](https://github.com/studyzy/gongfeng-sdk-go)。

## 开发

```bash
make build           # 构建
make install         # 安装到 $GOPATH/bin
make test            # 运行测试（含 -race 与覆盖率）
make coverage        # 生成 HTML 覆盖率报告
make lint            # gofmt-check + go vet + golangci-lint
make fmt             # gofmt -w + goimports -w
make ci              # 本地完整复现 GitHub CI 流程
make tidy            # go mod tidy
make release-check   # 校验 .goreleaser.yml
make release-snapshot # 本地快照构建（不发布），生成跨平台产物到 dist/
make clean           # 清理构建产物
```

CI 由 [`.github/workflows/ci.yml`](.github/workflows/ci.yml) 定义，包含 build / test / lint 三个并行 Job。

## 发布

推送 `v*` 形式的 tag 时，[`.github/workflows/release.yml`](.github/workflows/release.yml) 会自动通过 [GoReleaser](https://goreleaser.com) 构建并发布到 GitHub Releases，包含以下产物：

- `gongfeng_<version>_linux_x86_64.tar.gz`
- `gongfeng_<version>_macos_arm64.tar.gz`
- `gongfeng_<version>_windows_x86_64.zip`
- `checksums.txt`（SHA-256）

发布流程：

```bash
git tag v0.1.0
git push origin v0.1.0
```

构建配置见 [`.goreleaser.yml`](.goreleaser.yml)，本地试跑可执行 `make release-snapshot`。

## 许可证

Apache License 2.0
