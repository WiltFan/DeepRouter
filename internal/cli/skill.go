package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"

	"github.com/zfg5118/deeprouter/internal/apps"
	"github.com/zfg5118/deeprouter/internal/imageskill"
	"github.com/zfg5118/deeprouter/internal/textutil"
)

// cmdSkill is deeprouter skill: a menu in a terminal, or skill install.
func cmdSkill(args []string, stdout, stderr io.Writer, stdin io.Reader) (int, error) {
	if len(args) == 0 {
		return cmdSkillMenu(stdout, stderr, stdin)
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, ui(skillHelp, skillHelpZH))
		return 0, nil
	case "install":
		return cmdSkillInstall(args[1:], stdout, stderr)
	default:
		fmt.Fprint(stderr, ui(skillHelp, skillHelpZH))
		return 2, fmt.Errorf("unknown skill command %q", args[0])
	}
}

func cmdSkillInstall(args []string, stdout, stderr io.Writer) (int, error) {
	fs := newFlagSet("skill install", stderr, skillHelp, skillHelpZH)
	appsFlag := fs.String("apps", "", "codex, claude-code, claude-desktop, grok, antigravity (alias agy), opencode, pi, workbuddy (default: claude-code,codex)")
	project := fs.String("project", "", "install into this project directory instead of the user folder")
	force := fs.Bool("force", false, "replace an existing image-generate folder that differs")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, nil
		}
		return 2, nil
	}
	if fs.NArg() != 0 {
		fmt.Fprint(stderr, ui(skillHelp, skillHelpZH))
		return 2, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	targets, err := parseSkillTargets(*appsFlag)
	if err != nil {
		return 2, err
	}
	loc, err := skillLocations()
	if err != nil {
		return 1, err
	}
	if visited(fs)["project"] {
		if loc.Project, err = projectDir(*project); err != nil {
			return 2, err
		}
	}
	plans, err := checkSkillTargets(targets, loc)
	if err != nil {
		return 1, err
	}
	if conflicts := skillConflicts(plans); len(conflicts) > 0 && !*force {
		printSkillConflicts(stderr, loc.Home, conflicts)
		fmt.Fprintln(stderr, ui(
			"Nothing was written. Pass --force to replace the folder with the bundled Skill.",
			"没有写入任何文件。传入 --force 会用内置的 Skill 替换这个文件夹。",
		))
		return 1, nil
	}
	if err := installSkill(plans); err != nil {
		return 1, err
	}
	printSkillDone(stdout, loc, plans)
	if printSkillLegacyKept(stderr, loc.Home, plans) {
		return 1, nil
	}
	return 0, nil
}

// skillLocations reads HOME and the client directory overrides. It reads
// no config file and no key.
func skillLocations() (imageskill.Locations, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return imageskill.Locations{}, fmt.Errorf("cannot find the home directory: %w", err)
	}
	loc := imageskill.Locations{
		Home: home, XDGConfigHome: os.Getenv("XDG_CONFIG_HOME"), OpenCodeConfigDir: os.Getenv("OPENCODE_CONFIG_DIR"), PiCodingAgentDir: os.Getenv("PI_CODING_AGENT_DIR"),
	}
	if dir := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR")); dir != "" {
		if abs, err := filepath.Abs(expandHome(dir, home)); err == nil {
			loc.ClaudeConfigDir = abs
		}
	}
	return loc, nil
}

// projectDir is dir as an absolute path. It must be an existing folder.
func projectDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("--project needs a directory")
	}
	if home, err := os.UserHomeDir(); err == nil {
		dir = expandHome(dir, home)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("project directory %s does not exist", abs)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("project directory %s is not a directory", abs)
	}
	return abs, nil
}

func expandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		return filepath.Join(home, path[2:])
	}
	return path
}

// skillTargetRows is the target picker, in imageskill.Targets order. The
// titles name what loads the folder, not the whole product: Codex covers
// Codex in the ChatGPT desktop app.
func skillTargetRows() []apps.Info {
	var rows []apps.Info
	for _, id := range imageskill.Targets() {
		rows = append(rows, apps.Info{ID: id, Title: skillTitle(id), Note: skillTargetNote(id)})
	}
	return rows
}

