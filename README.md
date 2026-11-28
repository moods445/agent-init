一个一键初始化的命令 `agent-init`：在项目目录中生成 `AGENTS.md`、`todos/`、`docs/bugs/` 与占位 `README.md`。

# 功能
初始化一些必要的文件和目录。

## 初始化产物

串行执行，依次处理：

| 产物 | 说明 | 已存在时 |
| --- | --- | --- |
| `AGENTS.md` | 由模板生成，标题替换为项目名 | 跳过 |
| `todos/todo_v1.md` | 精简的任务清单与规则 | 跳过 |
| `docs/bugs/open.md` | 未完成缺陷列表（简述 + 详情链接） | 跳过 |
| `docs/bugs/closed.md` | 已完成缺陷列表（简述 + 详情链接） | 跳过 |
| `README.md` | 仅当缺失时生成占位内容 | 跳过（永不覆盖） |

- 项目名默认取目标目录名，可用 `--name` 覆盖。
- 不初始化 git、不修改 `.gitignore`、不安装依赖、不联网。

## 缺陷记录结构

```
docs/
└── bugs/
    ├── open.md     # 未完成缺陷列表
    ├── closed.md   # 已完成缺陷列表
    └── BUG-*.md    # 所有缺陷详情
```

缺陷记录全部位于 `docs/bugs/`，列表文件只有 `open.md`、`closed.md` 两个，列出的每条缺陷只写简述并指向详情：

```markdown
- [ ] BUG-001 登录失败 —— 详情：docs/bugs/BUG-001-登录失败.md
```

详情文件同样写入 `docs/bugs/`，包含现象、复现步骤、期望行为、修复方案与状态。修复完成后将条目从 `docs/bugs/open.md` 移到 `docs/bugs/closed.md`（改为 `[x]`）。

## AGENTS.md 模板

- 内置一份「精简通用版」模板（约 15–25 行），从既有项目规则提炼，包含：
  - 任务写入 `todos/todo_v1.md`，并及时同步进度；
  - 缺陷记录在 `docs/bugs/open.md`、`docs/bugs/closed.md`，列表中简述指向 `docs/bugs/` 详情；
  - 需要确认时使用 IDE 自带的提问方式；
  - 可并行的工作使用多个子代理执行；
  - 优先使用 codegraph MCP（存在 `.codegraph/` 时）；
  - 回复简洁，先回答再动手；
  - 不修改 `README.md`，详细文档写入 `docs/`。
- 标题使用 `{{PROJECT_NAME}}` 占位符替换。
- 模板解析优先级（从高到低）：
  1. `--template <path>` 指定的文件；
  2. `$XDG_CONFIG_HOME/agent-init/templates/AGENTS.md`（默认 `~/.config/agent-init/templates/AGENTS.md`）；
  3. 二进制内置模板。

## 命令接口

```
agent-init [dir] [flags]
```

| 参数 | 说明 |
| --- | --- |
| `[dir]` | 目标目录，默认当前目录；目录不存在则报错退出 |
| `--name <name>` | 项目名，默认取目标目录名 |
| `--template <path>` | 自定义 `AGENTS.md` 模板 |
| `--force` | 覆盖已生成的 `AGENTS.md` / `todos/` / `docs/bugs/`（`README.md` 始终不覆盖） |
| `--dry-run` | 仅打印将要执行的操作，不写文件 |
| `-h, --help` | 帮助 |
| `-v, --version` | 版本 |

- 无参数、无交互即可完成初始化（零配置）。
- 每一步输出 `created` / `skipped` 状态，末尾打印汇总。

## 行为规则

- **幂等**：重复执行不产生重复内容，已存在文件默认跳过。
- **串行**：所有步骤按固定顺序串行执行，无并发。
- **安全**：默认不覆盖任何已有文件；`README.md` 视为用户所有，任何情况下都不覆盖。
- **退出码**：成功 `0`；参数或 IO 错误 `1`。

## 项目结构

```
agent-init/
├── cmd/agent-init/main.go   # 入口、参数解析
├── internal/init/           # 初始化编排（串行）
├── internal/template/       # 模板加载与覆盖解析
├── templates/               # 内置模板（go:embed）
│   ├── AGENTS.md.tmpl
│   └── todo_v1.md
├── install.sh               # Linux / macOS 安装脚本
├── install.ps1              # Windows 安装脚本
├── go.mod
└── README.md
```

## 安装

### 一键安装（Linux / macOS）

```bash
curl -fsSL https://raw.githubusercontent.com/moods445/agent-init/main/install.sh | bash
```

- 自动识别系统与架构，优先下载最新 Release 二进制；无 Release 时回退到源码构建。
- 默认安装到 `~/.local/bin`，可用 `AGENT_INIT_INSTALL_DIR` 指定目录，`AGENT_INIT_VERSION` 指定版本。

### 一键安装（Windows）

```powershell
irm https://raw.githubusercontent.com/moods445/agent-init/main/install.ps1 | iex
```

- 自动识别 `amd64` / `arm64`，下载最新 Release 的 `agent-init_windows_<arch>.zip`。
- 默认安装到 `%USERPROFILE%\.local\bin`，可用 `AGENT_INIT_INSTALL_DIR` 指定目录，`AGENT_INIT_VERSION` 指定版本。
- 安装后按提示将目录加入 `PATH`，新开终端即可使用。

Release 产物：Linux / macOS 为 `.tar.gz`，Windows 为 `.zip`。

### 从源码构建

需要 Go 1.22+（使用 `go:embed` 内置模板）。

```bash
go build -o bin/agent-init ./cmd/agent-init
# 或
go install github.com/moods445/agent-init/cmd/agent-init@latest
```

## 使用

```bash
cd my-project
agent-init
```

```
created  AGENTS.md
created  todos/todo_v1.md
created  docs/bugs/open.md
created  docs/bugs/closed.md
skipped  README.md (exists)
done: 4 created, 1 skipped
```

## 非目标

- 不生成其他 Agent 格式（`CLAUDE.md`、`.cursor/rules` 等）。
- 不初始化 `.trae/`、`.vscode/`、`.editorconfig` 等 IDE 配置。
- 不从远程拉取模板。
