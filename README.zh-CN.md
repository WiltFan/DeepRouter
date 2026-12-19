[English](README.md) | **简体中文**

# deeprouter：一条命令配好 Claude Code 和 Codex

`deeprouter` 是开源的第三方 API 接入工具，支持 Claude Code 一键配置和 Codex 一键配置。运行 `deeprouter`，在向导里输入 `1,2` 同时选中两者，再选择兼容 OpenAI 和 Anthropic 接口的 API 中转站，按提示填写令牌即可。

支持的宿主：Codex（与 ChatGPT 桌面版共用配置）、Claude Code、Claude Desktop、Antigravity CLI（`agy`）、OpenCode CLI / Desktop、Pi Coding CLI、Grok Build 和 WorkBuddy。菜单还提供可选的生图 Skill，生图地址、令牌和模型可单独设置。

要用 DeepRouter（deeprouter.top）把 Claude Code、Codex、GPT 等接入同一个密钥：先到 [DeepRouter 官网](https://deeprouter.top/) 创建密钥（填你自己的），再按下文安装并运行 `deeprouter`，向导里选择 DeepRouter 即可。常见问题见 [FAQ](https://deeprouter.top/faq)。

![旧版终端演示（v0.3.8）：安装并配置 Codex / ChatGPT](docs/deeprouter-v0.3.8-zh.gif)

## 安装

> 注意：源码以公开仓库 `WiltFan/DeepRouter` 为准。若 GitHub 访问慢或被墙，仍可用下文的 `https://deeprouter.top` 镜像。

macOS 和 Linux：

```sh
curl -fsSL https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.sh | sh
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.ps1 | iex
```

cmd：

```bat
powershell -ExecutionPolicy Bypass -c "irm https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.ps1 | iex"
```

在 cmd 里执行 `curl ... | sh` 会报 `'sh' is not recognized`。Git Bash 和 MSYS 里的 `install.sh` 也会直接退出，并打印上面的 PowerShell 命令。Windows 不用 `/dev/tty`。

命令名是 `deeprouter`。macOS 和 Linux 的二进制装到 `~/.local/bin/deeprouter`。这个目录不在 `PATH` 上时，安装程序会打印 `export` 行，并把它写进 shell 启动文件（`~/.zshrc`、`~/.bashrc` 或 fish 配置）。加 `--no-path` 可以跳过这一步。Windows 的二进制装到 `%LOCALAPPDATA%\Programs\deeprouter\deeprouter.exe`，并把这个目录加进用户 PATH（注册表 `HKCU\Environment`，保留原来的值类型）。`DEEPROUTER_NO_PATH=1` 或 `-NoPath` 可以跳过。

以前的命令名是 `deeprouter-setup`。安装程序会删掉同目录里的旧二进制，并留下一个同名入口，转而执行 `deeprouter`：macOS 和 Linux 是 `deeprouter-setup` 脚本，Windows 是 `deeprouter-setup.cmd`。旧的 `%LOCALAPPDATA%\Programs\deeprouter-setup` 会从用户 PATH 里去掉。

安装成功后，如果当前进程有控制终端，会立刻用刚装好的绝对路径启动交互式配置。`install.sh` 从 `/dev/tty` 读输入，因为 `curl | sh` 的标准输入是安装脚本本身。`install.ps1` 在当前 Windows 控制台里启动同一个向导，标准输入没有被管道占住。没有控制终端时（CI、其他非交互会话）不启动，改为打印下一步要运行的绝对路径。设置 `DEEPROUTER_NO_SETUP=1` 同样跳过自动启动。这一次启动不依赖 `PATH` 是否已经刷新。

从仓库安装：

```sh
git clone https://github.com/WiltFan/DeepRouter.git
cd DeepRouter
sh install.sh
```

Windows 仓库里：

```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

`install.sh` 是 POSIX `sh`，只覆盖 macOS 和 Linux。`install.ps1` 是 Windows 安装程序。在仓库旁边时，两者都用 Go 1.22 或更新版本编译一个静态二进制。二进制里的版本号是 `git describe --tags`；没有标签时是 `dev`。从网上安装时，它们下载普通的发布二进制（不是压缩包），并用同一位置的 `checksums.txt` 校验。默认地址是 `https://github.com/WiltFan/DeepRouter/releases/latest/download/`。这一步失败、且仓库是 `WiltFan/DeepRouter` 时，会再试 `https://deeprouter.top/releases/latest/`。`DEEPROUTER_DOWNLOAD_BASE` 指定先试哪个地址。镜像地址的路径是 `releases/<版本或 latest>/<文件>`，不是 GitHub 的 `releases/download/`。这一步不调用 GitHub API。文件名是 `deeprouter-darwin-amd64`、`deeprouter-darwin-arm64`、`deeprouter-linux-amd64`、`deeprouter-linux-arm64`、`deeprouter-windows-amd64.exe`、`deeprouter-windows-arm64.exe`。`DEEPROUTER_SETUP_VERSION` 不带前导 `v`（例如 `0.1.1`）在 GitHub 上对应 `releases/download/v0.1.1/`，在镜像上对应 `releases/v0.1.1/`。Fork 之后设置 `DEEPROUTER_SETUP_REPO=owner/name`。Fork 不会自动改用 `deeprouter.top`，除非设置了 `DEEPROUTER_DOWNLOAD_BASE`。安装完成后没有运行时依赖。

## 中国大陆用户

`raw.githubusercontent.com` 和 GitHub Releases 在中国大陆经常很慢或打不开。网关 `https://deeprouter.top` 本身可以访问，也托管了安装脚本和发布文件。

macOS 和 Linux：

```sh
curl -fsSL https://deeprouter.top/install.sh | sh
```

Windows PowerShell：

```powershell
irm https://deeprouter.top/install.ps1 | iex
```

cmd：

```bat
powershell -ExecutionPolicy Bypass -c "irm https://deeprouter.top/install.ps1 | iex"
```

GitHub 上的安装脚本先访问 GitHub，失败后再试 `https://deeprouter.top`。镜像上的那一份脚本先访问镜像，失败后再回到 GitHub。`install.sh` 和 `install.ps1` 都给第一个地址的每个文件 45 秒，给第二个地址的每个文件 120 秒。两种都会打印实际用的是哪一个地址，并且仍然校验 `checksums.txt`。校验和对不上，或者下载到的是网页而不是文件，都算这个地址失败，接着试下一个。`install.ps1` 会先在当前会话里打开 TLS 1.2，因为旧版 Windows PowerShell 默认不提供。想强制先用镜像时：

```sh
curl -fsSL https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.sh | DEEPROUTER_DOWNLOAD_BASE=https://deeprouter.top sh
```

PowerShell：

```powershell
$env:DEEPROUTER_DOWNLOAD_BASE = 'https://deeprouter.top'
irm https://raw.githubusercontent.com/WiltFan/DeepRouter/main/install.ps1 | iex
```

镜像上的 `install.sh` / `install.ps1` 已经把默认地址写成 `https://deeprouter.top`，一般不用再设这个变量。固定版本时，环境变量里的版本号不带前导 `v`（如 `DEEPROUTER_SETUP_VERSION=0.3.28`），URL 里带 `v`（如 `/releases/v0.3.28/`）。

### 服务器要提供的路径

在能访问 GitHub 的机器上运行 `sh scripts/mirror-layout.sh --version vX.Y.Z`，用已发布的标签替换 `vX.Y.Z`，例如 `v0.3.28`。脚本只生成目录。

把 `dist-mirror/` 里面的内容上传到站点根目录，使 `dist-mirror/install.sh` 对应 `https://deeprouter.top/install.sh`。更新 `releases/latest/` 和 `releases/latest.txt` 时，保留已发布的版本目录。`latest/` 存放实际的文件副本。`latest.txt` 供运维核对当前版本，安装程序不读这个文件。

| URL | 内容 |
| --- | --- |
| `https://deeprouter.top/install.sh` | 安装脚本，默认先用镜像 |
| `https://deeprouter.top/install.ps1` | Windows 安装脚本，默认先用镜像 |
| `https://deeprouter.top/releases/latest.txt` | 当前版本标签（如 `v0.3.28`），独占一行，末尾有换行 |
| `https://deeprouter.top/releases/latest/<文件>` | 当前版本的发布文件副本 |
| `https://deeprouter.top/releases/v0.3.28/<文件>` | 版本目录示例，含 `checksums.txt` 和 6 个二进制 |

`<文件>` 是 `checksums.txt`、`deeprouter-darwin-amd64`、`deeprouter-darwin-arm64`、`deeprouter-linux-amd64`、`deeprouter-linux-arm64`、`deeprouter-windows-amd64.exe`、`deeprouter-windows-arm64.exe`。GitHub 上的对应地址为 `https://github.com/WiltFan/DeepRouter/releases/latest/download/<文件>`，固定版本的地址如 `https://github.com/WiltFan/DeepRouter/releases/download/v0.3.28/<文件>`。

换版本时重新跑 `scripts/mirror-layout.sh --version vX.Y.Z`，再上传。`--assets 目录` 可以改用已经下好的文件，不必当场访问 GitHub。

### npm 镜像

向导问「用 npm 安装缺少的命令行工具？」并得到肯定回答之后，如果 npmjs.org 连不上，或者语言 / 时区像中国大陆（例如 `TZ=Asia/Shanghai`、`LANG=zh_CN`），会说明可以自己执行：

```sh
npm config set registry https://registry.npmmirror.com
```

提问之前会先打印将要执行的 `npm install -g ...`。两个问题都默认否（`[y/N]`），包括语言或时区像中国大陆的时候。回答是之后，如果 npmjs.org 连不上，或者语言 / 时区像中国大陆，会接着问要不要只给这一次安装加上 `--registry https://registry.npmmirror.com`（`这一次安装使用 https://registry.npmmirror.com ？`）。两个问题都回答是，才会执行 `npm install -g --registry https://registry.npmmirror.com ...`。镜像问题回答 `n` 则用默认的 npm 源。安装问题回答 `n` 或直接回车则什么都不装，也不会再问镜像。程序不会擅自执行 `npm config set`，也不会改你的全局 npm 配置。

## 快速开始

```sh
deeprouter
```

在终端里不带参数运行，直接进入下面说的交互式程序配置，第一屏就是程序列表：

```text
DeepRouter
选择要配置的程序。直接回车只配置 Codex / ChatGPT。
多选示例：1,2（英文逗号、中文逗号、顿号或空格都可以分隔）
1) Codex / ChatGPT         Codex CLI 和 ChatGPT 桌面版共用 ~/.codex/config.toml
2) Claude Code             ~/.claude/settings.json
3) Claude Desktop          聊天、Cowork 和 Code 标签（configLibrary）
4) Antigravity CLI         ~/.gemini/antigravity-cli/settings.json
5) OpenCode CLI / Desktop  本地共用配置：~/.config/opencode/opencode.json(c)
6) Pi Coding CLI           ~/.pi/agent/
7) Grok Build              ~/.grok/config.toml
8) WorkBuddy               ~/.workbuddy/models.json
9) 生图Skill               可选：安装生图Skill，并设置它单独使用的生图地址、令牌
                           和模型
0) 退出
程序 [1]:
```

这个 80 列终端示例中的说明按显示宽度对齐，换行后保持缩进。第一屏选 `0) 退出` 会以退出码 0 结束，不写入任何文件。后续编号菜单中，`0) 返回` 会回到上一步并保留本次输入。返回后沿用同一地址和令牌时，会复用已获取的模型列表。

直接回车和以前一样只配置 Codex / ChatGPT，不安装 Skill、不写生图配置，也不获取绘画模型。`9` 是可选的[生图Skill](#生图地址和令牌)：只选它时不走程序配置；和程序一起选（如 `1,9`）时，先配置程序，再进入生图Skill。生图的地址、令牌和模型单独保存，不会替换程序的令牌，也不需要先配置程序。在列表处按 Ctrl-D 或 Ctrl-C 不写入任何文件。生图Skill 这一项仅出现在不带参数启动时的程序列表。`install.sh` 和 `install.ps1` 在有控制终端时会在装完后直接运行 `deeprouter`。程序只改你勾选的那些工具，其余文件不动。

界面默认是简体中文。只有语言环境明确是英文时才用英文：`LC_ALL`（为空时看 `LANG`）是 `en`、`en_US.UTF-8`、`en-GB` 这类值。`C`、`POSIX` 和空值仍是中文。`--lang en` 或 `DEEPROUTER_LANG=en` 选英文，`--lang zh` 或 `DEEPROUTER_LANG=zh` 选中文，不管语言环境是什么。`DEEPROUTER_LANG` 是别的值时忽略它。这条规则对所有命令都一样，包括 `setup`、`test` 和它们的报错，两个安装脚本也一样。

标准输入不是终端时（`deeprouter </dev/null`，或者管道），不显示菜单，向导也不会把输入当作回答。它打印 `请在终端中运行 deeprouter。`（英文是 `Run deeprouter in a terminal.`），并建议设置 `DEEPROUTER_API_KEY` 或使用 `deeprouter setup --api-key-stdin`。不发请求，不写文件，退出码是 2。

1. 先选择要配置的程序，可以多选。提示里有 `多选示例：1,2（英文逗号、中文逗号、顿号或空格都可以分隔）` 和 `程序 [1]:`（英文是 `Example: 1,2` 和 `Programs [1]:`）。直接回车只选 Codex / ChatGPT。分隔符可以是逗号、空格、全角逗号 `，`、顿号 `、` 或全角空格。Codex CLI 和 ChatGPT 桌面应用共用 `~/.codex/config.toml`，所以列表里只有一项。选出来的结果里一个可配置程序都没有时，会重新问。配置完成后（安装 Skill 时也一样），向导会分别报告所选客户端的 CLI 和桌面版检测结果，并在未检测到时提供官方安装方式。CLI 检测使用 `PATH` 和常用 bin 目录。
2. 再选择这些程序使用的平台。提示是 `平台 [1]:`（英文是 `Platform [1]:`）。DeepRouter（`https://deeprouter.top`）、WolfAI（`https://wolfai.top`）和 LinkMesh（`https://www.linkmesh.org`）始终列出，因为这三家支持所有客户端。官方接口只在每个选中的程序都能使用时才出现：OpenAI（`https://api.openai.com`）用于 Codex / ChatGPT、OpenCode、Pi 和 WorkBuddy，Anthropic/Claude（`https://api.anthropic.com`）用于 Claude Code、Claude Desktop、OpenCode 和 Pi，Google Gemini（`https://generativelanguage.googleapis.com`）用于 Antigravity CLI、OpenCode 和 Pi，xAI Grok（`https://api.x.ai`）用于 Codex / ChatGPT、OpenCode、Pi、Grok Build 和 WorkBuddy。同时选择 Codex 和 Claude 时，不显示官方预设。自定义网关地址始终在最后。直接回车选择 DeepRouter。`DEEPROUTER_PROVIDER=wolfai`（或 `linkmesh`、`openai`、`anthropic`、`gemini`、`xai`）会在该平台出现在列表里时把它标成默认项，否则回车仍是 DeepRouter。OpenAI 和 xAI 写入 Codex 时使用 `wire_api = "responses"`，`base_url` 带 `/v1`。Anthropic/Claude 的 `ANTHROPIC_BASE_URL` 是源站，不带 `/v1`。Google Gemini 的 `GOOGLE_GEMINI_BASE_URL` 是源站，CLI 自己补 `/v1beta`。官方预设向服务商的模型列表接口发送 GET 请求来确认令牌，但不展示返回的模型供选择。OpenCode、Pi 和 WorkBuddy 需要填写具体模型 ID。Codex 已有的模型行会保留，并说明保留的是哪一个。
3. 只有自定义平台才问网关地址。提示是 `网关地址（直接回车使用 https://deeprouter.top，或填写其他兼容接口）：`。任何兼容的接口地址都可以。格式不对会要求重填。首次获取模型列表失败且不是因为令牌被拒绝时，向导会再问一次地址（`网关地址（直接回车重试 …）：`）。OpenCode 和 Pi 则允许直接输入模型 ID。其它平台，包括官方直连，都跳过这一问，直接用该平台的地址。
4. **对每一个选中的程序单独**询问令牌和模型。提示会写明平台，例如 `请输入 WolfAI 的令牌（在 wolfai.top 创建），用于 Codex / ChatGPT：`（英文是 `Enter the WolfAI token (create one at wolfai.top) for Codex / ChatGPT: `）。自定义网关则写明地址：`请输入该网关的令牌（https://gateway.example.com），用于 Codex / ChatGPT：`。别的平台保存的令牌不会被拿来用。同一平台已有令牌时，会在方括号里显示，例如 `……，用于 Codex / ChatGPT [sk-****Mc04]：`，直接回车保留，并打印 `已保留（sk-****abcd，51 个字符）`。输入时每个字符回显一个 `*`。提交后打印 `已输入（sk-****abcd，51 个字符）`。后面的程序如果还没有自己的令牌，提示是 `Claude Code 令牌（直接回车沿用 sk-****Mc04）：`，回车沿用上一个程序刚确定的令牌，并打印 `已沿用（sk-****abcd，51 个字符）`。什么都不输入就回车时，打印 `令牌不能为空，请重新输入。`，再问一次。

   向导通过拉取模型列表检查网关令牌。向导和 `setup` 都不会逐个向模型发送 POST 请求，也不会给模型标注“已通过测试”。网关返回 401 或 403 时，会显示原因并请你重新输入令牌。匹配的模型按版本从新到旧排列，列表中的每一项都可以选择。

   ```text
   Codex / ChatGPT 模型（直接回车不指定模型，使用客户端默认）：
     1) 不指定模型（使用客户端默认）
     2) gpt-5.5
     3) gpt-5.4
   Codex / ChatGPT 模型 [1]:
   ```

   也可以输入列表里没有的模型 id，名字里不必带 `gpt` 或 `claude`。保存时只检查格式。不能输入空格、控制字符或 `yes`、`n` 等回答。为防止误粘令牌，以 `sk-` 开头（不区分大小写）或超过 64 个字符的输入会被拦截。可以重新输入，也可以输入 `0` 返回。

   使用网关时，Grok Build 必须指定模型。回车选择列表中最新的 Grok 模型，未列出时请手动输入 id。`deeprouter setup --apps grok` 省略 `--grok-model` 时选择最新的 Grok 模型，未列出时以退出码 1 结束。不能传 `default`。官方预设省略该参数时不写模型。

   OpenCode 和 Pi 的模型选择见下方专节。WorkBuddy 也会提示输入模型 ID。其余客户端使用官方预设时跳过模型选择。令牌被拒绝时会重新询问，包括 HTTP 401、403，以及服务商返回的密钥无效（Gemini 的 HTTP 400 `API_KEY_INVALID`、xAI 的 HTTP 400 incorrect API key）。`--skip-verify` 不能放过被拒绝的令牌。连不上（没有响应或超时）才会说明需要海外网络；服务器有响应时不是网络问题。使用网关时，若 Codex / ChatGPT 已经有模型，第 1 项是 `保留已有模型 gpt-5`，回车保留这一行。没有已有模型时，第 1 项是 `不指定模型（使用客户端默认）`。第 1 项、直接回车或输入 `default` 都不写新的模型。Codex / ChatGPT 会保留已有的根表 `model` 行；Claude Code、Claude Desktop 和 Antigravity CLI 的处理方式见下方模型标志说明。也可以直接输入列表里的 id。其它输入，例如 `n`、`yes` 或超出列表的序号，会打印 `这不是模型 id。请输入列表中的编号或 id，或直接回车。`（或 `模型 99 超出范围。……`），再问一次。对于允许使用默认模型的客户端，网关没有列出这个家族的模型时，回车不指定模型，也可以输入一个 id。图片、视频、音频、向量、语音和审核模型不会出现，包括 id 里含 image、nano-banana、dall-e、sora、veo、imagen、embedding、tts、whisper、audio、realtime、moderation、flare、sunburst 的项。网关如果在模型对象上给了类型或能力字段，以那个字段为准。某个家族被滤空时，退回这个家族滤前的列表。同一个令牌只拉一次模型列表。
5. 写入之前会列出将要修改的文件，并打印 `修改前会留下备份。撤销请运行：deeprouter restore`（英文是 `A backup is saved first. Undo with: deeprouter restore`）。然后直接写入，不再询问 `继续写入？[Y/n]`。`deeprouter setup` 同样先列出文件和这条撤销命令，不等待确认。终端向导不改 shell 启动文件，但 Antigravity CLI（`agy`）例外，因为它从环境变量读 key 和基址。macOS 上的图形界面本来也不会读 `~/.zshrc`。
6. 向导和 `setup` 保存配置后都不会自动检查连通性。如需检查连通性，请另行运行 `deeprouter test`。
7. 选中的 npm CLI 如果还没安装，向导会先找 `npm`。系统里没有 `npm` 时，不问用 npm 安装，也不问 npmmirror，只说明如何安装 Node.js（自带 npm，`https://nodejs.org/`），向导仍然以退出码 0 结束。有 `npm` 时，会先打印将要执行的 `npm install -g ...`，再问 `用 npm 安装缺少的命令行工具？[y/N]`（英文是 `Install missing CLIs with npm? [y/N]`）。任何环境都默认否，只有回答 `y` 才安装。回答是之后，如果 npmjs.org 可能较慢（语言或时区像中国大陆，或者 npmjs.org 连不上），会提到 `npm config set registry https://registry.npmmirror.com`，并问 `这一次安装使用 https://registry.npmmirror.com ？[y/N]`。镜像问题也默认否，并说明这不会改已保存的 npm 配置。程序不会执行 `npm config set`。

写入之前，在任何问题上按 Ctrl-D 都会取消，打印 `已取消配置，没有写入任何文件。`，退出码是 2。例外是令牌已经被拒绝之后，在重新输入令牌时按 Ctrl-D：退出码是 1，打印 `令牌被拒绝。没有写入配置。`，不再打印取消那一句。写入之前按 Ctrl-C 打印取消那一句，退出码是 130。在 npm 安装提示处按 Ctrl-C 会保留已经写入的文件。

脚本里用 `setup` 和标志：

```sh
export DEEPROUTER_API_KEY=sk-your-key
deeprouter setup
deeprouter setup --provider wolfai
deeprouter setup --provider linkmesh --base-url https://example.com
deeprouter setup --provider openai
deeprouter setup --provider anthropic
deeprouter setup --provider gemini
deeprouter setup --provider xai --apps codex,grok
deeprouter setup --apps codex,claude-code
deeprouter setup --apps grok --grok-model grok-4 --grok-key "$GROK_KEY"
deeprouter test
```

每个平台的令牌是分开的。在终端里运行 `setup` 而没有令牌时，会问一次并写明站点，例如 `请输入 WolfAI 的令牌（在 wolfai.top 创建）：`，英文是 `Enter the WolfAI token (create one at wolfai.top): `。别的平台保存的 key 不会拿来复用。`DEEPROUTER_API_KEY` 只代表 DeepRouter 的令牌。LinkMesh 是独立网关：配置时通过 `/v1/models` 检查令牌，不调用 new-api 的 `/api/status`。

LinkMesh（`https://www.linkmesh.org`）跑的是 sub2api，不是 new-api。不带 key 时，`POST /v1/chat/completions`、`POST /v1/responses`、`POST /v1/messages` 返回 401 `API_KEY_REQUIRED`，`POST /v1beta/models/{model}:generateContent` 返回 Gemini 格式的 401。`POST /v1/models/{model}:generateContent` 是 404，所以 Gemini 的基址是站点根，由 CLI 自己访问 `/v1beta`。Codex 写入 `wire_api = "responses"`，`base_url` 为 `https://www.linkmesh.org/v1`。Claude Code 和 Claude Desktop 使用不带 `/v1` 的 `https://www.linkmesh.org`。Grok Build 走 chat completions。这五个程序都会配置。某个程序对应的路由不存在时会跳过，并提示，例如 `LinkMesh does not expose POST /v1/messages, so Claude Code is skipped.`（中文向导是 `LinkMesh 不提供 POST /v1/messages，已跳过 Claude Code。`）。

不带 `--apps` 的 `setup` 写入该平台的默认程序：网关、OpenAI 和 xAI 是 Codex / ChatGPT，Anthropic 是 Claude Code 和 Claude Desktop，Google Gemini 是 Antigravity CLI。向导的程序问题在平台之前，直接回车始终只选 Codex / ChatGPT。`--apps` 只写列出的程序，`--claude-only` 写 Claude Code 和 Claude Desktop。`--claude-only` 和 `--codex-only` 不能和 `--apps` 一起用。`setup` 不改 shell 启动文件，Antigravity CLI 除外。没传某个程序的模型标志时不写模型，和传 `default` 一样。Codex / ChatGPT 这时会保留已有的根表 `model` 行；明确传入模型 id 才会替换它。结束提示只有在这次确实改了 shell 启动文件时，才会说它不读取启动文件。npm 全局命令已经装好但不在 `PATH` 里时，提示会说明怎样把目录加进 `PATH`，并给出完整路径。

`setup` 在写入 DeepRouter 这类网关之前先检查令牌：打印 `正在确认 <网关> 的令牌……`（英文是 `Checking the token at <gateway> ...`），然后拉取模型列表。官方预设 `openai`、`anthropic`、`gemini`、`xai` 会向官方模型接口发一次请求，不提供模型列表来挑选。OpenAI 和 xAI 使用 `Authorization: Bearer`。Gemini 使用 `x-goog-api-key`。Anthropic 使用 `x-api-key` 和 `anthropic-version`，不发送 `Authorization`。返回 200 表示令牌被接受。令牌被拒绝时会说明，不写任何文件，退出码是 1，并且不会打印令牌。这包括 HTTP 401、403，以及服务商返回的密钥无效，例如 Gemini 的 HTTP 400 `API_KEY_INVALID` 和 xAI 的 HTTP 400 incorrect API key。`--skip-verify` 不能放过被拒绝的令牌。连不上（没有响应或超时）时会说明官方接口需要能访问它们的网络（从中国大陆通常是海外网络）。服务器返回了其它 HTTP 状态时不是网络问题，不会出现这句提示。在终端里会询问是否继续写入；回答否时请检查网络或代理后重新运行，不会提到 `--skip-verify`。没有终端时退出码是 1，除非加了 `--skip-verify`。传了模型参数就按原样写入。Codex 已经有根表 `model` 行、又没传模型参数时，会说明保留这个已有模型。完全连不上网关时，会说明没能确认令牌，配置仍会写入，并提示网关可以访问后运行 `deeprouter test`。

## 命令

| 命令 | 作用 |
| --- | --- |
| `setup` | 为一个 profile 写入所选程序的配置 |
| `test` | 单独诊断连通性。检查 Codex 或需要选择测试模型时会请求 `GET /v1/models`。OpenCode 和 Pi 使用各自配置的协议。没有针对 WorkBuddy 的专门检查。Codex / ChatGPT 用 `POST /v1/responses`，Claude Code 和 Claude Desktop 用 `POST /v1/messages`，Grok Build 用 `POST /v1/chat/completions`，Antigravity CLI 用 `POST /v1beta/models/{model}:generateContent`（请求头 `x-goog-api-key`）。没有指定模型的程序，用该家族里能应答的对话模型测试，并标明 `（仅用于测试，未写入配置）`。这时不会用图片、视频、音频、向量、语音或审核 id；这类 id 被滤空才退回原列表。打印 HTTP 状态、首字节时间和总时间 |
| `models` | 列出网关上的模型 id |
| `switch` | 切换 profile，或改某一个程序的模型 |
| `profile list\|add\|use\|remove` | 管理具名 profile。一个 profile 保存一把 API key |
| `status` | 当前 profile、每个工具是否已接上、`claude` 和 `codex` 是否已安装（含版本） |
| `restore` | 从备份还原被改过的文件 |
| `uninstall` | 还原这些文件。`--purge` 同时删除 `~/.deeprouter` |
| `skill` / `skill install` | 把 DeepRouter 生图 Skill 安装到 Codex 和 Claude Code，也可选装到 Claude Desktop（Code 标签页）、Grok Build、Antigravity CLI、OpenCode、Pi 和 WorkBuddy。见[生图 Skill](#生图-skill) |
| `version` | 打印版本 |

`deeprouter <command> --help` 可以看标志。`test` 和 `models` 接受 `--json`。所有命令和向导都接受 `--lang zh` 或 `--lang en`。

退出码：`0` 成功。向导找不到 `npm` 时，打印如何安装 Node.js 之后仍然是 0。`1` 网关检查没通过、令牌被拒绝、官方接口连不上且没有 `--skip-verify`、写文件失败、向导撤销了写入、`setup --install-clis` 找不到 `npm`，或者令牌已经被拒绝之后在重新输入时按了 Ctrl-D。`2` 命令行不正确、写入之前取消了配置（按 Ctrl-D，但不包括令牌被拒绝后的重新输入），或者不在终端里启动向导。`130` 按了 Ctrl-C。

## 非交互标志

```sh
deeprouter setup \
  --base-url https://deeprouter.top \
  --apps claude-code,claude-desktop,codex,grok \
  --api-key "$DEEPROUTER_API_KEY" \
  --claude-model claude-sonnet-5-5 \
  --claude-desktop-model claude-opus-5-5 \
  --codex-model gpt-6.1-sol \
  --grok-model grok-4 \
  --claude-code-key "$CLAUDE_KEY" \
  --claude-desktop-key "$DESKTOP_KEY" \
  --codex-key "$CODEX_KEY" \
  --grok-key "$GROK_KEY"
```

| 标志 | 作用 |
| --- | --- |
| `--provider NAME` | `deeprouter`（默认，`https://deeprouter.top`）、`wolfai`（`https://wolfai.top`）、`linkmesh`（`https://www.linkmesh.org`）、`openai`（`https://api.openai.com`）、`anthropic`（`https://api.anthropic.com`）、`gemini`（`https://generativelanguage.googleapis.com`）或 `xai`（`https://api.x.ai`）。`DEEPROUTER_PROVIDER` 选的是同一组平台。`--base-url` 只覆盖地址，平台 id 不变。Codex 写入 `model_provider = "<id>"` 和 `[model_providers.<id>]`。Grok Build 写入 `[model.<id>]`。再次配置会删掉上一次的托管段（`deeprouter`、`wolfai`、`linkmesh`、`openai-api`、`anthropic`、`gemini`、`xai` 或 `custom`），其它表不动。`[model_providers.openai]` 不在这些段里。四个官方名称会确认令牌，不提供模型列表，并且只提供给协议匹配的客户端。`--skip-verify` 在这次检查连不上时仍然写入。令牌被拒绝时仍然不写入，包括服务商用 HTTP 400 表示密钥无效。`install.sh` 和 `install.ps1` 会把 `--provider` 和 `DEEPROUTER_PROVIDER` 传给后面的配置 |
| `--apps LIST` | `codex`、`claude-code`、`claude-desktop`、`antigravity`（别名 `agy`）、`opencode`、`pi`、`grok`、`workbuddy`，逗号或空格分隔。旧的 `gemini`（Gemini CLI）id 已移除，传入会报错并指引改用 `antigravity` |
| `--api-key` / `--api-key-stdin` / `DEEPROUTER_API_KEY` | 各程序共用的 key。某个程序没单独给 key 时用它 |
| `--claude-code-key`、`--claude-desktop-key`、`--codex-key`、`--grok-key`、`--antigravity-key` | 只写入对应程序。省略时用共用 key |
| `--workbuddy-model ID` | `setup --apps workbuddy` 必填。请指定具体模型 ID，不能传 `default`。与向导不同，`setup` 只配置 WorkBuddy 时不检查令牌 |
| `--claude-model`、`--claude-desktop-model`、`--codex-model`、`--grok-model`、`--antigravity-model` | 对应程序的模型 id。只校验格式。省略这个标志或传 `default` 时不写模型，但 `--grok-model` 除外：在网关上省略它会写入列表中最新的 Grok Build 模型，传 `default` 会被拒绝。Codex / ChatGPT 保留已有的根表 `model` 行，传入具体模型 id 才会替换它。除 Grok Build 外，其它程序会删掉以前写过的模型行，让程序用自己的默认模型：Claude Code 删掉 `ANTHROPIC_MODEL`。Antigravity CLI 不同：不写模型条目，也不删它设置里已有的 `customModelsConfig` 条目，`agy` 继续用自己的模型列表。Claude Desktop 删掉只有一项的 `inferenceModels`，并设置 `modelDiscoveryEnabled`；列了不止一个模型时保持不动。没传 `--claude-desktop-model` 时，`--claude-model` 也用于 Claude Desktop |
| `--no-shell` | 为旧脚本保留。`setup` 只在配置 Antigravity CLI 时改 shell 启动文件，`--no-shell` 也不会跳过，因为 `agy` 从环境变量读 `GEMINI_API_KEY` 和 `GOOGLE_GEMINI_BASE_URL` |
| `--claude-only` | 写 Claude Code 和 Claude Desktop，不写 Codex / ChatGPT。不能和 `--apps` 一起用 |
| `--codex-only` | 只写 Codex / ChatGPT |

`--api-key` 会出现在进程列表里。脚本里更适合用 `DEEPROUTER_API_KEY` 或 `--api-key-stdin`。

`switch` 只更新上次实际写入过的那些程序。一个只配过 Grok Build 的 profile，切换时不会改 Claude Code 或 Codex / ChatGPT。模型可以用 `--claude-model`、`--claude-desktop-model`、`--codex-model`、`--grok-model`、`--antigravity-model` 单独改。

## Profile

一个 profile 保存网关地址、API key 和可选的模型 id。名字自己定，不再有 official-key 分组。

```sh
deeprouter setup --api-key "$DEEPROUTER_API_KEY"
deeprouter profile add azure --label Azure --api-key "$AZURE_KEY"
deeprouter switch --profile azure
```

切换 profile 会重写上次配置过的那些文件。重复运行会就地替换，不会在 `~/.zshrc` 里追加第二段，也不会把同一个 key 写两遍。

## 每个程序写到哪里

下面的模型 id 以你确认过的网关列表为准。只有在向导里选了模型，或传了 `--*-model` 标志时才写模型这一行；默认不写。带 `/v1` 或不带都可以作为 `--base-url`：Claude 拿到的地址没有末尾 `/v1`（客户端自己请求 `/v1/messages`），Codex / ChatGPT 和 Grok Build 拿到的地址带 `/v1`。

### Claude Code 国内接入

在向导里选 `2`（Claude Code），选择本地网络能访问且支持 `POST /v1/messages` 的网关，输入该网关的令牌。使用 DeepRouter 时，可参考 [Claude Code 接入指南](https://deeprouter.top/claude-code)。保存后运行 `deeprouter test` 检查连通性。

#### `ANTHROPIC_BASE_URL` 配置

向导会去掉网关地址末尾的 `/v1`。例如，输入 `https://deeprouter.top/v1` 时，写入的是 `https://deeprouter.top`，因为 Claude Code 会自行追加 `/v1/messages`。

#### `settings.json` 配置

`~/.claude/settings.json`（Windows 是 `%USERPROFILE%\.claude\settings.json`）。其它键会保留。文件模式 `0600`。这里的环境变量优先于 shell。

```json
{
  "env": {
    "ANTHROPIC_BASE_URL": "https://deeprouter.top",
    "ANTHROPIC_AUTH_TOKEN": "sk-your-key",
    "ANTHROPIC_MODEL": "claude-sonnet-5-5"
  }
}
```

Claude Desktop 里的 Code 标签页不用这个文件接网关。

### OpenCode 和 Pi Coding CLI

在向导中选择 OpenCode 或 Pi，再选择网关、兼容的官方预设或自定义地址，分别为每个客户端选择协议和模型。网关目录会按文本模型和所选协议筛出建议项，即使目录不可用，也可以手动输入未列出的模型 ID。OpenAI 和 xAI 官方预设提供两种 OpenAI 协议，Anthropic 和 Gemini 官方预设各自提供原生协议。

首次非交互配置用 `--apps opencode,pi` 选择程序，用 `--opencode-model ID`、`--pi-model ID` 填原始模型 ID，用 `--opencode-protocol NAME`、`--pi-protocol NAME` 分别指定协议。网关默认使用 `openai-completions`，同一平台重复配置时保留已保存的协议。`switch` 和 `profile add` 也支持模型和协议参数。自定义地址使用 `--provider custom --base-url URL`。`--opencode-key`、`--pi-key` 默认使用 setup 的令牌。模型 ID 可含上游命名空间（如 `vendor/model`），无需加上此处配置的平台前缀。Gemini 模型 ID 开头的 `models/` 会移除，由适配器组装路径。

| 协议参数及 Pi `api` | OpenCode 原生包（`@opencode/ai/providers/` 下） | OpenCode `baseURL` | Pi `baseUrl` |
| --- | --- | --- | --- |
| `openai-completions`（默认） | `openai-compatible` | `/v1` | `/v1` |
| `openai-responses` | `openai-compatible/responses` | `/v1` | `/v1` |
| `anthropic-messages` | `anthropic-compatible` | `/v1` | 无版本后缀 |
| `google-generative-ai` | `google` | `/v1beta` | `/v1beta` |

基址按项目已有的 URL 拆分规则生成，保留网关路径前缀。Anthropic 协议下 OpenCode 补 `/messages`，Pi 补 `/v1/messages`。两者的 Gemini 适配器均要求基址包含版本。映射依据官方客户端配置规范。**本批次未验证 OpenCode 或 Pi 的真实调用。** 目录建议不代表协议兼容性。[OpenCode 平台包](https://opencode.ai/docs/providers/) · [Pi 模型配置规范](https://docs.pi.dev/latest/models-configuration)

- OpenCode CLI 和使用本地服务器的桌面版共用 `~/.config/opencode/opencode.json(c)`（Windows 为 `%USERPROFILE%\.config\opencode\opencode.json(c)`）。支持 `XDG_CONFIG_HOME`、`OPENCODE_CONFIG_DIR`、`OPENCODE_CONFIG`。同目录下两种文件同时存在时只编辑 `opencode.jsonc`。按已有格式合并 `providers` 或 `provider`，并选中 `平台 ID/模型 ID`。保留 JSONC 注释和尾随逗号，拒绝无效格式或重复键。请新开 CLI 会话，或重开使用本地服务器的桌面版。连接其他服务器的桌面版读取该服务器的配置。
- Pi 读取 `~/.pi/agent`（Windows 为 `%USERPROFILE%\.pi\agent`），支持 `PI_CODING_AGENT_DIR`。DeepRouter 合并 `models.json`，将令牌写入私有的 `auth.json`，在 `settings.json` 保存默认平台和模型。请新开会话以使用默认项，或用 `/model` 重读模型列表。[Pi 配置](https://docs.pi.dev/latest/configuration)

`Codex / ChatGPT` 是一个统一的连接入口，Codex CLI 和 ChatGPT 桌面应用中的 Codex 模式使用同一套 `codex` 配置。在部分当前版本的 ChatGPT 桌面客户端中，Work 模式也可能使用这套配置。兼容性尚未在所有客户端版本和模式下验证。

### Claude Desktop（Chat、Cowork 和 Code 标签）

Claude Desktop 是一个应用。里面的 Claude Code 是 Code 标签，不是另一个桌面程序。官方文档里，桌面应用的网关路由来自第三方推理配置，不读 `ANTHROPIC_BASE_URL`，也不读 `settings.json`。Chat、Cowork 和 Code 共用这份配置。网关字段会传进每一次 Code 会话，不能被 `~/.claude/settings.json` 覆盖。

没有托管配置时，应用把本地配置放在第三方应用数据目录下的 `configLibrary/`（[用户身份与本地数据](https://claude.com/docs/third-party/claude-desktop/data-storage)）：

| 平台 | 目录 |
| --- | --- |
| macOS | `~/Library/Application Support/Claude-3p/configLibrary/` |
| Windows | `%LOCALAPPDATA%\Claude-3p\configLibrary\` |
| Linux | `~/.config/Claude-3p/configLibrary/` |

Windows 使用和 macOS Claude-3p 相同的 `configLibrary` 布局（`_meta.json` 加上每份配置一个 `.json`）。目录放在 `%LOCALAPPDATA%\Claude-3p` 下，这是 Claude Desktop 第三方版保存数据的位置（1.5186.0 之前的版本用 `%APPDATA%\Claude-3p`，首次启动时会迁移过来）。`%LOCALAPPDATA%` 为空时退回 `%USERPROFILE%\AppData\Local\Claude-3p\configLibrary\`。只存在 MSIX 包里的副本时（`%LOCALAPPDATA%\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Local\Claude-3p`，Windows 10），使用那一份。Linux 按文档使用 `~/.config`，不用 `$XDG_CONFIG_HOME`。

`_meta.json` 记录当前启用的是哪一份配置，每一份配置是旁边的一个 `.json`。公开文档没有给出 `_meta.json` 的字段名。本工具使用应用内配置窗口实际写出的形状：`appliedId` 和 `entries`（`id`、`name`）。已经有一份被启用时，就地更新那份文件，不改选择。一份都没有时，创建名为 DeepRouter 的配置并选中它。其它已保存的配置仍留在列表里。API key 不会写进 `_meta.json`。

配置文件使用官方网关字段（[LLM gateway](https://claude.com/docs/third-party/claude-desktop/gateway)）：

```json
{
  "inferenceProvider": "gateway",
  "inferenceGatewayBaseUrl": "https://deeprouter.top",
  "inferenceGatewayApiKey": "sk-your-key",
  "inferenceCredentialKind": "static",
  "inferenceGatewayAuthScheme": "bearer",
  "inferenceModels": [{ "name": "claude-sonnet-5-5" }]
}
```

`inferenceGatewayBaseUrl` 没有末尾 `/v1`。应用内示例就是这个形状（`https://llm-gateway.example.corp`）。Code 自己请求 `POST /v1/messages`。`GET /v1/models` 是可选的。只有一个模型 id 时写入 `inferenceModels`，除非文件里已经列了不止一个模型。没有选模型时，删掉只有一项的 `inferenceModels`，并把 `modelDiscoveryEnabled` 设为 true，让应用自己列出网关的模型；列了不止一个模型时保持不动。发现功能只展示应用认得出来的 Claude 模型 id。

两个文件都是模式 `0600`。托管配置会盖过这个目录：macOS 配置描述文件、Windows 机器策略，或必须由 root 拥有的 Linux 文件 `/etc/claude-desktop/managed-settings.json`。本工具不写这些位置。一个错误的 `/etc` 文件会让本地设置失效，而且它必须属于 root。

设置 `inferenceProvider` 会让应用进入第三方模式。除非登录时已经选了 Claude.ai，应用会以这个模式打开。本工具不设置 `disableDeploymentModeChooser`，所以 Claude.ai 登录仍然可选。如果之前选过 Claude.ai，需要在打开 Developer Mode 之后走 Developer → Configure Third-Party Inference，或者跳过 Anthropic 登录，然后退出并重新打开应用。

### Codex API 中转

在向导的程序列表里直接回车，默认只配置 Codex / ChatGPT。选择支持 `POST /v1/responses` 的网关，再按提示输入令牌。使用 DeepRouter 时，可参考 [Codex 接入指南](https://deeprouter.top/codex)。

#### ChatGPT 桌面版接入

Codex CLI 和 ChatGPT 桌面应用共用 `~/.codex/config.toml`。`CODEX_HOME` 可以改这个目录。Windows 默认是 `%USERPROFILE%\.codex\config.toml`。应用里：Settings → Configuration → Open config.toml。列表里只有 Codex / ChatGPT 一项，写一次就同时生效。IDE 扩展也读这个文件。

#### `config.toml` 配置

以 DeepRouter 为例，向导会将带 `/v1` 的网关地址写入 `base_url`，并将 `wire_api` 设为 `responses`：

```toml
model = "gpt-6.1-sol"
model_provider = "deeprouter"

[model_providers.deeprouter]
name = "Officially"
base_url = "https://deeprouter.top/v1"
experimental_bearer_token = "sk-your-key"
wire_api = "responses"
requires_openai_auth = false
```

`model` 和 `model_provider` 留在第一个 `[table]` 之前的根表里，Codex 从那里读。注释和无关的表会保留。文件模式 `0600`。

id 跟着平台走。`--provider wolfai` 写入 `model_provider = "wolfai"` 和 `[model_providers.wolfai]`，`base_url` 是 `https://wolfai.top/v1`。LinkMesh 用 `linkmesh` 和 `https://www.linkmesh.org/v1`。`--provider openai` 写入 `model_provider = "openai-api"` 和 `[model_providers.openai-api]`，`base_url` 是 `https://api.openai.com/v1`，`wire_api` 是 `responses`。段名用 `openai-api`，是为了留下 Codex 里已经有的 `[model_providers.openai]`。`--provider xai` 用 `xai` 和 `https://api.x.ai/v1`，同样是 `responses`，因为 xAI 提供 `POST /v1/responses`，而现在的 Codex 不接受 `wire_api = "chat"`。向导里的自定义地址用 `custom`。下次配置会删掉上一个托管段，不会动 `[model_providers.openai]` 或其它表。

Codex 已移除 `disable_response_storage`（请求不再被存储）。本工具不写这个键。下次配置 Codex / ChatGPT 时，会从根表和当前托管的 provider 段里删掉它。其他表里的同名键保持不动。

key 放在 `experimental_bearer_token` 上，应用服务器和从图形界面启动的进程直接读 `config.toml`，不需要环境变量。这里不写 `env_key`：一旦写了，Codex 会在看 bearer token 之前返回 `Missing environment variable: DEEPROUTER_API_KEY`。

`~/.codex/auth.json`（或系统钥匙串，当 `cli_auth_credentials_store` 是 `keyring` 或 `auto`）是 ChatGPT / OpenAI API key 的登录缓存，不是自定义 provider 的凭据。本工具不把网关 key 写进去。

当前 Codex / ChatGPT 走 Responses API，所以 `wire_api` 默认是 `responses`。当前 Codex 只接受 `responses`，会拒绝 `wire_api = "chat"`，所以本工具不会写入它：`--codex-wire-api chat` 以退出码 1 结束，所有文件保持原样。向导不会询问接口协议。`deeprouter test` 检查当前配置里保存的那些程序。

### Grok Build

xAI 的编程 CLI，命令是 `grok`。用户配置是 `~/.grok/config.toml`（`$GROK_HOME/config.toml`；Windows 是 `%USERPROFILE%\.grok\config.toml`）。文档：[Settings](https://docs.x.ai/build/settings)、[Settings reference](https://docs.x.ai/build/settings/reference)、[Overview](https://docs.x.ai/build/overview)。

自定义模型是一个 `[model.<id>]` 表。`base_url` 是 OpenAI 风格，包含 `/v1`。`api_backend` 可以是 `chat_completions`、`responses` 或 `messages`。本工具写成 `chat_completions`，因为连通性测试和网关约定使用 `POST /v1/chat/completions`。

```toml
[models]
default = "deeprouter"

[model.deeprouter]
model = "grok-4"
base_url = "https://deeprouter.top/v1"
name = "Officially"
api_key = "sk-your-key"
api_backend = "chat_completions"
```

凭据顺序是 `api_key` > `env_key` > 已登录会话 > `XAI_API_KEY`。文档更建议用 `env_key`，避免把 key 写进文件。本工具仍然把 `api_key` 写进这个文件，并删掉托管的 `[model.<id>]` 里的 `env_key`，这样从 Dock 或没有 shell 环境的方式启动时也能读到 key。文件模式 `0600`。段落 id 就是平台 id（默认 `deeprouter`，除非 `--provider` 或 `DEEPROUTER_PROVIDER` 指定了别的）。换模型只改 `model` 字段。其它 `[model.*]`、`[mcp_servers.*]`、注释，以及 `[models].web_search` 会保留。`--provider wolfai` 写成 `default = "wolfai"` 和 `[model.wolfai]`，并删掉上一个托管段。

项目里的 `.grok/config.toml` 只贡献 MCP、插件和权限规则，完整的用户配置只从 `~/.grok/config.toml` 读。本工具不写项目文件，也不写 `managed_config.toml`、`requirements.toml` 或 MDM。那些层的优先级更高，会盖过用户文件。

`GROK_MODELS_BASE_URL` 配合 `XAI_API_KEY` 也可以做环境变量方式的模型发现。图形界面或非 shell 启动看不到 shell 环境，所以不用它作为写入方式。改完配置后新开一个 Grok Build 会话，它才会重新读 `config.toml`。

### WorkBuddy 接入

向导把自定义模型写入 `~/.workbuddy/models.json`（Windows：`%USERPROFILE%\.workbuddy\models.json`）。如果 `~/.codebuddy/models.json` 已存在，也会同步更新该目录。已有模型和未知字段会保留。模型 URL 会规范为完整的 `POST /v1/chat/completions` 地址：可填写网关源站、以 `/v1` 结尾的基址或完整接口路径，尾部斜杠会自动处理。保存后重启 WorkBuddy，并在 Custom 分组中手动选择新模型；保存配置不会自动切换当前选择。

### Gemini CLI 配置：迁移到 Antigravity CLI（agy）

如需接入 [Gemini API](https://deeprouter.top/gemini)，请在程序列表中选 `4`（Antigravity CLI）。向导配置的是 `agy`，不再配置旧版 Gemini CLI。

Antigravity CLI（`agy`）是 Gemini CLI 的官方继任者。旧的 `gemini` / `gemini-cli` 程序 id、`--gemini-model` 和 `--gemini-key` 已移除，使用时会报错并指引改用 `antigravity`（别名 `agy`）、`--antigravity-model` 和 `--antigravity-key`。`--provider gemini` 预设（Google 官方接口）和 Gemini 模型名不受影响。

`agy` 走 Gemini 的 `generateContent` 接口：把 `GOOGLE_GEMINI_BASE_URL` 当作网关根地址，自己再拼接 `/v1beta/models/{model}:generateContent`。这里写入的基址就是网关源站，例如 `https://deeprouter.top`，不带 `/v1`，也不带 `/v1beta`。鉴权用 `GEMINI_API_KEY`（请求头 `x-goog-api-key`）。

这两个变量写进和其它环境变量同一处：macOS 和 Linux 是 shell 启动文件里的标记段，Windows 是用户环境 `HKCU\Environment`。`restore` 和 `uninstall` 会把它们恢复成第一次写入之前的值。`--apps antigravity`（或 `agy`）也会写这两个变量。`--no-shell` 不会跳过它们。

用户设置在 `~/.gemini/antigravity-cli/settings.json`（Windows 是 `%USERPROFILE%\.gemini\antigravity-cli\settings.json`）。`agy` 启动时会重写这个文件并保留不认识的键，本工具只做合并，不覆盖文件里的其它内容：

- `modelProvider` 设为 `"gemini"`，让 `agy` 用 Gemini 原生协议和上面的环境变量。
- 选了模型时，在 `customModelsConfig.customModels.<模型>` 下登记：`modelName` 为 `gemini-api://<模型>`（短形式，不含网关地址），`label` 为 `DeepRouter <模型>`，`toolFormatterType` 为 `TOOL_FORMATTER_TYPE_NONE`。你自己加在这一项里的键会保留。交互列表第 1 项、回车、省略 `--antigravity-model`，或 `--antigravity-model default` 不写模型条目，也不删任何东西：其它自定义模型保持不变，`agy` 通过同一个 key 和基址继续用自己的模型列表。

还没安装时，向导和 `setup` 会提示官方安装命令 `curl -fsSL https://antigravity.google/cli/install.sh | bash`（Windows 上指向 https://antigravity.google）。配置仍会写上。装好后请新开一个 `agy` 会话。

### Shell 启动文件

在 macOS 和 Linux 上，只有配置 Antigravity CLI 时才会在 `~/.zshrc`、`~/.bashrc` 或 `~/.config/fish/config.fish` 里写一段带标记的导出，因为 `agy` 从环境变量读 `GEMINI_API_KEY` 和 `GOOGLE_GEMINI_BASE_URL`。已经打开的终端可以 `source` 它。向导和 `setup` 不给 Claude Code 或 Codex / ChatGPT 写这段，它们读自己的配置文件。旧版本写进这一段的变量会保留，直到 `restore`。Windows 上不改 `.zshrc` 或 PowerShell profile。同一组变量写到当前用户的环境变量（注册表 `HKCU\Environment`，效果和 `setx` 一样，但没有 1024 字符截断）。新开的进程才会继承它们。`restore` 和 `uninstall` 会把这些变量恢复成第一次写入之前的值。传 `--rc-file` 时，Windows 也改为改那个启动文件，不写用户环境变量。Claude Code、Codex / ChatGPT、Claude Desktop 和 Grok Build 不依赖这段导出。

```sh
# >>> deeprouter-setup >>>
export GOOGLE_GEMINI_BASE_URL="https://deeprouter.top"
export GEMINI_API_KEY="sk-your-key"
# <<< deeprouter-setup <<<
```

再次运行会替换这一段，不会再追加一份。

## 接不上这个网关的情况

登录 Claude.ai 的普通聊天不走自定义网关。Slack 里的 Claude Code，以及 Claude Code 云会话，都不属于网关部署：云会话里的网关变量不会生效。桌面网关配置生效时，Remote Control 不可用。这些界面继续使用 Anthropic。

托管策略优先于本地文件：Claude Desktop 的 MDM / `/etc/claude-desktop/managed-settings.json`，以及 Grok Build 的 `managed_config.toml`、`requirements.toml` 和 MDM。本工具不写这些位置。

## 生图 Skill

`deeprouter skill` 把 DeepRouter 生图 Skill（`image-generate`，版本 1.0.12）装到 Skill 目录：默认是 Codex 和 Claude Code，也可以选装 Claude Desktop（Code 标签页的本地会话）、Grok Build、Antigravity CLI、OpenCode、Pi 和 WorkBuddy。这个 Skill 默认使用 OpenAI 兼容 Images（`POST /v1/images/generations` 和 `POST /v1/images/edits`），也可以为 Gemini 绘画模型选用 Gemini 原生协议（`POST /v1beta/models/{model}:generateContent`）。

```sh
deeprouter skill                                  # 终端里显示菜单：1) 安装生图Skill
deeprouter skill install                          # 装 Codex 和 Claude Code，用户级
deeprouter skill install --apps claude-code       # 只装 Claude Code
deeprouter skill install --apps codex --project ~/work/app
deeprouter skill install --apps opencode,pi
deeprouter skill install --force                  # 替换内容不同的文件夹
```

在终端里，`deeprouter skill` 显示一个菜单，第一项是 `安装生图Skill`（英文界面是 `Install image Skill`）。先选程序（`1) Codex`、`2) Claude Code`、`3) Claude Desktop`、`4) Grok Build`、`5) Antigravity CLI`、`6) OpenCode`、`7) Pi Coding CLI`、`8) WorkBuddy`；直接回车和以前一样是 `1,2`，即 Codex 和 Claude Code；`1,2`、空格、中文逗号、顿号都可以分隔），然后为当前用户（所有项目）安装，并列出写入的具体文件夹。不再询问安装范围，也不再询问 `安装？[Y/n]`；装到单个项目请用 `deeprouter skill install --project 目录`。已有内容不同的文件夹仍会询问（`[y/N]`，直接回车保留不动）。标准输入不是终端时，只提示 `skill install` 命令，不写入任何文件，退出码是 2。

| 参数 | 作用 |
| --- | --- |
| `--apps LIST` | `codex`、`claude-code`、`claude-desktop`、`grok`、`antigravity`（别名 `agy`）、`opencode`、`pi`、`workbuddy` 中的任意几个，用逗号或空格分隔。旧的 `gemini` id 已移除。默认只装 `claude-code,codex`。其他值（包括 `chatgpt`）会被拒绝，退出码是 2 |
| `--project DIR` | 装到下表的项目目录，而不是用户级目录。`DIR` 必须是已存在的目录，否则不写入任何文件，退出码是 2。不传 `--project` 时是用户级安装；不会悄悄使用当前目录 |
| `--force` | 已有的 `image-generate` 文件夹和内置 Skill 不同时，替换它 |

安装位置：

| `--apps` | 程序 | 用户级 | 传入 `--project DIR` 时 | 默认 |
| --- | --- | --- | --- | --- |
| `codex` | Codex CLI、IDE 插件和 ChatGPT 桌面版里的 Codex | `~/.agents/skills/image-generate` | `DIR/.agents/skills/image-generate` | 是 |
| `claude-code` | Claude Code 命令行 | `~/.claude/skills/image-generate`；设置了 `CLAUDE_CONFIG_DIR` 时是 `$CLAUDE_CONFIG_DIR/skills/image-generate` | `DIR/.claude/skills/image-generate` | 是 |
| `claude-desktop` | Claude Desktop，只用于 Code 标签页的本地会话 | `~/.claude/skills/image-generate`（不受 `CLAUDE_CONFIG_DIR` 影响） | `DIR/.claude/skills/image-generate` | 否 |
| `grok` | Grok Build（`grok` 命令行 / TUI） | `~/.grok/skills/image-generate`；同时选了 `codex` 时改用共用的 `~/.agents/skills/image-generate` | `DIR/.grok/skills/image-generate` | 否 |
| `antigravity`（别名 `agy`） | Antigravity CLI（`agy`），Gemini CLI 的继任者 | `~/.gemini/config/skills/image-generate` | `DIR/.gemini/config/skills/image-generate` | 否 |
| `opencode` | OpenCode 本地 Skill | `~/.config/opencode/skills/image-generate`（支持 `XDG_CONFIG_HOME`、`OPENCODE_CONFIG_DIR`） | `DIR/.opencode/skills/image-generate` | 否 |
| `pi` | Pi Coding CLI | `~/.pi/agent/skills/image-generate`（支持 `PI_CODING_AGENT_DIR`） | `DIR/.pi/skills/image-generate`（需信任项目） | 否 |
| `workbuddy` | WorkBuddy 桌面版（本地加载未验） | `~/.workbuddy/skills/image-generate` | `DIR/.workbuddy/skills/image-generate` | 否 |

OpenCode 也读取用户和项目的 `.agents/skills`、`.claude/skills`。Pi 也读取用户和项目的 `.agents/skills`，且不跟随 XDG。安装时优先共用所选客户端需要的兼容目录。发现与选定目录冲突的现有副本时停止并显示路径。`OPENCODE_CONFIG` 是配置文件，不决定 Skill 目录。OpenCode 新开本地会话后可试用 `@image-generate`，权限仍由 `opencode.json(c)` 管理。Pi 可在活动会话中运行 `/reload`，然后输入 `/skill:image-generate`。尚未验证两者实际加载、权限提示或脚本运行。[OpenCode Skills](https://opencode.ai/docs/skills/) · [Pi Skills](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/skills.md)

本地 Skill 面向 Codex CLI、IDE 插件和 ChatGPT 桌面版里的 Codex。Chat/Work 是否读取该本地目录未验。`restore` 和 `uninstall` 的范围不包括这些 Skill 目录。`uninstall --purge` 会删除 `~/.deeprouter`（含 `image-skill.json`）。Skill 安装和回滚只处理 Skill 目录。

Windows 上 `~` 是 `%USERPROFILE%`。这些是 [Codex Skills](https://learn.chatgpt.com/docs/build-skills)（“Where Codex loads local skills”）、[Claude Code Skills](https://code.claude.com/docs/en/skills)、[Claude Code Desktop](https://code.claude.com/docs/en/desktop)、[Grok Build Skills](https://docs.x.ai/build/features/skills-plugins-marketplaces) 和 [Antigravity CLI](https://antigravity.google) 文档里写明的目录。Antigravity CLI 只有用户级 `~/.gemini/config/skills` 有文档，项目级 `DIR/.gemini/config/skills` 是照此推出的。

- **共用文件夹。** 每个文件夹只写一次，并列出读取它的所有程序。Antigravity CLI 有自己的文件夹（`~/.gemini/config/skills`），不读 `.agents/skills`，所以和 Codex 一起选时会写两份。Claude Code 和 Claude Desktop 共用 `~/.claude/skills`，除非 `CLAUDE_CONFIG_DIR` 指向别处；这个变量只是 Claude Code 命令行的设置，这时会写两个文件夹，输出里也会说明。用户级安装时 Grok Build 也读取 `~/.agents/skills`，所以同时选了 `codex` 时 Grok Build 用这个文件夹，不再往 `~/.grok/skills` 写第二份。项目级安装时 Grok Build 总是用 `DIR/.grok/skills`，因为它的文档只提到用户级的 `.agents/skills`。共用文件夹有冲突时只列出、只替换一次。
- **Skill 安装范围。** ChatGPT 桌面版的 Skill 安装目标是 Codex。这与上面的连接配置是不同的功能。ChatGPT 桌面版里的 Codex 和 Codex CLI 读取同一个 `~/.agents/skills`。`CODEX_HOME`、`GROK_HOME` 不改变这些目录，也不使用旧的 `~/.codex/skills`。
- **装好后怎么找到。** Claude Code、Codex：新开一个会话。Claude Desktop：在 Code 标签页新开一个本地会话，输入 `/` 或点 + > Slash commands。Grok Build：TUI 里输入 `/skills`，或运行 `grok inspect`。Antigravity CLI：看不到时新开一个 `agy` 会话。测试只验证了文件夹位置；没有测试 Claude Desktop、Grok Build、Antigravity CLI 里能否识别这个 Skill，也没有测试在其中运行脚本（需要 Python 3.8+，以及网络和权限确认）。

文件夹里只有四个文件：`SKILL.md`、`使用说明.md`、`references/official-links.md` 和 `scripts/deeprouter_image.py`。它们逐字节内置在 deeprouter 程序里，所以安装不联网：不下载新版 Skill，不调用生图接口，不检查令牌或余额，不运行脚本，也不重试。安装不产生费用。

`deeprouter skill` 和 `skill install` 不写入任何令牌，也不从 `~/.deeprouter`、`~/.claude/settings.json`、`~/.codex/config.toml` 或其他地方复制令牌。它们只写 Skill 文件夹，保留程序配置（`settings.json`、`config.toml` 等）。安装、更新或替换 Skill 都不会修改或删除下面说的生图配置文件。之后生成图片是另外一步，可能产生费用。`scripts/deeprouter_image.py` 需要 Python 3.8+，只用标准库。`requests` 只出现在 `SKILL.md` 的一个示例里，辅助脚本不需要它。

从 1.0.10 起，生图脚本先显示完整结果链接，再自动尝试下载；请求使用稳定的 `deeprouter-image-generate/1.0.10` User-Agent，而不是 urllib 默认的 `Python-urllib/...`。这能改善部分结果主机的兼容性，但不保证所有下载成功。加 `--no-download` 可只返回链接；`--download` 仍兼容并表示下载。请用可点击的 Markdown 链接分享结果，并提醒链接可能过期。仅有 Base64 的图片仍会保存到本地，即使使用 `--no-download` 也一样；`--json` 返回结构化结果。

自动或显式下载失败时，脚本保留完整链接和已保存路径，退出码为 `3`，并尽可能把待下载链接写入私密的 `deeprouter-download-recover-*.json`。请用浏览器打开链接下载。`python3 scripts/deeprouter_image.py recover --from 文件` 只重试下载，不读取令牌，也不调用生图接口。HTTP 403 不会自动重试；本次改动不保证能解决 403。退出码、重试规则和链接检查详见 Skill 内的用法说明。

安全：

- 只写 `image-generate` 这个文件夹，旁边的其他 Skill 和文件保持不变；唯一的例外是下面说的未改动的旧 `deeprouter-image-api` 文件夹。缺少的上级目录（比如 `skills`）以 0700 权限创建。
- **由 `deeprouter-image-api` 改名而来。** 1.0.5 及更早版本的 Skill 文件夹叫 `deeprouter-image-api`。同一个 `skills` 目录里有这个旧文件夹，而且它和 deeprouter 装过的某个版本（1.0.2 到 1.0.5）逐字节一致、没有多出或改动任何文件时，安装会先放好 `image-generate`，再删除旧文件夹，避免同一个 Skill 被列出两次；失败时会把旧文件夹放回去。其他情况的旧文件夹（改过、多了文件、是符号链接等）一律保留，不会删除，加 `--force` 也不会；这时如果还没有 `image-generate`，也不会在旁边再装一份，输出里会说明保留了哪个旧文件夹，`skill install` 退出码是 1。请自行移走或删除旧文件夹，再重新安装。
- 文件先写到目标旁边的临时文件夹，再整体改名到位，所以不会出现写了一半的 Skill。失败时删除临时文件夹，把被替换的文件夹放回去，并且只删除这次创建、而且仍为空的上级目录。要写多个文件夹而后面的失败时，前面写好的也会撤销。
- 已有的 `image-generate` 文件夹和内置文件完全相同时，显示 `已经安装，没有改动`，不重写。文件有修改、缺少或多出时，列出差异且不动它：`skill install` 不加 `--force` 时退出码是 1，菜单里会询问 `[y/N]`。替换会丢掉你的修改和多出的文件，替换后和内置 Skill 完全一致。
- Skill 文件夹、`skills` 或 `.claude` / `.agents` / `.grok` 是符号链接时停止安装，退出码是 1，任何程序都不会写入。这些位置是普通文件时也一样。
- 退出码：`0` 已安装或原本就已安装；`1` 文件夹内容不同但没有 `--force`、路径上有符号链接、因为保留了改动过的旧 `deeprouter-image-api` 而跳过了某个目录，或写入失败；`2` 参数或项目目录不对、菜单里取消（包括 Ctrl-D、替换询问答 `n` 或 `2) 退出`），或不在终端里。写入之前按 Ctrl-C 退出码是 130，不写入任何文件。

### 生图地址和令牌

在终端里运行 `deeprouter`，在程序列表里选 `9) 生图Skill`（英文界面是 `9) Image Skill`），可以单选，也可以和程序一起选（`1,9`）。这一项是可选的，也是命令行唯一会写入生图令牌的地方。和程序一起选时，先照常配置程序（程序自己的令牌和模型）。

`deeprouter` 或 `deeprouter skill` 的初始菜单中，`0) 退出` 的退出码是 0。后续编号菜单中，`0) 返回` 会回到上一步并保留本次输入。在打印 `输入 0 可回到上一步。` 的文字、令牌或是/否提问处输入 `0` 即可返回；这些地方单独的 `0` 一律表示返回，不能当作模型 id 或令牌。返回后沿用同一地址和令牌时，会复用本次已获取的生图模型列表。

1. 选择要为当前用户（所有项目）安装 Skill 的程序。只选 `9` 时会问 `程序 [1,2]：`（直接回车选择 Codex 和 Claude Code），否则沿用初始列表里选的程序。文件夹内容不同时需要确认替换。选定生图模型后，安装器才会列出并写入文件夹。装到单个项目请用 `deeprouter skill install --project 目录`。
2. 选生图接口地址。列表和程序配置里的托管网关来自同一张表，最后是自定义项；不提供 OpenAI、Anthropic、Gemini、xAI 这些官方接口：

   ```text
   选择生图接口地址。直接回车使用默认项。这个地址只给生图Skill用，其他程序的配置不变。
     1) DeepRouter  https://deeprouter.top（默认）
     2) WolfAI  https://wolfai.top
     3) LinkMesh  https://www.linkmesh.org
     4) 自定义网关地址
   地址 [1]:
   ```

   选 `4` 会询问 `生图接口地址（https://...）：`，直到地址有效为止。和程序配置不同，这里必须以 `https://` 开头：`http://`、没写协议、带用户名或密码、带 `?` 或 `#`、缺少主机名，都会被拒绝。末尾的 `/` 或 `/v1` 会去掉，所以不会出现 `/v1/v1`。然后显示 `生图接口地址 https://…。令牌只会发送到 <主机>。` 再次进入时会先显示 `当前生图地址：…（令牌 sk-****abcd）`；列表里直接回车仍然是 DeepRouter。
3. 输入令牌，方式和程序配置一样：输入时不显示（每个字符显示一个 `*`），提示里写明令牌发到哪里，比如 `请输入 WolfAI 的令牌（在 wolfai.top 创建），用于 生图Skill：`，自定义地址是 `请输入该网关的令牌（https://img.example.com），用于 生图Skill：`。这个地址有当前令牌时，提示里用方括号显示打码后的令牌（`…，用于 生图Skill [sk-****abcd]：`），直接回车就用它。当前令牌是：平台相同（自定义地址还要求主机相同）时，生图Skill 已经保存的令牌（显示 `已保留（…）`）；否则是所选程序在同一平台、同一主机上已有的令牌，查找方式和程序配置完全一样，`DEEPROUTER_API_KEY` 只算 DeepRouter 的（显示 `已沿用（…）`）。别的平台或别的自定义主机的令牌不会拿来用。没有可以沿用的令牌时，直接回车会提示 `令牌不能为空，请重新输入。` 并重新询问。输入的新令牌只保存给生图Skill。任何一步按 Ctrl-D 或 Ctrl-C 都不写入。
4. 选择协议和模型。输完令牌后，`deeprouter` 向选定的地址免费查询模型列表。DeepRouter 兼容网关使用 `GET /v1/models` 和 `Authorization: Bearer`。通过自定义 HTTPS 地址填写 Google 官方主机 `generativelanguage.googleapis.com` 时，使用 `GET /v1beta/models` 和 `x-goog-api-key`，只读取第一页。按 `0` 返回时，同一组地址和令牌会复用列表。
   - **OpenAI 兼容 Images** 是默认协议，保留原有的 Images 模型筛选。`gpt-image-2.6-flare` 若在列表中则排第一，且作为无可用列表和已保存模型时的兜底。
   - **Gemini 原生**通过 `POST /v1beta/models/{model}:generateContent` 生图和改图。可选择列表中的 Gemini 绘画模型，或手动输入 `gemini-nano-banana-2.1` 等 ID。目录别名需要同时有 `generateContent` 和图像输出证据。并非所有 Gemini 聊天模型都能生图。
   - 可见仅代表令牌能看到该模型。配置过程不检查模型权限或试生成。
5. 地址、令牌和模型写入 `~/.deeprouter/image-skill.json`（Windows：`%USERPROFILE%\.deeprouter\image-skill.json`），结果里显示地址、打码的令牌、模型（标注 `（在令牌可见列表中，未试生成）`、`（未验证）` 或 `（手动输入，未检查）`）和文件路径。保存不需要联网，也不受模型列表影响：不检查地址、令牌和模型，不生图，不产生费用。

生图配置和其他配置完全分开：不改 `~/.deeprouter/config.json`、当前 profile、Codex、Claude Code、Claude Desktop、Grok Build、Antigravity CLI 或 shell 启动文件，保存在这里的令牌也不会给这些程序用。文件权限是 `0600`，所在目录是 `0700`，其他用户读不到，但**没有加密**；Windows 上沿用所在文件夹继承的权限。写入时先写一个新的临时文件再改名到位，所以保存失败或取消时，原来的文件保持不变。`~/.deeprouter` 或这个文件是符号链接时停止写入。它不会写进 Skill 文件夹或项目里。没有接收生图令牌的命令行参数，`skill install` 也从不写令牌。

Skill 的 `scripts/deeprouter_image.py` 执行 `generate` 或 `edit` 时，按下面顺序取地址和令牌，用到哪一组就整组使用，不会把不同来源拼在一起：

1. 同时设置了 `DEEPROUTER_IMAGE_BASE_URL` 和 `DEEPROUTER_IMAGE_API_KEY`。只设置其中一个会报错，不发送请求。
2. `~/.deeprouter/image-skill.json` 里同时有地址和令牌。环境里残留的 `DEEPROUTER_API_KEY` 不会替换它的令牌，这时也不能用 `--host`。文件是符号链接、不是有效 JSON 或地址无效时，脚本停止。
3. `DEEPROUTER_API_KEY` 加 DeepRouter 官方地址：`https://deeprouter.top`，或 `--host www.deeprouter.top|www.henapi.top|us.deeprouter.top`。和以前的版本一样。

`--protocol` 可覆盖当前配置。旧配置默认使用 `openai-images`。`--model` 可覆盖所选协议保存的模型。Images 的兜底模型为 `gpt-image-2.6-flare`，Gemini 原生协议需要指定模型。DeepRouter 兼容网关使用 bearer，`generativelanguage.googleapis.com` 使用 `x-goog-api-key`。仅用 bearer 的鉴权，以及网关实际生图和改图，尚未在线验证。

1 和 2 的地址和菜单遵守同样的 HTTPS 规则，令牌只发送到那个地址。下载结果时仍然不带令牌（不带 `Authorization`、`Cookie`、`Referer`，不跟随跳转，只用 HTTPS），`recover` 不读取令牌，也不读取这个文件。报错信息会去掉正在使用的令牌。

## 常见问题（FAQ）

### Claude Code 报 401 或 429 怎么办？

- **401**：通常是令牌填错或新配置未生效。重新运行 `deeprouter`，选择 Claude Code 并重新输入令牌，或检查 `~/.claude/settings.json` 中的网关地址和令牌是否匹配。
- **429**：通常是上游限流。稍后重试，或切换到其他可用模型；如果中转站支持分组，也可以在中转站切换分组。

### 没有订阅账号怎么用 Claude Code？

可以选择支持 Anthropic Messages API 的第三方 API 中转站，按需充值、按量付费。创建令牌后，运行 `deeprouter`，选择 Claude Code 和对应的中转站，输入令牌即可。

### API 中转站怎么选？

先确认是否覆盖你要用的模型和接口，再比较价格是否透明、服务是否稳定、配置是否省事。可以从 [DeepRouter 官网](https://deeprouter.top/) 了解模型和接入方式。

### API key 放在哪？

key 只写进你配置的那些程序的文件，以及 profile：

- `~/.deeprouter/config.json`，模式 `0600`，每次都写。每个程序的 key 不一样时，profile 里会多存一份覆盖值
- 生图Skill 自己的令牌，只有在程序列表的“生图Skill”里保存时才有：`~/.deeprouter/image-skill.json`，模式 `0600`，没有加密。只有 Skill 的脚本读它，其他程序不读。见[生图地址和令牌](#生图地址和令牌)
- Codex / ChatGPT：`~/.codex/config.toml` 里 `[model_providers.<id>]`（DeepRouter 是 `[model_providers.deeprouter]`）的 `experimental_bearer_token`。Codex / ChatGPT 的 CLI、桌面应用和 IDE 扩展读它。写完后会核对这个值和 profile 一致，并且 provider 没有 `env_key`。`auth.json` 不动
- Claude Code：网关写入 `~/.claude/settings.json` 的 `env.ANTHROPIC_AUTH_TOKEN`。官方 Anthropic 预设写入 `env.ANTHROPIC_API_KEY`，并删掉 `ANTHROPIC_AUTH_TOKEN`。Claude Code CLI 读它。Claude Desktop 的 Code 标签不拿它当网关凭据
- Claude Desktop：`configLibrary/` 里当前启用的文件，字段是 `inferenceGatewayApiKey`。网关的 `inferenceGatewayAuthScheme` 是 `bearer`。官方 Anthropic 预设写成 `x-api-key`
- Grok Build：`~/.grok/config.toml` 里托管的 `[model.<id>]` 表的 `api_key`
- Antigravity CLI：shell 启动文件里的 `GEMINI_API_KEY`。Windows 上它在用户环境变量里，不在启动文件里

在向导的程序问题上直接回车只配置 Codex / ChatGPT。不带 `--apps` 的 `setup` 写入该平台的默认程序。`GET /v1/models`、Responses 请求和 chat completion 用 `Authorization: Bearer`。messages 检查还会带 `x-api-key` 和 `anthropic-version`，Gemini 检查带 `x-goog-api-key`。官方 Anthropic 的令牌检查只带 `x-api-key` 和 `anthropic-version`。不跟随重定向。`DEEPROUTER_API_KEY` 只在配置 DeepRouter 时读取。其它平台缺少令牌时，提示使用 `--api-key` 或 `--api-key-stdin`，不会叫你设置 `DEEPROUTER_API_KEY`。

`deeprouter status` 显示 `claude` 和 `codex` 是否在 `PATH` 中及版本。配置或安装 Skill 后，会单独显示所选客户端的检测结果，并提供缺失客户端的官方安装方式。CLI 是否在 `PATH` 与桌面应用是否存在分开判断。原有的 npm 安装需要显式使用 `setup --install-clis` 或在向导中确认（默认否）。

同一平台已有 key 时，向导的提示会写明站点并显示这个 key，例如 `请输入 WolfAI 的令牌（在 wolfai.top 创建），用于 Codex / ChatGPT [sk-****Mc04]：`。回车保留，输入则替换。别的平台保存的 key 不会复用。`DEEPROUTER_API_KEY` 只代表 DeepRouter 的令牌。`setup` 只在没有 key 且 stdin 是终端时才提问。其它情况依次用 `--api-key` 或 `--api-key-stdin`、这个平台已经保存的 key，以及配置 DeepRouter 时的 `DEEPROUTER_API_KEY`。LinkMesh 不会通过 `/api/status` 探测。

`~/.deeprouter/backups` 里是每次修改前的文件副本，所以里面可能有曾经写在 `settings.json` 或 shell rc 里的 key。`deeprouter uninstall --purge` 会删掉这个目录。

### 怎么撤回？

`deeprouter restore` 写回本工具第一次改每个文件之前的副本。本工具新建的文件会被删掉。这些文件的父目录如果当初不存在，并且删掉文件后是空的，也会被删掉。原先就存在的目录，或者里面还有别的文件的目录，会留下来。Profile 保留，可以再跑 `setup`。

`deeprouter restore --list` 列出之后的快照，时间显示为本地时间。`deeprouter restore --help` 会说明 `--list` 和 `--id`。`deeprouter restore --id latest` 只撤销最近一次修改。

`deeprouter uninstall` 做同样的还原。加上 `--purge` 会删除 `~/.deeprouter`，包括保存的 profile 和备份。

### 能换一个网关吗？

可以。任何提供 `GET /v1/models`，以及你要配置的程序所用路径的基址都可以：Codex / ChatGPT 是 `POST /v1/responses`，Claude Code 和 Claude Desktop 是 `POST /v1/messages`，Grok Build 和 WorkBuddy 是 `POST /v1/chat/completions`，Antigravity CLI 是 `POST /v1beta/models/{model}:generateContent`。OpenCode 和 Pi 使用所选协议。请在向导的平台菜单中选择最后一项 `自定义网关地址` 并填写地址，之后的令牌提示会写明这个地址。

```sh
deeprouter setup --base-url https://gateway.example.com --api-key "$GATEWAY_KEY"
```

系统 DNS 解析失败时，CLI 会自动通过 DNS over HTTPS（DoH）重新解析并直连返回的 IP，TLS 证书仍按原域名校验。设置了 `HTTP_PROXY`、`HTTPS_PROXY` 或 `ALL_PROXY`（含小写形式）时，不启用此兜底，以免绕过代理。

`test` 会报告 HTTP 状态和一句短提示，后面跟着网关自己的说明：`401` key 不对，`403` 额度或权限，`404` 模型或路径，`429` 请求过于频繁，`503` 这个模型没有可用渠道。

### Windows 能用吗？

可以。发布包含 `deeprouter-windows-amd64.exe` 和 `deeprouter-windows-arm64.exe`，校验和在 `checksums.txt` 里。用上面的 PowerShell 或 cmd 命令安装。交互式提问走 Windows 控制台：输入 API key 时每个字符显示一个 `*`（控制台逐字读取，不用 `stty`，也不打开 `/dev/tty`）。在 `irm ... | iex` 下，安装脚本在你的 PowerShell 会话里运行，配置结束后不管怎么回答都回到提示符，不会关闭窗口。用 `-File .\install.ps1` 运行时，退出码就是向导的退出码，取消时不再多打印。

Claude Code 写 `%USERPROFILE%\.claude\settings.json`，Codex / ChatGPT 写 `%USERPROFILE%\.codex\config.toml`（`CODEX_HOME` 可以改目录），Claude Desktop 的第三方配置写 `%LOCALAPPDATA%\Claude-3p\configLibrary\`，Grok Build 写 `%USERPROFILE%\.grok\config.toml`（`GROK_HOME` 可以改目录）。环境变量写入用户环境 `HKCU\Environment`，不改 shell 启动文件。

## 为什么用 Go

工具是一个静态二进制，模块没有第三方依赖。改别人的 JSON、TOML 和 shell 启动文件必须幂等，并且必须留下文件的其余部分，这在 Go 里比单独用 shell 脚本更好测。`install.sh` 和 `install.ps1` 是两个单文件入口：在检出的仓库里编译那个二进制，或者在你从网上运行时下载发布包。macOS 和 Linux 用 `install.sh`。Windows 用 `install.ps1`，用户环境变量写注册表而不是 shell 启动文件。

## 开发

```sh
go test ./...
go build -o deeprouter .
```

生图 Skill 自带的离线 Python 测试放在 `internal/imageskill/testdata`，针对内置的脚本运行。`PATH` 上有 `python3` 时（Windows 除外），`go test ./internal/imageskill` 会运行它们。单独运行：`python3 -I -B internal/imageskill/testdata/test_deeprouter_image.py`。

`go test ./e2e -run SkillAccept -count=1 -v` 是 `deeprouter skill` 的黑盒验收测试，只在 Linux 上运行。它会编译二进制，安装到临时 HOME 和临时项目（包括在伪终端里交互安装），再用*安装后*的 `deeprouter_image.py` 走一遍生成、下载 403、`recover`。只替换脚本的 HTTP opener，URL 安全检查照常运行，不联网，也不产生费用。它不能证明真实下载站的 403，也不能证明 Claude Code、Codex、Claude Desktop、Grok Build 或 Antigravity CLI 会识别到这个 Skill。日志和 `SUMMARY.md` 写到 `/tmp/deeprouter-skill-install/e2e-logs/`（可用 `DEEPROUTER_SKILL_E2E_LOGS` 改目录）。

CI 在 Linux、macOS 和 Windows 上跑测试，在 Linux 和 macOS 上跑 `install.sh`，在 Windows 上跑 `install.ps1`，并在 Linux 上交叉编译 `windows/amd64` 和 `windows/arm64`。核心覆盖是配置写入（Claude 设置、Codex TOML、Claude Desktop 的 `configLibrary`、Grok Build 的 `config.toml`、shell rc、Windows 用户环境变量、备份），以及针对本地假网关的 install、setup、test、switch、restore 端到端流程。

推送 `v*` 标签会跑 `.github/workflows/release.yml`。工作流用 `CGO_ENABLED=0` 为 darwin/amd64、darwin/arm64、linux/amd64、linux/arm64、windows/amd64、windows/arm64 构建静态二进制。Windows 产物是 `.exe`，和其他平台一样是普通文件，不是 zip。SHA256 写到 `checksums.txt`，并发布 GitHub Release。二进制里的版本是去掉前导 `v` 的标签（`v0.1.0` 变成 `0.1.0`），通过 `-X main.version` 注入。

## 许可证

MIT。见 [LICENSE](LICENSE)。