// parseSkillTargets reads --apps or the picker answer. Empty is
// imageskill.DefaultTargets, Codex and Claude Code. Separators are the
// program picker's.
func parseSkillTargets(answer string) ([]apps.ID, error) {
	for _, field := range strings.FieldsFunc(answer, func(r rune) bool { return strings.ContainsRune(", \t、，\u3000", r) }) {
		if strings.EqualFold(strings.TrimSpace(field), "chatgpt") {
			return nil, fmt.Errorf("%s", ui(
				"ChatGPT Chat/Work local Skill loading is unverified. For Codex in the ChatGPT desktop app, Codex CLI, or the IDE extension, use codex",
				"ChatGPT 的 Chat/Work 是否读取本地 Skill 文件夹未验。ChatGPT 桌面版里的 Codex、Codex CLI 和 IDE 插件请选 codex",
			))
		}
	}
	ids, err := apps.ParseIndexed(answer, skillTargetRows(), imageskill.DefaultTargets())
	if err != nil {
		return nil, removedProgramError(err)
	}
	for _, id := range ids {
		if !imageskill.Supported(id) {
			return nil, fmt.Errorf("the image Skill installs only for codex, claude-code, claude-desktop, grok, antigravity (agy), opencode, pi, and workbuddy, not %q", id)
		}
	}
	return ids, nil
}

// checkSkillTargets checks every destination before anything is written,
// so one unsafe destination stops the whole install. Programs that read
// the same folder share one plan, and the folder is written once.
func checkSkillTargets(targets []apps.ID, loc imageskill.Locations) ([]imageskill.Plan, error) {
	return imageskill.CheckAll(targets, loc)
}

func skillConflicts(plans []imageskill.Plan) []imageskill.Plan {
	var out []imageskill.Plan
	for _, p := range plans {
		if p.State == imageskill.Different {
			out = append(out, p)
		}
	}
	return out
}

// installSkill installs every plan, or none: a failure undoes the ones
// already installed. Skipped plans are left alone.
func installSkill(plans []imageskill.Plan) error {
	var done []*imageskill.Txn
	for _, p := range plans {
		if p.Skipped() {
			continue
		}
		t, err := imageskill.Install(p)
		if err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				_ = done[i].Rollback()
			}
			return err
		}
		done = append(done, t)
	}
	for _, t := range done {
		t.Commit()
	}
	return nil
}

// skillTitle is a program's name in the Skill picker and lists.
func skillTitle(id apps.ID) string {
	switch id {
	case apps.Codex:
		return "Codex"
	case apps.ClaudeCode:
		return "Claude Code"
	case apps.ClaudeDesktop:
		return "Claude Desktop"
	case apps.Grok:
		return "Grok Build"
	case apps.OpenCode:
		return "OpenCode"
	case apps.Pi:
		return "Pi Coding CLI"
	case apps.Antigravity:
		return "Antigravity CLI"
	case apps.WorkBuddy:
		return "WorkBuddy"
	}
	return string(id)
}

