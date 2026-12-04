# AI Coding Guide for gongfeng-cli

## Project Overview

A Go CLI for the Tencent Gongfeng (腾讯工蜂) REST API v3, built **for AI agents, not humans**. Two design rules dominate every change:

1. **Output is token-minimal.** Lists emit compact JSON; details emit Markdown (YAML frontmatter + body); `--json` forces JSON; `--pretty` is human-only (implies `--json`) and must never be suggested to an agent.
2. **Help is the primary interface.** `gongfeng --help` renders a compact one-line-per-command reference card. It must let an agent construct a valid invocation without guessing: every value-taking flag shows what values it accepts, and every enum lists **all** of its values.

- **Module**: `github.com/studyzy/gongfeng-cli`
- **Go**: 1.24 (see `go.mod`)
- **Dependencies**: `spf13/cobra` + `spf13/pflag`, `studyzy/gongfeng-sdk-go` (v0.5.0), `gopkg.in/yaml.v3`. Keep this set minimal.
- **Official API docs** (the authority for enum values and parameter semantics): sibling checkout `../gongfeng-sdk-go/docs/api/*.md`. The same files ship inside the SDK module as `github.com/studyzy/gongfeng-sdk-go@v0.5.0/docs/api`. When docs and a help string disagree, the docs win; verify against a live instance before changing code behaviour.
- **SDK behaviour**: the SDK validates almost nothing — option strings are passed straight to the API. The help text is therefore the *only* place an agent can learn valid values.

## Architecture

```
cmd/gongfeng/main.go        entry point -> cmd.Execute()
internal/cmd/
  root.go                  rootCmd, 5 persistent (global) flags, PersistentPreRunE,
                           config/client init, output helpers, exit helpers
  help.go                  compact reference card + compact cobra usage template
  <group>.go               one file per command group (project.go, mr.go, issue.go, ...)
  extra.go                 supplementary commands added later; all wrapped in addedCommand()
  skill.go                 `skill init` writes SKILL.md for AI coding tools
  skill_template.md        embedded template with {{COMMAND_REFERENCE}}
  *_test.go                per-group tests + help_test.go + sdk_coverage_test.go
internal/config/
  config.go                ~/.gongfeng.json / ./.gongfeng.json parsing, single-site
                           and multi-site formats, Resolve() precedence
  git.go                   RemoteHosts() / hostOf() for auto site selection
internal/output/
  output.go                PrintJSON, PrintMarkdown, PrintError, SuccessResponse,
                           exit codes (auth 1 / not-found 2 / param 3 / API 4)
```

Request flow: `PersistentPreRunE` → `initClientAndConfig()` → `config.Resolve()` → `gongfeng.NewClient()`. Helpers in `root.go`: `useJSONOutput()`, `printDetail()`, `printSuccessResponse()`, `requireProjectID()`, `projectID()` (returns `int` or `"namespace/project"` string), `atoi()`, `exitWithParamError()`, `exitWithAPIError()`.

Commands that must **not** require credentials: `auth login`, the built-in `help` command, all `skill` subcommands, and `--version` — these are exempted directly in `PersistentPreRunE`. `auth session` still enters `initClientAndConfig()`, which special-cases it via `initSessionClient()` to build a client without preset credentials.

## Command conventions

