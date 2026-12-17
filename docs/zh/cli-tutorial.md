# DeepRouter CLI 教程

deeprouter 把 Claude Code、Codex / ChatGPT 和 Antigravity CLI（`agy`，Gemini CLI 的官方继任者）接到 OpenAI、Anthropic 兼容的网关。默认网关是 `https://deeprouter.top`。它只改你选中的程序配置，API key 保存在本机 profile 里。

## 安装

macOS 和 Linux：

```sh
curl -fsSL https://deeprouter.top/install.sh | sh
```

二进制装到 `~/.local/bin/deeprouter`（可用 `PREFIX` 改目录）。

Windows（PowerShell）：

```powershell
irm https://deeprouter.top/install.ps1 | iex
```

cmd 里没有 `irm`，用：

```bat
powershell -ExecutionPolicy Bypass -c "irm https://deeprouter.top/install.ps1 | iex"
```

二进制装到 `%LOCALAPPDATA%\Programs\deeprouter`。不要在 Windows 上跑 `install.sh`。

`https://deeprouter.top` 上的安装脚本先从镜像下载，失败再回到 GitHub。GitHub 上的脚本相反：先试 GitHub，失败再试 `https://deeprouter.top`。第一个地址的每个文件等 45 秒，第二个地址等 120 秒。两条路都会校验同一处的 `checksums.txt`，并打印实际用的地址。GitHub 入口（公开仓库 `WiltFan/DeepRouter`；访问不便时请用上面的 `https://deeprouter.top` 镜像）：

```sh
curl -fsSL https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.sh | sh
```

```powershell
irm https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.ps1 | iex
```

`DEEPROUTER_DOWNLOAD_BASE` 指定先试哪个地址。镜像路径是 `releases/<版本或 latest>/<文件>`，不是 GitHub 的 `releases/download/`。

```sh
DEEPROUTER_DOWNLOAD_BASE=https://deeprouter.top curl -fsSL https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.sh | sh
```

```powershell
$env:DEEPROUTER_DOWNLOAD_BASE = 'https://deeprouter.top'
irm https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.ps1 | iex
```

镜像上的 `install.sh` / `install.ps1` 已经内置先用 `https://deeprouter.top`，一般不用再设这个变量。

有控制终端时，装完会直接进入交互配置。不想自动进入时设置 `DEEPROUTER_NO_SETUP=1`。

## 获取 API key