// skillTargetNote says which part of a program loads the Skill folder.
func skillTargetNote(id apps.ID) string {
	switch id {
	case apps.Codex:
		return ui("Codex CLI, IDE extension, and Codex in the ChatGPT desktop app. ChatGPT Chat/Work local Skill loading is unverified.",
			"Codex CLI、IDE 插件和 ChatGPT 桌面版里的 Codex。Chat/Work 是否读取本地 Skill 文件夹未验。")
	case apps.ClaudeCode:
		return ui("Claude Code CLI", "Claude Code 命令行")
	case apps.ClaudeDesktop:
		return ui("local sessions in the Code tab only (not Chat, Cowork, SSH, or cloud sessions)",
			"只用于 Code 标签页的本地会话（不含 Chat、Cowork、SSH 和云端会话）")
	case apps.Grok:
		return ui("the grok CLI / TUI (not Grok chat)", "grok 命令行 / TUI（不含 Grok 聊天）")
	case apps.OpenCode:
		return ui("OpenCode local Skill discovery. Session loading and permissions are unverified.", "OpenCode 本地 Skill 路径。会话加载与权限未验。")
	case apps.Pi:
		return ui("Pi local Skill discovery. Project Skills require trust. Session loading is unverified.", "Pi 本地 Skill 路径。项目 Skill 需要信任项目。会话加载未验。")
	case apps.Antigravity:
		return ui("the agy CLI (Antigravity CLI, successor of Gemini CLI). Skills folder: ~/.gemini/config/skills",
			"agy 命令行（Antigravity CLI，Gemini CLI 的继任者）。Skill 目录：~/.gemini/config/skills")
	case apps.WorkBuddy:
		return ui("the WorkBuddy desktop app; installing is all it takes. Local loading is unverified. Skills folder: ~/.workbuddy/skills",
			"WorkBuddy 桌面版；放进去即生效。本地加载未验。Skill 目录：~/.workbuddy/skills")
	}
	return ""
}

// skillPlanTitles is the programs that read p.Dir, as "Codex, Claude Code".
func skillPlanTitles(p imageskill.Plan) string {
	var names []string
	for _, id := range p.Apps {
		names = append(names, skillTitle(id))
	}
	return strings.Join(names, ui(", ", "、"))
}

// skillPlanNotes explains a shared folder, Grok Build reading
// ~/.agents/skills, and Claude Desktop ignoring CLAUDE_CONFIG_DIR.
func skillPlanNotes(loc imageskill.Locations, p imageskill.Plan) []string {
	var notes []string
	if len(p.Apps) > 1 {
		notes = append(notes, fmt.Sprintf(ui(
			"Shared folder: %s all load Skills from this documented path, so it is written once.",
			"共用文件夹：%s 都从这个官方路径读取 Skill，所以只写一次。"), skillPlanTitles(p)))
	}
	if imageskill.SharesAgents(p) {
		notes = append(notes, ui(
			"Grok Build also discovers user Skills in ~/.agents/skills, so no second copy goes to ~/.grok/skills.",
			"Grok Build 也会读取 ~/.agents/skills 里的用户级 Skill，所以不再往 ~/.grok/skills 写第二份。"))
	}
	if apps.Contains(p.Apps, apps.ClaudeDesktop) && loc.Project == "" && strings.TrimSpace(loc.ClaudeConfigDir) != "" && !apps.Contains(p.Apps, apps.ClaudeCode) {
		notes = append(notes, ui(
			"CLAUDE_CONFIG_DIR is set, but it is a Claude Code CLI setting: Claude Desktop documents ~/.claude/skills, while Claude Code reads $CLAUDE_CONFIG_DIR/skills. They are separate folders.",
			"设置了 CLAUDE_CONFIG_DIR，但它是 Claude Code 命令行的设置：Claude Desktop 文档写的是 ~/.claude/skills，Claude Code 读取 $CLAUDE_CONFIG_DIR/skills，这是两个不同的文件夹。"))
	}
	return notes
}

func printSkillPlans(w io.Writer, loc imageskill.Locations, plans []imageskill.Plan, state func(imageskill.Plan) string) {
	for _, p := range plans {
		line := fmt.Sprintf("  %-16s %s", skillPlanTitles(p), textutil.DisplayPath(loc.Home, p.Dir))
		if state != nil {
			if st := state(p); st != "" {
				line += "  " + st
			}
		}
		fmt.Fprintln(w, line)
		for _, note := range skillPlanNotes(loc, p) {
			fmt.Fprintf(w, "    %s\n", note)
		}
	}
}

func printSkillConflicts(w io.Writer, home string, plans []imageskill.Plan) {
	for _, p := range plans {
		fmt.Fprintf(w, ui("%s already has a different %s folder:\n", "%s 已有一个内容不同的 %s 文件夹：\n"), skillPlanTitles(p), imageskill.Name)
		fmt.Fprintf(w, "  %s\n", textutil.DisplayPath(home, p.Dir))
		for _, d := range p.Diff {
			fmt.Fprintf(w, "    %s\n", skillDiffLine(d))
		}
	}
}