- Each group is a parent `cobra.Command`; leaves declare `Use` / `Short` / `Long` / `Args` / `RunE`. Use `cobra.ExactArgs(n)` when the command takes positional arguments, and put **every** arg in `Use` (e.g. `"mr-show <mr_id> <note_id>"`). The reference card extracts all `<...>` from `Use`.
- **ID semantics**: `<*id>` placeholders are numeric **global ids**, not project-local `iid`. `<project_id>` accepts an int or a `namespace/project` path. `<sha>` / `<ref>` accept a commit hash, branch name, or tag. The `mr` group deliberately uses `<mr_global_id>`; `mr list --iid` filters by the project-local iid.
- **Global flags** are declared once on `rootCmd`: `--project-id`, `--token`, `--base-url`, `--json`, `--pretty`. `isGlobalFlag()` filters them out of per-command card lines. Never declare a local flag with one of these names — it shadows the persistent flag (this is why webhook's secret is `--secret-token`, not `--token`).
- **Required flags** are marked by `（必需）` in the flag Usage string (`isFlagRequired()`), not by cobra `MarkFlagRequired`. Validate in `RunE` with `exitWithParamError(message, hint)`.
- **Supplementary commands** are wrapped in `addedCommand(...)` (annotation `gongfeng-cli/added`); `sortCommandsForHelp()` keeps them after the group's original commands in both `--help` and the reference card. `groupPriority` in `help.go` orders groups (project, mr, branch, commit, issue, review first).
- Errors always go through `output.PrintError` with a stable error code plus a hint; never print raw Go errors to stdout. On fatal errors use the `os.Exit(output.ExitXxx)` helpers.
- Keep flags/options minimal: SDK option fields are set only when non-zero or `cmd.Flags().Changed(...)`.

## Help text conventions (most important)

Three surfaces are generated from the same command tree: `gongfeng --help` (reference card), `<cmd> --help` (compact cobra template), and the `SKILL.md` produced by `skill init`. A change to a Usage string affects all three.

**Markers in the flag Usage string** — parsed by `help.go`:

| Marker | Parsed by | Meaning |
| --- | --- | --- |
| `（枚举：a/b/c）` | `extractFlagHint()` | one-of enum; **must list every allowed value**, e.g. `（枚举：pending/success/error/failure）` |
| `（取值：...）` | `extractFlagHint()` | value format or multi-value combination, e.g. `（取值：0,10,20）`, `（取值：#RRGGBB）` |
| `（必需）` | `isFlagRequired()` | required flag |

Anything else in full-width parens is prose and is **ignored** by the renderer. Never put enum values in plain parens — they will disappear from the card. Never invent enum values: if the official docs do not list them (e.g. `--stage`, `release --type`), say so in the description (`官方文档未列可选值`) instead.

`formatFlag()` rendering rules:

- bool flags render bare: `[--all]`, `[--mute]` — no `<...>`, no Chinese parens.
- value flags always render `--flag=<...>`: enum values first, else the explicit `（取值：...）` hint, else the Go type (`<int>`, `<string>`, `<float64>`).
- required flags have no brackets (`--name=<string>`); optional flags are bracketed (`[--page=<int>]`).
- Enum separators: `/` for one-of; `,` only for genuinely multi-valued parameters. Keep value placeholders pure ASCII.

Other invariants:

- `buildGlobalLine()` generates `Global:` from `rootCmd.PersistentFlags()`. `Global notes:` and `Syntax:` follow it, explaining each global flag and the `<arg>` / `[...]` syntax. In **CLI help output** these are the only place global flags are documented — leaf help uses `compactUsageTemplate`, which omits the repeated `Global Flags:` block. (README documents them separately for humans.)
- `extractArgNames()` returns all positional args; do not regress it to first-only.
- Do not add styling (colors, ASCII art, tables, Markdown fences per group) to help output. Content first, tokens second.
- Defaults, ranges, and conditional requirements belong in the description text or `Long` (e.g. "默认 1", "1-100，默认 20", "行级评论必须同时提供 --path、--line、--line-type").
- `skill init` is interactive (TTY only); note this in its Short so agents do not call it non-interactively. It supports 10 tool directories (`.claude`, `.codebuddy`, `.cursor`, `.windsurf`, `.trae`, `.codex`, `.gemini`, `.cline`, `.roo`, `.augment`).

## Adding an SDK parameter or command

Checklist (skipping steps is what causes the help to drift):

1. Read `../gongfeng-sdk-go/docs/api/<resource>.md` for the parameter's allowed values.
2. Add the flag with a correct Usage marker. Enum → `（枚举：…）` with **all** values; format → `（取值：…）`; required → `（必需）`.
3. Wire it into the SDK options struct in `RunE` (`gongfeng.Ptr(...)`), and register the command.
4. Update `sdk_coverage_test.go`: `TestSDKOptionFieldsHaveCLIFlags` reflects over every SDK option struct (`sdkOptionTypes`) and fails when a field has no CLI flag. Add a request assertion to `TestNewParamsReachSDK` / `TestAddedCommandsReachSDK` (check query string or JSON body).
5. Add the expected rendered value to `TestReferenceCardEnumValues` in `help_test.go`.
6. If the command is supplementary, wrap it in `addedCommand(...)`.
7. Run `make ci` and re-read `gongfeng --help`.

## Config and auth

Precedence (see `config.Resolve()`): **CLI flags > env vars > `./.gongfeng.json` > `~/.gongfeng.json`**.

- Env: `GONGFENG_TOKEN`, `GONGFENG_BASE_URL`, `GONGFENG_PROJECT_ID`.
- Config formats: single object `{token, project_id, base_url}`; bare array of sites `[{token, base_url}, ...]`; object `{sites: [...], project_id}`. `auth login --base-url <url>` writes the bare-array form.
- Multi-site: `RemoteHosts()` reads `git remote -v`; `hostOf()` handles `https://`, `ssh://` and scp-style `git@host:path`. An explicit token (flag/env/legacy top-level field) skips auto-selection; an explicit `--base-url` alone selects the site by host and adopts its token.
- Multiple sites with no matching remote **must error** — never silently connect to the wrong site. Project-level `sites` override global ones for the same host.
- `SaveConfig()` writes with mode `0600`.

## Testing

- `cmd_test.go`: `setupTest(t)` builds an `httptest` server + `apiClient` and disables `PersistentPreRunE` auth; `executeCommand(args...)` runs the root command and captures stdout/stderr.
- `sdk_coverage_test.go`: `resetCommandFlags()` (shared flag variables leak between tests — always call it), `TestSDKOptionFieldsHaveCLIFlags`, `TestNewParamsReachSDK`, `TestAddedCommandsReachSDK`, `TestHelpKeepsExistingCommandsFirst`.
- `help_test.go`: reference-card assertions — enum values, all positional args, required/bool rendering, global flag completeness, compact subcommand help, SKILL.md content.
- `*_test.go` per group: assert the HTTP method, query/body, and output via the mock mux.
- Every new flag or command needs **both** a request-level test and a help-value test.
- `go test -race ./...`; CI additionally collects coverage.

## Build and verify

```bash
make build            # compile to ./gongfeng
make test             # go test -race -coverprofile=coverage.out -covermode=atomic ./...
make lint             # gofmt -l, goimports -l, go vet, golangci-lint
make fmt              # gofmt -w + goimports -w
make ci               # lint + test + build (local CI equivalent)
make coverage         # HTML coverage report
make tidy             # go mod tidy
make clean            # remove build artifacts
make release-check    # validate .goreleaser.yml
make release-snapshot # local cross-platform build
```

CI (`.github/workflows/ci.yml`) runs on push/PR to `main`: three parallel jobs — **Build** (`go build`), **Unit Test** (`go test -race` + coverage), **Lint** (gofmt, goimports, `go vet`, golangci-lint v2 via `.golangci.yml`). Releases are triggered by `v*` tags via GoReleaser.

## Rules and pitfalls

- **Never** reintroduce a local flag named `token`, `base-url`, `project-id`, `json`, or `pretty`: it shadows a persistent flag and is silently filtered from the card by `isGlobalFlag()`.
- **Do not** rename `--filepath` (repo `raw` / `commit-blob`) to `--file-path`: the raw/blob endpoints use the API parameter `filepath`, while file endpoints use `file_path`. They are distinct fields; the naming difference is intentional.
- **Do not** add `--pretty` to agent workflows or generated examples.
- `review invite` and `review commit-invite` require **at least one** of `--reviewer-id` / `--necessary-reviewer-id` (official docs). `review approve/reject` hard-code `reviewer_event`; the documented enum is `comment|approve|require_change|deny`.
- `webhook create` sends all six event booleans with their `false` defaults, overriding the API's `push_events=true` default; its `Long` says so.
- Do not hand-edit generated `SKILL.md` files in user projects — regenerate with `skill init`.
- Prefer the smallest correct diff. Match existing style: Chinese for user-facing descriptions and commit messages, English for error codes/hints.

## Files not to modify without understanding impact

- `internal/cmd/help.go` — drives all three help surfaces.
- `internal/cmd/root.go` — global flags, client init, auth exemptions.
- `internal/cmd/skill_template.md` — embedded verbatim into generated SKILL.md.
- `internal/config/config.go` — precedence and site-selection logic.
- `go.mod` — keep dependencies minimal.