在 [deeprouter.top](https://deeprouter.top) 创建 API key。下面的命令只用占位符 `sk-your-key`。不要把真实 key 写进仓库、截图或会进进程列表的命令。脚本里用环境变量或 `--api-key-stdin`，不要用 `--api-key`（它会出现在进程列表里）。

```sh
export DEEPROUTER_API_KEY=sk-your-key
```

```powershell
$env:DEEPROUTER_API_KEY = 'sk-your-key'
```

## 配置

终端里不带参数运行 `deeprouter`，直接进入下面的程序配置向导，第一屏就是程序列表：`1) Codex / ChatGPT`、`2) Claude Code`、`3) Claude Desktop`、`4) Antigravity CLI`、`5) OpenCode`、`6) Pi Coding CLI`、`7) Grok Build`、`8) WorkBuddy`，最后是可选的 `9) 生图Skill`。直接回车只配置 Codex / ChatGPT，不装 Skill、不写生图配置；生图Skill 可以单选，也可以和程序一起选（如 `1,9`），见[在程序列表里安装并设置生图地址和令牌](#在程序列表里安装并设置生图地址和令牌)。界面默认是简体中文，`setup`、`test` 等命令的输出和报错也一样。只有 `LC_ALL`（为空时看 `LANG`）明确是英文（例如 `en_US.UTF-8`）时才用英文；`C`、`POSIX` 和空值仍是中文。`--lang zh` 或 `--lang en` 可以直接指定。标准输入不是终端时（`deeprouter </dev/null` 或管道），不显示菜单，向导打印 `请在终端中运行 deeprouter。` 和 `setup` 的用法，不写文件，退出码是 2。第一步选择程序。提示是 `程序 [1]:`，多选示例是 `1,2`。直接回车配置 Codex / ChatGPT。

然后选择平台。DeepRouter、WolfAI 和 LinkMesh 支持所有客户端，所以每一份列表里都有它们。官方接口只在选中的每个程序都能使用时出现。自定义网关地址始终在最后。只选 Codex / ChatGPT 时，列表是：

1. DeepRouter（默认，`https://deeprouter.top`）
2. WolfAI（`https://wolfai.top`）
3. LinkMesh（`https://www.linkmesh.org`）
4. OpenAI（`https://api.openai.com`）
5. xAI Grok（`https://api.x.ai`）
6. 自定义网关地址

只选 Claude Code 或 Claude Desktop 时，第 4 项是 Anthropic/Claude（`https://api.anthropic.com`），下一项就是自定义网关地址。只选 Antigravity CLI 时，第 4 项是 Google Gemini（`https://generativelanguage.googleapis.com`）。只选 Grok Build 时，第 4 项是 xAI Grok。选了多个程序时，官方接口必须对每一个都可用才会出现；三家网关仍然都在，自定义地址仍在最后。

直接回车选择 DeepRouter。`DEEPROUTER_PROVIDER=wolfai`（或 `openai`、`anthropic`、`gemini`、`xai`）会在该平台出现在列表里时把它标成默认项。OpenAI 和 xAI 写入 Codex / ChatGPT（`wire_api = "responses"`，`base_url` 带 `/v1`），Anthropic/Claude 写入 Claude Code 和 Claude Desktop（`ANTHROPIC_BASE_URL` 不带 `/v1`），Google Gemini 写入 Antigravity CLI（基址是源站，`agy` 自己补 `/v1beta`）。这些预设会先确认令牌，不获取模型列表，模型用客户端默认。已有的 Codex 模型行会保留。只有最后一项自定义地址才会接着问网关地址。

接着为每个程序问令牌。什么都不输入就回车时，打印 `令牌不能为空，请重新输入。` 再问一次。网关拒绝令牌（401、403，或返回内容说明密钥无效的 HTTP 400）时，打印网关给的原因，然后重新问。这次重新输入时按 Ctrl-D，退出码是 1，打印 `令牌被拒绝。没有写入配置。`。

模型列表的第 1 项，在 Codex / ChatGPT 已经有模型时是 `保留已有模型 gpt-5`，回车保留这一行。没有已有模型时，第 1 项是 `不指定模型（使用客户端默认）`，回车就选它。Claude Code、Claude Desktop 和 Antigravity CLI 的第 1 项仍是不指定模型。前两者会删掉以前写过的模型行；Antigravity CLI 不写模型条目，也不删它设置里已有的自定义模型。Grok Build 没有这一项：直接回车选择列表中最新的 Grok 模型。向导拉取模型列表后即可选择，也可以手动输入模型 id。手动输入只检查格式。以 `sk-` 开头（不区分大小写）或超过 64 个字符的输入会被拦截，可重输或输入 `0` 返回。

写入前会列出将要修改的文件，并说明修改前会留下备份，撤销请运行 `deeprouter restore`。然后直接写入，不再询问 `继续写入？[Y/n]`。`deeprouter setup` 同样不询问。按 Ctrl-D 在写入之前取消，退出码是 2。令牌已经被拒绝之后再按 Ctrl-D，退出码是 1。如需检查连通性，另行运行 `deeprouter test`。官方直连会先确认令牌。令牌被拒绝（401、403，或密钥无效的 HTTP 400）会重新询问令牌。连不上（没有响应或超时）时说明需要能访问官方接口的网络（从中国大陆通常是海外网络），并询问 `不检查令牌，继续写入配置？[y/N]`。回答否时提示检查网络或代理后重新运行，不提 `--skip-verify`。服务器有响应时不是网络问题，不会提示需要海外网络。

非交互用 `setup`。不带 `--apps` 时写该平台的默认程序，和向导直接回车一样。`--apps` 只写列出的程序。网关在写入之前会先确认令牌，拒绝时打印原因和 `没有写入配置。`，退出码是 1。官方预设会确认令牌，不提供模型列表。非交互连不上时需要 `--skip-verify`。令牌被拒绝仍然失败，包括 Gemini 和 xAI 的 HTTP 400。服务器有响应时不是网络问题。

```sh
deeprouter setup --provider wolfai
deeprouter setup --provider linkmesh --base-url https://example.com
deeprouter setup --provider openai
deeprouter setup --provider anthropic
deeprouter setup --provider gemini
deeprouter setup --provider xai --apps codex,grok
```

`--provider` 取 `deeprouter`、`wolfai`、`linkmesh`、`openai`、`anthropic`、`gemini` 或 `xai`。`--base-url` 只改地址，不改平台 id。环境变量 `DEEPROUTER_PROVIDER` 同样可选。`install.sh` / `install.ps1` 接受 `--provider`，并会把 `DEEPROUTER_PROVIDER` 传给后面的配置。官方预设会确认令牌，不获取模型列表。非交互连不上时需要 `--skip-verify`。不带 `--apps` 时，Anthropic/Claude 写 Claude Code 和 Claude Desktop（`ANTHROPIC_API_KEY`），Google Gemini 写 Antigravity CLI，其它平台写 Codex / ChatGPT。网关上的 Claude Code 仍写 `ANTHROPIC_AUTH_TOKEN`。

写入 Codex 的 `model_provider` 和 `[model_providers.<id>]`，以及 Grok Build 的 `[model.<id>]`，用的是所选平台的 id，例如 `model_provider = "wolfai"`。再次配置会删掉以前写过的 `deeprouter`、`wolfai`、`linkmesh`、`openai-api`、`anthropic`、`gemini`、`xai`、`custom` 段。`--provider openai` 写的是 `openai-api`，不会动 Codex 自带的 `[model_providers.openai]`。其它表不动。

每个平台的令牌不共用。向导会点名站点，例如 `请输入 WolfAI 的令牌（在 wolfai.top 创建），用于 Codex / ChatGPT：`。已经保存的 key 只在同一个平台上复用；`DEEPROUTER_API_KEY` 只属于 DeepRouter。LinkMesh 不是 new-api，不会请求 `/api/status`。

LinkMesh 是 sub2api。不带 key 探测时，`POST /v1/chat/completions`、`POST /v1/responses`、`POST /v1/messages` 和 `POST /v1beta/models/{model}:generateContent` 都是 401（路由存在）。`POST /v1/models/{model}:generateContent` 是 404，Gemini 不用这条路径。因此 Codex 的 `wire_api` 是 `responses`，`base_url` 是 `https://www.linkmesh.org/v1`；Claude Code 的 `ANTHROPIC_BASE_URL` 是 `https://www.linkmesh.org`（不带 `/v1`）。这五个程序都会写入。路由不存在的程序会被跳过并打印原因。

模型 id 以 `deeprouter models` 的结果为准；下面的 id 只是示例。省略模型标志或传 `default` 时，setup 不写模型，但 Grok Build 除外：没传 `--grok-model` 时自动写入列表中最新的 Grok 模型，未列出时退出码为 1，不写配置。`--grok-model default` 不会接受。Codex / ChatGPT 会保留已有的根表 `model` 行；其它程序会删掉以前写过的模型行。`setup` 通过拉取模型列表检查令牌，手动指定模型时只校验格式。只有明确指定的模型 id 会替换 Codex 的 `model` 行。

### WorkBuddy 模型

选择 WorkBuddy 后，向导按平台输入令牌、获取模型列表并选择模型；列表会隐藏 id 中包含 `image` 的图像模型。配置写入 `~/.workbuddy/models.json`（Windows：`%USERPROFILE%\.workbuddy\models.json`）。若 `~/.codebuddy/models.json` 已存在，也会合并更新该文件，同时保留其余模型和未知字段。URL 会补齐为完整的 `POST /v1/chat/completions`：网关源站会补 `/v1/chat/completions`，以 `/v1` 结尾的地址会补 `/chat/completions`，已带完整路径的地址不会重复拼接。保存后必须重启 WorkBuddy，再到模型选择器的 Custom 分组手动选择新模型；保存不等于切换模型。

### Claude Code

还没安装时：

```sh
curl -fsSL https://claude.ai/install.sh | bash
```

Windows：`irm https://claude.ai/install.ps1 | iex`。

```sh
deeprouter setup --apps claude-code --claude-model claude-sonnet-5-5
```

写入 `~/.claude/settings.json`（Windows：`%USERPROFILE%\.claude\settings.json`）。`ANTHROPIC_BASE_URL` 不带末尾 `/v1`。

### Codex / ChatGPT

Codex CLI 和 ChatGPT 桌面应用共用一份配置。还没安装 CLI 时：

```sh
npm install -g @openai/codex
```

```sh
deeprouter setup --apps codex --codex-model gpt-6.1-sol
```

写入 `~/.codex/config.toml`（`CODEX_HOME` 可改目录；Windows 默认 `%USERPROFILE%\.codex\config.toml`）。`base_url` 带 `/v1`，key 在 `experimental_bearer_token`。`wire_api` 默认 `responses`。表名是平台 id：默认 `[model_providers.deeprouter]`，`--provider wolfai` 则是 `[model_providers.wolfai]`，根上的 `model_provider` 写成同一个 id。配完后退出并重新打开 Codex / ChatGPT。

### OpenCode 和 Pi Coding CLI

在向导中选 `5` 或 `6`，选择 DeepRouter、WolfAI、LinkMesh 或自定义地址，再为每个程序选择协议和模型。可以从筛选后的网关目录选择，也可以直接输入模型 ID。命令行可用 `--opencode-key` 和 `--pi-key` 设置各自的令牌。

```sh
deeprouter setup --apps opencode,pi --provider wolfai \
  --opencode-protocol openai-responses --opencode-model YOUR_MODEL_ID \
  --pi-protocol anthropic-messages --pi-model YOUR_CLAUDE_MODEL_ID
```

两者都支持 `openai-completions`（网关默认）、`openai-responses`、`anthropic-messages` 和 `google-generative-ai`。使用自定义网关时传入 `--provider custom --base-url URL`。两种 OpenAI 协议的基址带 `/v1`。Anthropic 协议下 OpenCode 的基址带 `/v1`，Pi 的不带版本。Gemini 的基址带 `/v1beta`，输入的模型 ID 可以省略 `models/`。此映射依据官方客户端配置规范和项目已有的地址拆分，**本批次未验证 OpenCode 或 Pi 的真实调用**。[适配器、配置路径及重载方式](../../README.zh-CN.md#opencode-和-pi-coding-cli)

### Antigravity CLI（agy）

Antigravity CLI（`agy`）是 Gemini CLI 的官方继任者，旧的 `gemini` 程序 id、`--gemini-model` 和 `--gemini-key` 已移除（使用时会报错并指引改用下面的写法）。`agy` 用官方安装脚本安装，不再是 npm：

```sh
curl -fsSL https://antigravity.google/cli/install.sh | bash
```

Windows 请按 https://antigravity.google 的说明安装。

```sh
deeprouter setup --apps antigravity --antigravity-model gemini-2.5-pro
```

`--apps` 里也可以写别名 `agy`。`GEMINI_API_KEY` 和 `GOOGLE_GEMINI_BASE_URL` 写入 shell 启动文件（Windows 是用户环境变量）。基址是网关源站，例如 `https://deeprouter.top`，不带 `/v1`，`agy` 自己补 `/v1beta`。`~/.gemini/antigravity-cli/settings.json` 里会设置 `modelProvider = "gemini"`；选了模型时在 `customModelsConfig` 里加入该模型（`modelName` 为 `gemini-api://<模型名>`），没选时不写模型也不删已有的自定义模型。新开一个终端后再运行 `agy`。

## 测试连通性

```sh
deeprouter test
```

检查当前 profile 里配置过的程序：先 `GET /v1/models`，然后 Codex / ChatGPT 是 `POST /v1/responses`（`wire_api = "chat"` 时是 `POST /v1/chat/completions`），Claude Code 是 `POST /v1/messages`，Grok Build 是 `POST /v1/chat/completions`，Antigravity CLI 是 `POST /v1beta/models/{model}:generateContent`。打印 HTTP 状态、首字节时间和总时间。`--json` 输出 JSON。没选模型时，用同家族里能应答的对话模型测试，并标明 `（仅用于测试，未写入配置）`。网关列表里没有这个家族的模型时，这项显示为 `已跳过`，不算失败。

## 安装生图 Skill

生图 Skill 默认使用 OpenAI 兼容 Images（`POST /v1/images/generations` 和 `POST /v1/images/edits`），也可以为 Gemini 绘画模型选用 Gemini 原生协议（`POST /v1beta/models/{model}:generateContent`）。

```sh
deeprouter skill            # 终端里选择 1) 安装生图Skill
deeprouter skill install    # 不提问，装到 Codex 和 Claude Code
deeprouter skill install --apps claude-desktop,grok,antigravity
deeprouter skill install --apps workbuddy
```

默认只装 Codex 和 Claude Code，用户级目录：Codex 是 `~/.agents/skills/image-generate`（Codex CLI、IDE 插件和 ChatGPT 桌面版里的 Codex 都读这里），Claude Code 是 `~/.claude/skills/image-generate`（设置了 `CLAUDE_CONFIG_DIR` 时在它下面的 `skills`）。`--apps claude-code` 或 `--apps codex` 只装一个，`--project <目录>` 装到项目里。终端里的 `deeprouter skill` 只问装到哪些程序，然后直接装到当前用户的目录，不问安装范围，也不问 `安装？[Y/n]`；已有内容不同的文件夹仍会询问是否替换（默认不替换）。

可选的程序：

| `--apps` | 程序 | 用户级 | 项目级 |
| --- | --- | --- | --- |
| `claude-desktop` | Claude Desktop，只用于 Code 标签页的本地会话（不含 Chat、Cowork、SSH、云端会话） | `~/.claude/skills/...`（不受 `CLAUDE_CONFIG_DIR` 影响） | `<项目>/.claude/skills/...` |
| `grok` | Grok Build（`grok` 命令行 / TUI） | `~/.grok/skills/...`；同时选了 codex 时共用 `~/.agents/skills/...` | `<项目>/.grok/skills/...` |
| `antigravity`（别名 `agy`） | Antigravity CLI（`agy`），Gemini CLI 的继任者 | `~/.gemini/config/skills/...` | `<项目>/.gemini/config/skills/...` |
| `workbuddy` | WorkBuddy 桌面版，只装 Skill，不配置模型（本地加载未验） | `~/.workbuddy/skills/...` | `<项目>/.workbuddy/skills/...` |

几个程序读同一个文件夹时只写一次，输出里会说明共用。不支持 `chatgpt`。装好后：Claude Desktop 在 Code 标签页新开本地会话，输入 `/` 查看；Grok Build 用 `/skills` 或 `grok inspect`；Antigravity CLI 看不到时新开一个 `agy` 会话；WorkBuddy 重启应用或新开一个对话，在技能列表里查看。没有在这些客户端里实际测试过识别和运行。已有的同名文件夹内容不同时不会覆盖，需要加 `--force`。

1.0.5 及更早版本的文件夹叫 `deeprouter-image-api`，现在改名为 `image-generate`。旧文件夹没有改动过（和 deeprouter 装过的版本逐字节一致）时，安装会换成 `image-generate` 并删除旧文件夹；改动过、多了文件或是符号链接的旧文件夹会原样保留，不会删除（加 `--force` 也不会），也不会在旁边再装一份 `image-generate`，以免同一个 Skill 出现两次。这时输出会提示保留了哪个文件夹，请自行处理后重新安装。

Skill 文件内置在 deeprouter 里，安装不联网、不调用生图接口、不产生费用，也不写入令牌。之后真正生成图片时可能产生费用。内置的是 1.0.9 版：默认返回可能过期的结果链接，不自动下载；只有内联图片会直接保存。需要下载链接图片时加 `--download`；生成成功但下载失败时，仍会返回链接，并可用私密恢复文件通过 `recover` 只重试下载。详见 Skill 里的 `使用说明.md`。

### 在程序列表里安装并设置生图地址和令牌

运行 `deeprouter`，在程序列表里选 `9) 生图Skill`。单选时不走程序配置；和程序一起选（如 `1,9`）时先照常配置程序，再进入下面的步骤。生图的地址、令牌和模型单独保存，不会替换程序的令牌，也不需要先配置程序：

1. 为当前用户（所有项目）安装或更新 Skill，不问安装范围，也不问 `安装？[Y/n]`。装到同一列表里选的程序；只选 `9` 时问 `程序 [1,2]：`（直接回车装 Codex 和 Claude Code，3 到 8 是可选的 Claude Desktop、Grok Build、Antigravity CLI、OpenCode、Pi Coding CLI、WorkBuddy）。已有内容不同的文件夹仍会询问是否替换（默认不替换）。装到单个项目请用 `deeprouter skill install --project 目录`。
2. 选生图接口地址（`地址 [1]: `）：`1) DeepRouter https://deeprouter.top`（默认）、`2) WolfAI https://wolfai.top`、`3) LinkMesh https://www.linkmesh.org`、`4) 自定义网关地址`。官方接口（OpenAI、Anthropic、Gemini、xAI）不在这个列表里。自定义地址必须以 `https://` 开头，不能带用户名或密码、`?` 或 `#`；末尾的 `/v1` 或 `/v1beta` 会去掉，不会重复。选好后会显示令牌只会发送到哪个主机。
3. 输入令牌（不显示）。和程序配置一样：这个地址已有当前令牌时，提示里显示打码后的令牌，直接回车沿用；没有时直接回车会提示 `令牌不能为空，请重新输入。`。输入新令牌只保存给生图Skill。别的平台或别的自定义主机的令牌不会被沿用。
4. 选择协议和模型。输完令牌后，`deeprouter` 向选定的地址免费查询模型列表。DeepRouter 兼容网关使用 `GET /v1/models` 和 `Authorization: Bearer`。通过自定义 HTTPS 地址填写 Google 官方主机 `generativelanguage.googleapis.com` 时，使用 `GET /v1beta/models` 和 `x-goog-api-key`，只读取第一页。按 `0` 返回时，同一组地址和令牌会复用列表。
   - **OpenAI 兼容 Images** 是默认协议，保留原有的 Images 模型筛选。`gpt-image-2.6-flare` 若在列表中则排第一，且作为无可用列表和已保存模型时的兜底。
   - **Gemini 原生**通过 `POST /v1beta/models/{model}:generateContent` 生图和改图。可选择列表中的 Gemini 绘画模型，或手动输入 `gemini-nano-banana-2.1` 等 ID。目录别名需要同时有 `generateContent` 和图像输出证据。并非所有 Gemini 聊天模型都能生图。
   - 可见仅代表令牌能看到该模型。配置过程不检查模型权限或试生成。
5. 写入 `~/.deeprouter/image-skill.json`：权限 0600（目录 0700），只有你能读取，但没有加密。不改动 Codex、Claude Code 等程序的配置；保存不需要联网，不检查令牌、地址或模型，不产生费用。以后再进来可以重新设置；中途取消或保存失败时，原来的文件保持不变。

Skill 的脚本生成或改图时，按顺序选用一组地址和令牌，不混用：

1. 同时设置的 `DEEPROUTER_IMAGE_BASE_URL` 和 `DEEPROUTER_IMAGE_API_KEY`（只设置一个会报错）；
2. `~/.deeprouter/image-skill.json` 里的地址和令牌；
3. `DEEPROUTER_API_KEY` 加官方地址 `https://deeprouter.top`（或 `--host` 指定的官方入口）。

`--protocol` 可覆盖当前配置。旧配置默认使用 `openai-images`。`--model` 可覆盖所选协议保存的模型。Images 的兜底模型为 `gpt-image-2.6-flare`，Gemini 原生协议需要指定模型。DeepRouter 兼容网关使用 bearer，`generativelanguage.googleapis.com` 使用 `x-goog-api-key`。仅用 bearer 的鉴权，以及网关实际生图和改图，尚未在线验证。

下载结果图片时从不带令牌；`recover` 不读取令牌，也不读取这个配置文件。

## 升级

再执行一次上面的安装命令。它下载当前发布的二进制，并用 `checksums.txt` 校验。查看版本：

```sh
deeprouter version
```

固定某一个版本时，`DEEPROUTER_SETUP_VERSION` 不带前导 `v`（例如 `0.3.4`）。URL 里仍带 `v`。

## 常见问题

### Windows 校验和失败

PowerShell 5.1 在 0.3.3 之前会把 `checksums.txt` 读错，校验对不上。0.3.3 及以后已修复。请用上面的安装命令重装，不要沿用旧的 `install.ps1`。下载到的内容如果是网页或空文件，安装会失败并改试下一个地址，不会装一个对不上的二进制。只有 `checksums.txt` 返回 404（这一版没发布校验文件）才跳过校验。

### Codex 提示 disable_response_storage is ignored

当前 Codex 已删除 `disable_response_storage`，配置里留下这一行时会提示它被忽略。deeprouter 不写入这个键。从 0.3.5 起，再执行一次：

```sh
deeprouter setup --apps codex
```

会从根表和 `[model_providers.deeprouter]` 里自动删掉 `disable_response_storage`。其他表里的同名键保持不动。也可以手动打开 `~/.codex/config.toml`（Windows：`%USERPROFILE%\.codex\config.toml`），删掉根表和 `[model_providers.deeprouter]` 里的那一行。

### npm 很慢

系统里没有 npm 时，向导不问安装，也不问镜像，只说明如何安装 Node.js（自带 npm），配置仍然成功。有 npm 时，向导先问 `用 npm 安装缺少的命令行工具？`。回答是之后，如果 npmjs.org 短时间连不上，或语言 / 时区像中国大陆，会提到你可以自己执行：

```sh
npm config set registry https://registry.npmmirror.com
```

提问之前会先打印 `npm install -g ...`。然后问 `这一次安装使用 https://registry.npmmirror.com ？`。两个问题在任何环境都默认否（`[y/N]`）。两个都回答是才会执行 `npm install -g --registry https://registry.npmmirror.com ...`；镜像问题回答否时用默认的 npm 源。安装问题回答否或直接回车时什么都不装，也不再问镜像。程序不会替你改已保存的 npm 配置。`--install-clis` 不会出现这个提问。

### Codex 返回 400

`deeprouter test` 在 4xx 时会打印 `HTTP 400。网关返回：……`，冒号后面是网关的错误信息（key 已打码）。Codex 自己走 Responses API（`wire_api = "responses"`），测试打的也是 `POST /v1/responses`，所以测试里看到的 400 就是 Codex 会遇到的那一个。

先看那句错误。模型不对时运行 `deeprouter models`，再用网关列出的 gpt 对话模型重配：

```sh
deeprouter setup --apps codex --codex-model gpt-6.1-sol
```

或者不传 `--codex-model`，删掉模型行，让 Codex 用自己的默认模型。

当前 Codex 会拒绝 `wire_api = "chat"`，那是配置解析错误，不是这个 HTTP 400。不要把 `wire_api` 改成 `chat`。