// skillDiffLine translates the kind before the colon, as in "changed: SKILL.md".
func skillDiffLine(d string) string {
	if !promptLocaleZH() {
		return d
	}
	kind, rel, ok := strings.Cut(d, ": ")
	if !ok {
		return d
	}
	zh := map[string]string{"changed": "已修改", "missing": "缺少", "extra": "多出", "symlink": "符号链接"}[kind]
	if zh == "" {
		return d
	}
	return zh + "：" + rel
}

// printSkillLegacyKept explains each old deeprouter-image-api folder that
// was kept because it is not an unchanged bundled Skill, and reports
// whether any destination was skipped because of one.
func printSkillLegacyKept(w io.Writer, home string, plans []imageskill.Plan) bool {
	skipped := false
	for _, p := range plans {
		if p.Legacy != imageskill.LegacyKept {
			continue
		}
		fmt.Fprintf(w, ui(
			"Kept %s: it is not an unmodified copy of the previously bundled Skill, so deeprouter did not delete it.\n",
			"保留了 %s：它不是未改动过的旧版内置 Skill，deeprouter 不会删除它。\n"), textutil.DisplayPath(home, p.LegacyDir))
		if p.Skipped() {
			skipped = true
			fmt.Fprintf(w, ui(
				"  The new %s folder was not added beside it, so the Skill is not discovered twice. Move or delete the old folder yourself, then install again.\n",
				"  没有在旁边新装 %s，以免同一个 Skill 被发现两次。请自行移走或删除旧文件夹，然后重新安装。\n"), imageskill.Name)
		} else {
			fmt.Fprintf(w, ui(
				"  %s is there too, so programs may list the Skill twice. Remove the old folder if you no longer need it.\n",
				"  %s 也在这里，程序可能会把这个 Skill 列出两次。不再需要旧文件夹时请自行删除。\n"), imageskill.Name)
		}
	}
	return skipped
}

func printSkillDone(w io.Writer, loc imageskill.Locations, plans []imageskill.Plan) {
	fmt.Fprintf(w, ui("Image Skill %s %s:\n", "生图 Skill %s %s：\n"), imageskill.Name, imageskill.Version)
	printSkillPlans(w, loc, plans, func(p imageskill.Plan) string {
		if p.Skipped() {
			return fmt.Sprintf(ui("(not installed: the old %s folder was kept)", "（没有安装：保留了旧的 %s 文件夹）"), imageskill.LegacyName)
		}
		if p.Legacy == imageskill.LegacyBundled {
			switch p.State {
			case imageskill.Same:
				return fmt.Sprintf(ui("(already installed; removed the unchanged old %s)", "（已经安装；删除了未改动的旧版 %s）"), imageskill.LegacyName)
			case imageskill.Different:
				return fmt.Sprintf(ui("(replaced; removed the unchanged old %s)", "（已替换；删除了未改动的旧版 %s）"), imageskill.LegacyName)
			}
			return fmt.Sprintf(ui("(installed; replaced the unchanged old %s)", "（已安装；替换了未改动的旧版 %s）"), imageskill.LegacyName)
		}
		switch p.State {
		case imageskill.Same:
			return ui("(already installed, unchanged)", "（已经安装，没有改动）")
		case imageskill.Different:
			return ui("(replaced)", "（已替换）")
		}
		return ui("(installed)", "（已安装）")
	})
	fmt.Fprintln(w, ui(
		"This install made no API call and was not billed.",
		"这次安装没有调用任何接口，不产生费用。",
	))
	fmt.Fprintln(w, ui(
		"Installing did not write any key. When it runs, the Skill uses the image address and token saved with deeprouter (Image Skill in its program list), or else DEEPROUTER_API_KEY.",
		"安装没有写入任何令牌。Skill 运行时使用 deeprouter 程序列表里“生图Skill”保存的生图地址和令牌；没有保存时读取 DEEPROUTER_API_KEY。",
	))
	fmt.Fprintln(w, ui(
		"Only the Skill folder was written; no program settings were changed. Running the Skill's script needs Python 3.8+.",
		"只写入了 Skill 文件夹，没有改动任何程序的配置。运行 Skill 的脚本需要 Python 3.8+。",
	))
	fmt.Fprintln(w, ui(
		"Generating an image is a separate step later and may be billed.",
		"之后生成图片是另外一步，可能产生费用。",
	))
	for _, line := range skillReloadHints(skillPlanApps(plans)) {
		fmt.Fprintln(w, line)
	}
	noticePrograms(w, skillPlanApps(plans))
}

// skillReloadHints is how each selected program finds the Skill, using only
// the ways its official docs give.
func skillReloadHints(ids []apps.ID) []string {
	var lines, cli []string
	for _, id := range []apps.ID{apps.ClaudeCode, apps.Codex} {
		if apps.Contains(ids, id) {
			cli = append(cli, skillTitle(id))
		}
	}
	if len(cli) > 0 {
		lines = append(lines, fmt.Sprintf(ui(
			"Start a new %s session if the Skill does not show up.",
			"如果看不到这个 Skill，请新开一个 %s 会话。"), strings.Join(cli, ui(" or ", " 或 "))))
	}
	if apps.Contains(ids, apps.ClaudeDesktop) {
		lines = append(lines, ui(
			"Claude Desktop: start a new local session in the Code tab, then type / or use + > Slash commands to find it. Chat, Cowork, SSH, and cloud sessions do not read this folder.",
			"Claude Desktop：在 Code 标签页新开一个本地会话，输入 / 或点 + > Slash commands 查看。Chat、Cowork、SSH 和云端会话不读取这个文件夹。"))
	}
	if apps.Contains(ids, apps.Grok) {
		lines = append(lines, ui(
			"Grok Build: open the extensions view with /skills in the grok TUI, or run grok inspect to list discovered Skills.",
			"Grok Build：在 grok TUI 里用 /skills 打开扩展列表，或运行 grok inspect 查看发现的 Skill。"))
	}
	if apps.Contains(ids, apps.Antigravity) {
		lines = append(lines, ui(
			"Antigravity CLI: start a new agy session if the Skill does not show up.",
			"Antigravity CLI：如果看不到这个 Skill，请新开一个 agy 会话。"))
	}
	if apps.Contains(ids, apps.OpenCode) {
		lines = append(lines, ui("OpenCode: start a new local session and mention @image-generate. Skill permissions remain in opencode.json(c).", "OpenCode：新开本地会话并提及 @image-generate。Skill 权限仍由 opencode.json(c) 管理。"))
	}
	if apps.Contains(ids, apps.Pi) {
		lines = append(lines, ui("Pi: run /reload in an active session, then /skill:image-generate. Trust project Skills before use.", "Pi：在会话中运行 /reload，然后输入 /skill:image-generate。使用项目前请先确认信任。"))
	}
	if apps.Contains(ids, apps.WorkBuddy) {
		lines = append(lines, ui("WorkBuddy: restart the app or start a new chat, then look for the Skill in its skill list; it should appear.", "WorkBuddy：重启应用或新开一个对话，然后在技能列表里查看，应该会出现。"))
	}
	return lines
}

// cmdSkillMenu is deeprouter skill in a terminal.
func cmdSkillMenu(stdout, stderr io.Writer, stdin io.Reader) (int, error) {
	if !stdinIsTerminal(stdin) {
		fmt.Fprintln(stderr, ui("Run deeprouter skill in a terminal.", "请在终端中运行 deeprouter skill。"))
		fmt.Fprintln(stderr, ui(
			"For a non-interactive install, use: deeprouter skill install [--apps claude-code,codex] [--project DIR] [--force]",
			"非交互安装请用：deeprouter skill install [--apps claude-code,codex] [--project 目录] [--force]",
		))
		fmt.Fprintln(stderr, ui(
			"--apps can also name claude-desktop, grok, antigravity (agy), opencode, pi, or workbuddy. Without --apps it installs for claude-code and codex.",
			"--apps 还可以写 claude-desktop、grok、antigravity（别名 agy）、opencode、pi 或 workbuddy。不写 --apps 时装到 claude-code 和 codex。",
		))
		return 2, nil
	}
	loc, err := skillLocations()
	if err != nil {
		return 1, err
	}
	g := guardSkill(stderr)
	defer g.stop()
	in := bufio.NewReader(stdin)

	var targets []apps.ID
menu:
	fmt.Fprintln(stderr, "DeepRouter Skill")
	fmt.Fprintf(stderr, "  1) %s  (%s %s)\n", ui("Install image Skill", "安装生图Skill"), imageskill.Name, imageskill.Version)
	fmt.Fprintf(stderr, "  2) %s\n", ui("Quit", "退出"))
	printMenuZero(stderr, true)
	for {
		line, err := readLine(in, stderr, ui("Choose [1]: ", "选择 [1]："))
		if err != nil {
			return skillCancelled(stderr, err)
		}
		if line == "" || line == "1" {
			break
		}
		if line == "0" {
			menuExit(stderr, false)
			return 0, nil
		}
		if line == "2" || strings.EqualFold(line, "q") {
			return skillCancelled(stderr, io.EOF)
		}
		fmt.Fprintln(stderr, ui("Choose 0, 1, or 2.", "请选择 0、1 或 2。"))
	}

	for {
		var err error
		targets, err = promptSkillTargets(in, stderr, targets, false)
		if errors.Is(err, errBack) {
			goto menu
		}
		if err != nil {
			return skillCancelled(stderr, err)
		}
		plans, err := prepareSkillInstall(in, stderr, loc, targets)
		if errors.Is(err, errBack) {
			continue
		}
		if err != nil {
			return skillCancelled(stderr, err)
		}
		if err := saveSkillInstall(stdout, stderr, loc, g, plans); err != nil {
			return 1, err
		}
		return 0, nil
	}
}

func promptSkillTargets(in *bufio.Reader, stderr io.Writer, current []apps.ID, first bool) ([]apps.ID, error) {
	fmt.Fprintln(stderr)
	fmt.Fprintln(stderr, ui(
		"Choose where to install the Skill. Press Enter for Codex and Claude Code (1,2).",
		"选择要安装 Skill 的程序。直接回车装 Codex 和 Claude Code（1,2）。",
	))
	fmt.Fprintln(stderr, chooseProgramsExample(promptLocaleZH()))
	rows := skillTargetRows()
	for {
		printProgramMenu(stderr, rows, first, menuWidth(stderr))
		line, err := readLine(in, stderr, indexedPrompt(ui("Programs [1,2]: ", "程序 [1,2]："), rows, current))
		if err != nil {
			return current, err
		}
		if line == "0" {
			if first {
				return current, errMenuExit
			}
			return current, errBack
		}
		if mixedMenuZero(line, stderr) {
			continue
		}
		if line == "" && len(current) > 0 {
			return current, nil
		}
		if targets, err := parseSkillTargets(line); err == nil {
			return targets, nil
		} else {
			printError(stderr, err)
		}
	}
}

var errSkillDeclined = errors.New("Skill replacement declined")

func prepareSkillInstall(in *bufio.Reader, stderr io.Writer, loc imageskill.Locations, targets []apps.ID) ([]imageskill.Plan, error) {
	plans, err := checkSkillTargets(targets, loc)
	if err != nil {
		return nil, err
	}
	if conflicts := skillConflicts(plans); len(conflicts) > 0 {
		fmt.Fprintln(stderr)
		printSkillConflicts(stderr, loc.Home, conflicts)
		ok, err := askYesWithBack(in, stderr, ui(
			"Replace it with the bundled Skill? Your changes in that folder will be lost. [y/N] ",
			"用内置的 Skill 替换它？这个文件夹里的改动会丢失。[y/N] ",
		), false, true)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errSkillDeclined
		}
	}
	return plans, nil
}

func saveSkillInstall(stdout, stderr io.Writer, loc imageskill.Locations, g *skillGuard, plans []imageskill.Plan) error {
	var todo []imageskill.Plan
	for _, p := range plans {
		if p.Writes() {
			todo = append(todo, p)
		}
	}
	if len(todo) > 0 {
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, ui("deeprouter will write:", "将写入："))
		printSkillPlans(stderr, loc, todo, func(p imageskill.Plan) string {
			if p.Legacy == imageskill.LegacyBundled {
				return fmt.Sprintf(ui("(and remove the unchanged old %s)", "（并删除未改动的旧版 %s）"), imageskill.LegacyName)
			}
			return ""
		})
		if err := g.write(func() error { return installSkill(plans) }); err != nil {
			return err
		}
	}
	fmt.Fprintln(stderr)
	printSkillDone(stdout, loc, plans)
	printSkillLegacyKept(stderr, loc.Home, plans)
	return nil
}

// askYes reads y or n. Enter is def. Anything else asks again.
func askYes(in *bufio.Reader, stderr io.Writer, prompt string, def bool) (bool, error) {
	return askYesWithBack(in, stderr, prompt, def, false)
}

func askYesWithBack(in *bufio.Reader, stderr io.Writer, prompt string, def, back bool) (bool, error) {
	read := readLine
	if back {
		read = readBackLine
	}
	for {
		line, err := read(in, stderr, prompt)
		if err != nil {
			return false, err
		}
		switch strings.ToLower(line) {
		case "":
			return def, nil
		case "y", "yes", "是":
			return true, nil
		case "n", "no", "否":
			return false, nil
		}
	}
}

func skillCancelled(stderr io.Writer, err error) (int, error) {
	if !errors.Is(err, io.EOF) && !errors.Is(err, errSkillDeclined) {
		return 1, err
	}
	fmt.Fprintln(stderr, ui("Cancelled. Nothing was written.", "已取消，没有写入任何文件。"))
	return 2, nil
}

// skillGuard handles Ctrl-C in deeprouter skill. Before the write nothing
// has changed. An interrupt during the write waits for it to finish, since
// the install either completes or undoes itself.
type skillGuard struct {
	priorWrite bool
	imageSaved bool
	mu         sync.Mutex
	wrote      bool
	sig        chan os.Signal
	quit       chan struct{}
}

func guardSkill(stderr io.Writer, prior ...bool) *skillGuard {
	g := &skillGuard{sig: make(chan os.Signal, 1), quit: make(chan struct{})}
	g.priorWrite = len(prior) > 0 && prior[0]
	signal.Notify(g.sig, os.Interrupt)
	go func() {
		select {
		case <-g.sig:
			exitProcess(g.interrupted(stderr))
		case <-g.quit:
		}
	}()
	return g
}

func (g *skillGuard) interrupted(stderr io.Writer) int {
	g.mu.Lock()
	fmt.Fprintln(stderr)
	if g.imageSaved {
		fmt.Fprintln(stderr, ui("Interrupted. The image settings were already saved.", "已中断。生图设置已经保存。"))
	} else if g.wrote {
		fmt.Fprintln(stderr, ui("Interrupted. The Skill was already installed.", "已中断。Skill 已经安装好。"))
	} else if g.priorWrite {
		fmt.Fprintln(stderr, ui("Interrupted. Earlier saves remain.", "已中断。之前的保存仍然有效。"))
	} else {
		fmt.Fprintln(stderr, ui("Cancelled. Nothing was written.", "已取消，没有写入任何文件。"))
	}
	return 130
}

func (g *skillGuard) write(install func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	err := install()
	g.wrote = err == nil
	return err
}

func (g *skillGuard) saveImage(write func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	err := write()
	g.imageSaved = err == nil
	return err
}

func (g *skillGuard) stop() {
	signal.Stop(g.sig)
	close(g.quit)
}
