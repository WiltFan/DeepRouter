package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zfg5118/deeprouter/internal/apply"
	"github.com/zfg5118/deeprouter/internal/apps"
	"github.com/zfg5118/deeprouter/internal/claudedesktop"
	"github.com/zfg5118/deeprouter/internal/clientconfig"
	"github.com/zfg5118/deeprouter/internal/codex"
	"github.com/zfg5118/deeprouter/internal/gateway"
	"github.com/zfg5118/deeprouter/internal/grok"
	"github.com/zfg5118/deeprouter/internal/provider"
	"github.com/zfg5118/deeprouter/internal/shellrc"
	"github.com/zfg5118/deeprouter/internal/store"
	"github.com/zfg5118/deeprouter/internal/textutil"
	"github.com/zfg5118/deeprouter/internal/userenv"
)

// cmdWizard is the program setup flow without the Image Skill row. Without
// a terminal it prints how to run setup and exits 2.
func cmdWizard(stdout, stderr io.Writer, stdin io.Reader) (int, error) {
	return toolWizard(stdout, stderr, stdin, nil, false)
}

// toolWizard asks which programs to configure and sets them up. A nil in
// reads stdin. withImage adds the optional Image Skill row to the program
// list (deeprouter with no arguments): chosen alone it skips program setup,
// chosen with programs it runs after their setup. Its address, token, and
// model are its own.
func toolWizard(stdout, stderr io.Writer, stdin io.Reader, in *bufio.Reader, withImage bool) (int, error) {
	e, err := loadEnv(stderr, stdin, stdout)
	if err != nil {
		return 1, err
	}
	if in == nil {
		in = bufio.NewReader(stdin)
	}
	zh := promptLocaleZH()
	if !stdinIsTerminal(e.stdin) {
		if zh {
			fmt.Fprintln(stderr, "请在终端中运行 deeprouter。")
			fmt.Fprintln(stderr, "非交互配置请设置环境变量 DEEPROUTER_API_KEY，或使用：deeprouter setup --api-key-stdin --base-url <网关>")
		} else {
			fmt.Fprintln(stderr, "Run deeprouter in a terminal.")
			fmt.Fprintln(stderr, "For a non-interactive setup, set DEEPROUTER_API_KEY, or use: deeprouter setup --api-key-stdin --base-url <gateway>")
		}
		return 2, nil
	}
	if withImage {
		fmt.Fprintln(stderr, "DeepRouter")
	}
	fmt.Fprintln(stderr, chooseProgramsIntro(zh))
	fmt.Fprintln(stderr, chooseProgramsExample(zh))
	var current []apps.ID
	wizard := programDraft{sessions: map[[2]string]*session{}}
	wrote := false
	imageDraft := imageSetupDraft{}
	for {
		guard := e.guardInterrupts(wrote)
		selection, image, err := promptPrograms(in, stderr, zh, withImage, current...)
		if err != nil {
			guard.stop()
			if errors.Is(err, errMenuExit) {
				menuExit(stderr, wrote)
				return 0, nil
			}
			return e.cancelled(err, wrote)
		}
		current = append([]apps.ID(nil), selection...)
		if image {
			current = append(current, imageSkillRow)
		}
		code := 0
		if len(selection) > 0 {
			if !slices.Equal(wizard.saved, selection) {
				code, err = setupPrograms(e, in, guard, selection, &wizard)
				if guard.wroteSetup() {
					wizard.saved = append([]apps.ID(nil), selection...)
					wizard.savedCode = code
					e.state, err = store.Load(e.stateP)
				}
			} else {
				code = wizard.savedCode
			}
		}
		wrote = wrote || guard.wroteSetup()
		// The Image Skill entry installs its own interrupt handler.
		guard.stop()
		if errors.Is(err, errBack) {
			continue
		}
		if !image || err != nil || (len(selection) > 0 && !slices.Equal(wizard.saved, selection)) {
			return code, err
		}
		fmt.Fprintln(stderr)
		if icode, ierr := imageSkillEntry(e, in, selection, &imageDraft, wrote); errors.Is(ierr, errBack) {
			continue
		} else if icode != 0 || ierr != nil {
			return icode, ierr
		}
		return code, err
	}
}

type programDraft struct {
	platform  string
	base      string
	sessions  map[[2]string]*session
	saved     []apps.ID
	savedCode int
}

// setupPrograms is the program setup after the program list: platform,
// gateway, tokens, models, then the write.
func setupPrograms(e env, in *bufio.Reader, guard *interruptGuard, selected []apps.ID, draft *programDraft) (int, error) {
	stderr := e.stderr
	zh := promptLocaleZH()
	fmt.Fprintln(stderr)
platformStep:
	providerID, custom, err := promptPlatform(in, stderr, zh, selected, draft.platform)
	if err != nil {
		return e.cancelled(err, guard.priorWrite)
	}
	draft.platform = providerID
	selection, err := limitPrograms(providerID, selected, stderr, zh)
	if err != nil {
		return 2, err
	}
	fmt.Fprintln(stderr)
gatewayStep:
	base := ""
	if custom {
		base, err = promptGateway(in, stderr, true, draft.base)
		if errors.Is(err, errBack) {
			goto platformStep
		}
		if err != nil {
			return e.cancelled(err, guard.priorWrite)
		}
		draft.base = base
	} else {
		chosen, _ := provider.ByID(providerID)
		base = chosen.BaseURL
		fmt.Fprintln(stderr, ui("Gateway "+base, "网关 "+base))
	}
	source := [2]string{providerID, base}
	s := draft.sessions[source]
	if s == nil {
		s = &session{
			e:        e,
			in:       in,
			zh:       zh,
			provider: providerID,
			custom:   custom,
			wire:     codexWireFor(providerID),
			catalogs: map[string][]gateway.Model{},
			baseURL:  base,
			answers:  map[apps.ID]choice{},
		}
		draft.sessions[source] = s
	}
	s.priorWrite = guard.priorWrite
	s.e = e

	choices := make([]choice, len(selection))
	returning := false
	for index := 0; index < len(selection); {
		id := selection[index]
		info, _ := apps.ByID(id)
		answer := s.answers[id]
		protocol := answer.protocol
		key := answer.key
		protocolMenu := (id == apps.OpenCode || id == apps.Pi) && len(clientconfig.Protocols(s.provider)) > 1
		if returning {
			returning = false
			if provider.IsOfficial(s.provider) && protocol == "" {
				goto keyStep
			}
			goto modelStep
		}
	protocolStep:
		if id == apps.OpenCode || id == apps.Pi {
			protocol, err = s.askProtocol(info, answer.protocol)
			if errors.Is(err, errBack) {
				goto previousProgram
			}
			if err != nil {
				return e.cancelled(err, guard.priorWrite)
			}
			if answer.protocol != protocol {
				answer.id = ""
				answer.protocol = protocol
			}
			s.answers[id] = answer
		}
	keyStep:
		{
			existing := existingAppKey(e, id, providerID, s.baseURL)
			if answer.key != "" {
				existing = answer.key
			}
			reuse := ""
			if existing == "" && index > 0 {
				reuse = choices[index-1].key
			}
			key, err = s.askKey(info, existing, reuse)
			if err != nil {
				if errors.Is(err, errBack) {
					if protocolMenu {
						goto protocolStep
					}
					goto previousProgram
				}
				if errors.Is(err, errTokenAbandoned) {
					if guard.priorWrite {
						fmt.Fprintln(stderr, ui("The token was rejected. Earlier saves remain.", "令牌被拒绝。之前的保存仍然有效。"))
					} else {
						fmt.Fprintln(stderr, ui("The token was rejected. Nothing was written.", "令牌被拒绝。没有写入配置。"))
					}
					return 1, nil
				}
				if errors.Is(err, io.EOF) || errors.Is(err, errInterrupted) {
					return e.cancelled(err, guard.priorWrite)
				}
				return 1, err
			}
		}
		if s.baseURL != base {
			delete(draft.sessions, source)
			base, draft.base = s.baseURL, s.baseURL
			source = [2]string{providerID, base}
			draft.sessions[source] = s
			answer.id = ""
		}
		if answer.key != key {
			answer.id = ""
		}
		answer.key = key
		s.answers[id] = answer
	modelStep:
		{
			var current []choice
			if answer.id != "" {
				current = []choice{answer}
			}
			var model string
			clear := true
			if protocol != "" {
				model, err = s.askClientModel(info, key, protocol, current...)
				if errors.Is(err, errBack) {
					goto keyStep
				}
				if err != nil {
					return e.cancelled(err, guard.priorWrite)
				}
				clear = false
			} else if info.ID == apps.WorkBuddy {
				model, clear, err = e.pickModel(in, info.Title, "chat", workbuddyModels(s.catalogs[key]), zh, "", current...)
				if errors.Is(err, errBack) {
					goto keyStep
				}
				if err != nil {
					return e.cancelled(err, guard.priorWrite)
				}
			} else if provider.IsOfficial(s.provider) {
				fmt.Fprintln(stderr, officialModelLine(e, info))
			} else {
				kept := ""
				if info.ID == apps.Codex {
					kept = displayedCodexModel(e, "")
				}
				model, clear, err = e.pickModel(in, info.Title, info.ModelKind, s.catalogs[key], zh, kept, current...)
				if errors.Is(err, errBack) {
					goto keyStep
				}
				if err != nil {
					return e.cancelled(err, guard.priorWrite)
				}
			}
			answer = choice{id: id, key: key, model: model, clear: clear, protocol: protocol}
			s.answers[id] = answer
			choices[index] = answer
			index++
			continue
		}
	previousProgram:
		if index == 0 {
			if custom {
				goto gatewayStep
			}
			goto platformStep
		}
		index--
		returning = true
	}
	if len(choices) == 0 {
		return 2, fmt.Errorf("%s", ui("no programs selected", "没有选择程序"))
	}

	prof, req := s.profile(choices)
	if err := e.prepareClients(&req, prof); err != nil {
		return 2, err
	}
	announceWrite(stderr, e, prof, req)
	snap := e.snapshotWrite(prof, req)
	var report apply.Report
	err = guard.write(snap, func() error {
		var saveErr error
		report, saveErr = e.saveProfile(prof, req)
		return saveErr
	})
	if err != nil {
		guard.rollback()
		fmt.Fprintln(stderr, rolledBackLine())
		return 1, err
	}
	printSetup(e, prof, report, req.TouchClaude, req.TouchCodex, req.TouchShell || req.TouchAntigravity, false)

	guard.settle()
	var keyErr error
	if req.TouchCodex {
		keyErr = e.confirmCodexKey(e.layout.CodexPath, prof.KeyFor(string(apps.Codex)))
	}
	noticePrograms(stderr, selectedProgramIDs(req))
	cliErr := installMissingCLIs(e, true, in, false, selectedProgramIDs(req))
	printNextSteps(e, req)
	if cliErr != nil || keyErr != nil {
		return 1, nil
	}
	return 0, nil
}

type session struct {
	e          env
	in         *bufio.Reader
	zh         bool
	provider   string
	custom     bool
	baseURL    string
	wire       string
	catalogs   map[string][]gateway.Model
	officialOK map[string]bool
	answers    map[apps.ID]choice
	priorWrite bool
}

type choice struct {
	id       apps.ID
	key      string
	model    string
	clear    bool
	protocol string
}

// errTokenAbandoned is end of input on the token prompt after that token
// was already rejected. The wizard exits 1 and does not print the cancel
// line. Ctrl-D on any earlier question, including the first token prompt,
// still exits 2.
var errTokenAbandoned = errors.New("token prompt ended after a rejection")

// A refused token is not offered again as the Enter default.
// Ctrl-D on the re-prompt after a refusal returns errTokenAbandoned.
func (s *session) askKey(info apps.Info, existing, reuse string) (string, error) {
	stderr := s.e.stderr
	rejected := false
	showKey := textutil.Mask
	showNote := keyNote
	if info.ModelKind == "chat" {
		showKey = func(string) string { return "****" }
		showNote = func(verb, _ string) string { return verb }
	}
	for {
		prompt := tokenPromptWithMask(info.Title, s.provider, s.baseURL, existing, reuse, showKey)
		backHint(stderr)
		line, err := readSecretLine(s.e.stdin, stderr, s.in, prompt, showNote, true)
		if err != nil {
			if rejected && errors.Is(err, io.EOF) {
				return "", errTokenAbandoned
			}
			return "", err
		}
		if backCommand(line) {
			return "", errBack
		}
		var key string
		switch {
		case line == "" && existing != "":
			key = existing
			fmt.Fprintln(stderr, showNote(ui("Kept", "已保留"), existing))
		case line == "" && reuse != "":
			key = reuse
			fmt.Fprintln(stderr, showNote(ui("Reused", "已沿用"), reuse))
		case line == "":
			fmt.Fprintln(stderr, ui("The token is empty. Enter it again.", "令牌不能为空，请重新输入。"))
			continue
		default:
			key, err = textutil.ValidateKey(line)
			if err != nil {
				fmt.Fprintln(stderr, keyRetryMessage(err))
				continue
			}
		}
		if provider.IsOfficial(s.provider) {
			if err := s.confirmOfficial(key); err != nil {
				if errors.Is(err, errOfficialRejected) {
					fmt.Fprintln(stderr, ui("Enter the token again.", "请重新输入令牌。"))
					if existing == key {
						existing = ""
					}
					if reuse == key {
						reuse = ""
					}
					rejected = true
					continue
				}
				return "", err
			}
			return key, nil
		}
		check, err := s.loadModels(key, info.ID == apps.OpenCode || info.ID == apps.Pi)
		if err != nil {
			return "", err
		}
		if check.Rejected() {
			fmt.Fprintln(stderr, rejectionLine(check))
			fmt.Fprintln(stderr, ui("Enter the token again.", "请重新输入令牌。"))
			if existing == key {
				existing = ""
			}
			if reuse == key {
				reuse = ""
			}
			rejected = true
			continue
		}
		return key, nil
	}
}

// loadModels fetches the model list for key once per session. A 401 or 403
// is returned as the check. Any other failure ends the wizard, except that
// a custom gateway URL can be typed again before the first list loads.
func (s *session) loadModels(key string, allowManual bool) (gateway.Check, error) {
	for {
		if _, ok := s.catalogs[key]; ok {
			return gateway.Check{OK: true}, nil
		}
		fmt.Fprintln(s.e.stderr, ui(
			fmt.Sprintf("Fetching models from %s ...", s.baseURL),
			fmt.Sprintf("正在从 %s 获取模型列表……", s.baseURL),
		))
		models, check, err := fetchModels(s.baseURL, key, 30*time.Second)
		if err == nil {
			s.catalogs[key] = models
			fmt.Fprintln(s.e.stderr, ui(fmt.Sprintf("%d models.", len(models)), fmt.Sprintf("共 %d 个模型。", len(models))))
			fmt.Fprintln(s.e.stderr)
			return check, nil
		}
		if check.Rejected() {
			return check, nil
		}
		fmt.Fprintln(s.e.stderr, ui("Could not list models: ", "无法获取模型列表：")+localHint(check))
		if allowManual {
			return check, nil
		}
		if !s.custom || len(s.catalogs) > 0 {
			if s.priorWrite {
				return check, fmt.Errorf("%s", ui("could not list models from "+s.baseURL, "无法从 "+s.baseURL+" 获取模型列表"))
			}
			return check, fmt.Errorf("%s", ui(
				"could not list models from "+s.baseURL+". Nothing was written.",
				"无法从 "+s.baseURL+" 获取模型列表，没有写入任何文件。",
			))
		}
		base, err := s.reenterGateway()
		if err != nil {
			return check, err
		}
		s.baseURL = base
	}
}

func (s *session) reenterGateway() (string, error) {
	prompt := ui(
		fmt.Sprintf("Gateway URL (Enter to try %s again): ", s.baseURL),
		fmt.Sprintf("网关地址（直接回车重试 %s）：", s.baseURL),
	)
	for {
		line, err := readLine(s.in, s.e.stderr, prompt)
		if err != nil {
			return "", err
		}
		if line == "" {
			return s.baseURL, nil
		}
		if _, err := gateway.ParseBase(line); err != nil {
			fmt.Fprintln(s.e.stderr, baseURLError(err))
			continue
		}
		return line, nil
	}
}

// profile turns the answers into the profile and write request.
func (s *session) profile(choices []choice) (store.Profile, apply.Request) {
	e := s.e
	name := "default"
	label := "DeepRouter"
	if e.state.Active != "" {
		name = e.state.Active
		if existing, ok := e.state.Find(name); ok && existing.Label != "" {
			label = existing.Label
		}
	}
	label = providerLabel(label, s.provider)
	prof := store.Profile{
		Name:     name,
		Label:    label,
		BaseURL:  s.baseURL,
		Provider: s.provider,
		APIKey:   choices[0].key,
		WireAPI:  s.wire,
	}
	req := apply.Request{AppsExplicit: true}
	for _, c := range choices {
		set := c.model != "" && !c.clear
		switch c.id {
		case apps.ClaudeCode:
			req.TouchClaude = true
			req.SetClaudeModel, req.ClearClaudeModel = set, c.clear
			prof.ClaudeModel = c.model
			req.ClaudeKey = c.key
			if c.key != prof.APIKey {
				prof.ClaudeKey = c.key
			}
		case apps.ClaudeDesktop:
			req.TouchDesktop = true
			req.SetDesktopModel, req.ClearDesktopModel = set, c.clear
			prof.DesktopModel = c.model
			req.DesktopKey = c.key
			if c.key != prof.APIKey {
				prof.DesktopKey = c.key
			}
		case apps.Codex:
			req.TouchCodex = true
			// Option 1 leaves an existing root model line in place.
			if c.clear || c.model == "" {
				req.SetCodexModel, req.ClearCodexModel = false, false
				prof.CodexModel = ""
			} else {
				req.SetCodexModel, req.ClearCodexModel = true, false
				prof.CodexModel = c.model
			}
			req.CodexKey = c.key
			if c.key != prof.APIKey {
				prof.CodexKey = c.key
			}
		case apps.Grok:
			req.TouchGrok = true
			req.SetGrokModel, req.ClearGrokModel = set, c.clear
			prof.GrokModel = c.model
			req.GrokKey = c.key
			if c.key != prof.APIKey {
				prof.GrokKey = c.key
			}
		case apps.WorkBuddy:
			req.TouchWorkBuddy = true
			req.WorkBuddyModel = c.model
			req.WorkBuddyKey = c.key
			prof.WorkBuddyModel = c.model
			if c.key != prof.APIKey {
				prof.WorkBuddyKey = c.key
			}
		case apps.Antigravity:
			req.TouchAntigravity = true
			req.SetAntigravityModel, req.ClearAntigravityModel = set, c.clear
			prof.AntigravityModel = c.model
			req.AntigravityKey = c.key
			if c.key != prof.APIKey {
				prof.AntigravityKey = c.key
			}
		case apps.OpenCode:
			req.TouchOpenCode = true
			prof.OpenCodeModel = c.model
			prof.OpenCodeProtocol = c.protocol
			if c.key != prof.APIKey {
				prof.OpenCodeKey = c.key
			}
		case apps.Pi:
			req.TouchPi = true
			prof.PiModel = c.model
			prof.PiProtocol = c.protocol
			if c.key != prof.APIKey {
				prof.PiKey = c.key
			}
		}
	}
	return prof, req
}

// cancelled ends the wizard after a prompt returned err. Nothing has been
// written yet. End of input (Ctrl-D) exits 2 and Ctrl-C exits 130.
// Ctrl-D on the token re-prompt after a rejection is handled earlier
// and exits 1.
func (e env) cancelled(err error, prior ...bool) (int, error) {
	line := cancelledLine()
	if len(prior) != 0 && prior[0] {
		line = ui("Cancelled. Earlier saves remain.", "已取消。之前的保存仍然有效。")
	}
	switch {
	case errors.Is(err, errInterrupted):
		fmt.Fprintln(e.stderr, line)
		return 130, nil
	case errors.Is(err, io.EOF):
		fmt.Fprintln(e.stderr, line)
		return 2, nil
	}
	return 2, err
}

func rolledBackLine() string {
	return ui("Rolled back the files just written.", "已撤销刚才的写入。")
}

// keyNote is the line after a token is kept or reused: Kept (sk-****abcd, 51 chars).
func keyNote(verb, key string) string {
	if promptLocaleZH() {
		return verb + "（" + maskConfirm(key) + "）"
	}
	return verb + " (" + maskConfirm(key) + ")"
}

func (e env) activeProfile() (store.Profile, bool) {
	if e.state.Active == "" {
		return store.Profile{}, false
	}
	return e.state.Find(e.state.Active)
}

func readClaudeKey(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var doc struct {
		Env map[string]any `json:"env"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return ""
	}
	v, ok := doc.Env["ANTHROPIC_AUTH_TOKEN"].(string)
	if !ok {
		return ""
	}
	return v
}

func readCodexKeyFor(path, providerID, baseURL string) string {
	text := readText(path)
	id := provider.NormalizeID(providerID)
	if codex.ActiveProvider(text) != id {
		return ""
	}
	auth := codex.ReadAuth(text)
	if id == provider.CustomID && !provider.SameKeySource(id, auth.BaseURL, id, baseURL) {
		return ""
	}
	return auth.BearerToken
}

func readGrokKeyFor(path, providerID, baseURL string) string {
	text := readText(path)
	id := provider.NormalizeID(providerID)
	if grok.ActiveSection(text) != id {
		return ""
	}
	if id == provider.CustomID && !provider.SameKeySource(id, grok.ReadBaseURL(text), id, baseURL) {
		return ""
	}
	return grok.ReadAPIKey(text)
}

func readShellKey(e env) string {
	if e.userEnv {
		st := userenv.Active()
		if st == nil {
			return ""
		}
		v, ok, err := st.Get("DEEPROUTER_API_KEY")
		if err != nil || !ok {
			return ""
		}
		return v
	}
	b, err := os.ReadFile(e.layout.RCFile)
	if err != nil {
		return ""
	}
	v, ok := shellrc.Lookup(string(b), "DEEPROUTER_API_KEY")
	if !ok {
		return ""
	}
	return v
}

// limitPrograms drops apps whose route this provider does not expose.
// A preset with no route table, including a custom URL, keeps every app.
func limitPrograms(providerID string, ids []apps.ID, w io.Writer, zh bool) ([]apps.ID, error) {
	var kept []apps.ID
	for _, id := range ids {
		prog, ok := programExposed(providerID, id)
		if ok && !prog.Exposed {
			info, _ := apps.ByID(id)
			fmt.Fprintln(w, skipProgramLine(zh, provider.DisplayName(providerID), info.Title, prog.Route))
			continue
		}
		kept = append(kept, id)
	}
	if len(ids) > 0 && len(kept) == 0 {
		return nil, fmt.Errorf("no programs left to configure")
	}
	return kept, nil
}

func skipProgramLine(zh bool, site, title, route string) string {
	if zh {
		return fmt.Sprintf("%s 不提供 %s，已跳过 %s。", site, route, title)
	}
	return fmt.Sprintf("%s does not expose %s, so %s is skipped.", site, route, title)
}

// programExposed is replaced in tests that simulate a missing route.
var programExposed = provider.ProgramFor

func codexWireFor(providerID string) string {
	if wire, force := provider.CodexWire(providerID); force {
		return wire
	}
	return "responses"
}

// imageSkillRow is the Image Skill row withImage adds after the programs.
// It is not an apps.ID in apps.Catalog, so setup --apps and the Skill
// targets never see it.
const imageSkillRow apps.ID = "image-skill"

// promptPrograms returns the programs to configure, and image when the
// optional Image Skill row (offered only withImage) was chosen. Enter is
// Codex / ChatGPT only.
func promptPrograms(in *bufio.Reader, stderr io.Writer, zh, withImage bool, current ...apps.ID) ([]apps.ID, bool, error) {
	rows := programMenuRows(withImage)
	for {
		printProgramMenu(stderr, rows, true, menuWidth(stderr))
		line, err := readLine(in, stderr, indexedPrompt(programsPrompt(zh), rows, current))
		if err != nil {
			return nil, false, err
		}
		if line == "0" {
			return nil, false, errMenuExit
		}
		if mixedMenuZero(line, stderr) {
			continue
		}
		defaults := current
		if len(defaults) == 0 {
			defaults = apps.DefaultIDs()
		}
		selection, err := apps.ParseIndexed(line, rows, defaults)
		if err != nil {
			fmt.Fprintln(stderr, programSelectError(err))
			continue
		}
		image := apps.Contains(selection, imageSkillRow)
		writable := apps.WritableOnly(selection)
		if image {
			return writable, true, nil
		}
		if len(writable) == 0 {
			if zh {
				fmt.Fprintln(stderr, "这次选择里没有可配置的程序。请至少选一个。")
			} else {
				fmt.Fprintln(stderr, "No configurable programs in that selection. Choose at least one.")
			}
			continue
		}
		return writable, false, nil
	}
}

func writablePrograms() []apps.Info {
	var out []apps.Info
	for _, info := range apps.Catalog() {
		if info.Writable {
			out = append(out, info)
		}
	}
	if len(out) == 0 {
		return apps.Catalog()
	}
	return out
}

func programsPrompt(zh bool) string {
	if zh {
		return "程序 [1]: "
	}
	return "Programs [1]: "
}

func chooseProgramsIntro(zh bool) string {
	if zh {
		return "选择要配置的程序。直接回车只配置 Codex / ChatGPT。"
	}
	return "Choose which programs to configure. Press Enter for Codex / ChatGPT."
}

func chooseProgramsExample(zh bool) string {
	if zh {
		return "多选示例：1,2（英文逗号、中文逗号、顿号或空格都可以分隔）"
	}
	return "Example: 1,2"
}

func readAntigravityKey(e env) string {
	if e.userEnv {
		st := userenv.Active()
		if st == nil {
			return ""
		}
		v, ok, err := st.Get("GEMINI_API_KEY")
		if err != nil || !ok {
			return ""
		}
		return v
	}
	b, err := os.ReadFile(e.layout.RCFile)
	if err != nil {
		return ""
	}
	v, ok := shellrc.Lookup(string(b), "GEMINI_API_KEY")
	if !ok {
		return ""
	}
	return v
}

// tokenPrompt names the site where the token is created.
// A preset uses its official host, not an overridden base URL.
// A custom gateway shows the URL the token is for.
// reuse is a key chosen earlier in this session. It is offered only when
// this program has no saved key of its own.
func tokenPrompt(program, providerID, baseURL, existing, reuse string) string {
	return tokenPromptWithMask(program, providerID, baseURL, existing, reuse, textutil.Mask)
}

func tokenPromptWithMask(program, providerID, baseURL, existing, reuse string, maskKey func(string) string) string {
	if existing == "" && reuse != "" {
		if promptLocaleZH() {
			return fmt.Sprintf("%s 令牌（直接回车沿用 %s）：", program, maskKey(reuse))
		}
		return fmt.Sprintf("%s token (Enter to reuse %s): ", program, maskKey(reuse))
	}
	host := provider.TokenHost(providerID, baseURL)
	mask := ""
	if existing != "" {
		mask = " [" + maskKey(existing) + "]"
	}
	if provider.NormalizeID(providerID) == provider.CustomID {
		shown := customGatewayLabel(baseURL)
		if promptLocaleZH() {
			if program == "" {
				return fmt.Sprintf("请输入该网关的令牌（%s）%s：", shown, mask)
			}
			return fmt.Sprintf("请输入该网关的令牌（%s），用于 %s%s：", shown, program, mask)
		}
		if program == "" {
			return fmt.Sprintf("Enter the gateway token (%s)%s: ", shown, mask)
		}
		return fmt.Sprintf("Enter the gateway token (%s) for %s%s: ", shown, program, mask)
	}
	if promptLocaleZH() {
		lead := zhTokenLead(provider.PromptName(providerID, true))
		if program == "" {
			return fmt.Sprintf("%s（在 %s 创建）%s：", lead, host, mask)
		}
		return fmt.Sprintf("%s（在 %s 创建），用于 %s%s：", lead, host, program, mask)
	}
	name := provider.DisplayName(providerID)
	if program == "" {
		return fmt.Sprintf("Enter the %s token (create one at %s)%s: ", name, host, mask)
	}
	return fmt.Sprintf("Enter the %s token (create one at %s) for %s%s: ", name, host, program, mask)
}

// customGatewayLabel is the URL the user will call, without a trailing slash.
// An IP and port stay intact so the hint is not "create a token at 127.0.0.1".
func customGatewayLabel(baseURL string) string {
	baseURL = strings.TrimSpace(baseURL)
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		return gateway.DefaultBaseURL
	}
	return baseURL
}

func zhTokenLead(name string) string {
	if name == "自定义网关" {
		return "请输入" + name + "的令牌"
	}
	return "请输入 " + name + " 的令牌"
}

func keyPrompt(existing string) string {
	return tokenPrompt("", provider.Default().ID, provider.Default().BaseURL, existing, "")
}

func existingAppKey(e env, id apps.ID, providerID, baseURL string) string {
	prov := provider.NormalizeID(providerID)
	var candidates []string
	switch id {
	case apps.ClaudeCode:
		if prov == provider.Default().ID {
			candidates = append(candidates, readClaudeKey(e.layout.ClaudePath))
		}
	case apps.ClaudeDesktop:
		if prov == provider.Default().ID {
			candidates = append(candidates, claudedesktop.ReadAPIKey(e.layout.DesktopLibrary))
		}
	case apps.Codex:
		candidates = append(candidates, readCodexKeyFor(e.layout.CodexPath, prov, baseURL))
	case apps.Grok:
		candidates = append(candidates, readGrokKeyFor(e.layout.GrokPath, prov, baseURL))
	case apps.Antigravity:
		if prov == provider.Default().ID {
			candidates = append(candidates, readAntigravityKey(e))
		}
	}
	if p, ok := e.activeProfile(); ok && provider.SameKeySource(p.Provider, p.BaseURL, prov, baseURL) {
		candidates = append(candidates, p.KeyFor(string(id)))
	}
	if prov == provider.Default().ID {
		candidates = append(candidates, readShellKey(e), os.Getenv("DEEPROUTER_API_KEY"))
	}
	for _, candidate := range candidates {
		key, err := textutil.ValidateKey(candidate)
		if err == nil {
			return key
		}
	}
	return ""
}

// gatewayPrompt is the interactive base-URL question.
const gatewayPrompt = "Gateway URL (Enter for https://deeprouter.top, or any compatible endpoint):"

const gatewayPromptZH = "网关地址（直接回车使用 https://deeprouter.top，或填写其他兼容接口）："

const clientDefaultModelEN = "Do not set a model (use the client default)"
const clientDefaultModelZH = "不指定模型（使用客户端默认）"

func promptGateway(in *bufio.Reader, stderr io.Writer, terminal bool, emptyDefault string) (string, error) {
	prompt := gatewayPrompt
	if terminal && promptLocaleZH() {
		prompt = gatewayPromptZH
	}
	if strings.TrimSpace(emptyDefault) == "" {
		emptyDefault = gateway.DefaultBaseURL
	} else if emptyDefault != gateway.DefaultBaseURL {
		prompt = ui(fmt.Sprintf("Gateway URL (Enter keeps %s): ", emptyDefault), fmt.Sprintf("网关地址（回车保留 %s）：", emptyDefault))
	}
	for {
		line, err := readBackLine(in, stderr, prompt)
		if err != nil {
			return "", err
		}
		base := strings.TrimSpace(line)
		if base == "" {
			base = emptyDefault
		}
		if _, err := gateway.ParseBase(base); err != nil {
			fmt.Fprintln(stderr, baseURLError(err))
			if !terminal {
				return "", err
			}
			continue
		}
		return base, nil
	}
}

func clientDefaultModelLabel(zh bool) string {
	if zh {
		return clientDefaultModelZH
	}
	return clientDefaultModelEN
}

// modelChoiceLabel is option 1. kept names a Codex model line that Enter
// leaves in place. An empty kept is the client default.
func modelChoiceLabel(zh bool, kept string) string {
	if strings.TrimSpace(kept) == "" {
		return clientDefaultModelLabel(zh)
	}
	if zh {
		return "保留已有模型 " + kept
	}
	return "Keep the existing model " + kept
}

// modelMustBeConcrete is true for Grok Build. That picker has no
// "use the client default" row. Enter selects the newest listed model,
// and an empty list requires a typed id.
func modelMustBeConcrete(kind string) bool {
	return kind == "grok" || kind == "chat"
}

func workbuddyModels(models []gateway.Model) []gateway.Model {
	filtered := make([]gateway.Model, 0, len(models))
	for _, model := range models {
		if !strings.Contains(strings.ToLower(model.ID), "image") {
			filtered = append(filtered, model)
		}
	}
	return filtered
}

func (e env) pickModel(in *bufio.Reader, label, kind string, models []gateway.Model, zh bool, kept string, current ...choice) (string, bool, error) {
	stderr := e.stderr
	matched := gateway.CatalogIDs(models, kind)
	concrete := modelMustBeConcrete(kind)
	newest := ""
	if len(matched) > 0 {
		newest = matched[0]
	}
	switch {
	case len(matched) == 0 && concrete:
		fmt.Fprintln(stderr, ui("No matching models were listed. Enter a model id.", "没有匹配的模型，请输入模型 id。"))
	case concrete && zh:
		fmt.Fprintf(stderr, "%s 模型（直接回车选择 %s）：\n", label, newest)
	case concrete:
		fmt.Fprintf(stderr, "%s model (Enter selects %s):\n", label, newest)
	case zh && kept != "":
		fmt.Fprintf(stderr, "%s 模型（直接回车保留已有模型 %s）：\n", label, kept)
	case kept != "":
		fmt.Fprintf(stderr, "%s model (Enter keeps the existing model %s):\n", label, kept)
	case zh:
		fmt.Fprintf(stderr, "%s 模型（直接回车不指定模型，使用客户端默认）：\n", label)
	default:
		fmt.Fprintf(stderr, "%s model (Enter does not set a model; the client keeps its own default):\n", label)
	}
	number := 2
	if !concrete {
		fmt.Fprintf(stderr, "  1) %s\n", modelChoiceLabel(zh, kept))
	} else {
		number = 1
	}
	for i, id := range matched {
		fmt.Fprintf(stderr, "  %d) %s\n", i+number, id)
	}
	fmt.Fprintln(stderr, ui("  Or type another model id.", "  也可以输入其他模型 id。"))
	ask := fmt.Sprintf("%s model [1]: ", label)
	if zh {
		ask = fmt.Sprintf("%s 模型 [1]: ", label)
	}
	if concrete && len(matched) == 0 {
		ask = fmt.Sprintf("%s model: ", label)
		if zh {
			ask = fmt.Sprintf("%s 模型: ", label)
		}
	}
	for {
		if len(current) > 0 {
			label := current[0].model
			if label == "" {
				label = modelChoiceLabel(zh, kept)
			}
			fmt.Fprintln(stderr, ui("Enter keeps the current model choice: ", "回车保留当前模型选项：")+label)
		}
		line, err := e.readModelLine(in, ask)
		if err != nil {
			return "", false, err
		}
		if line == "" && len(current) > 0 {
			return current[0].model, current[0].clear, nil
		}
		model, clear, err := chooseListed(line, matched, concrete)
		if err != nil {
			fmt.Fprintln(stderr, modelRetryMessage(err))
			continue
		}
		return model, clear, nil
	}
}

func chooseListed(answer string, ids []string, concrete bool) (string, bool, error) {
	answer = strings.TrimSpace(answer)
	if concrete && strings.EqualFold(answer, "default") {
		return "", false, errModelRequired
	}
	if !concrete && (answer == "" || answer == "1" || strings.EqualFold(answer, "default")) {
		return "", true, nil
	}
	if concrete && answer == "" {
		if len(ids) == 0 {
			return "", false, errModelRequired
		}
		return ids[0], false, nil
	}
	if n, err := strconv.Atoi(answer); err == nil && answer != "0" {
		if concrete {
			if n < 1 || n > len(ids) {
				return "", false, fmt.Errorf("model %d is out of range", n)
			}
			return ids[n-1], false, nil
		}
		if n < 2 || n > len(ids)+1 {
			return "", false, fmt.Errorf("model %d is out of range", n)
		}
		return ids[n-2], false, nil
	}
	if err := validateModelID(answer); err != nil {
		return "", false, err
	}
	return answer, false, nil
}

var errModelRequired = errors.New("a model id is required")

func plausibleModelID(s string) bool {
	switch strings.ToLower(s) {
	case "n", "y", "no", "yes", "q", "quit":
		return false
	}
	if len([]rune(s)) >= 4 {
		return true
	}
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == '-' || r == '.' || r == '_' {
			return true
		}
	}
	return false
}

// announceWrite lists the files and says a backup can undo the write.
// It does not ask. The wizard and setup both write after this line.
func announceWrite(stderr io.Writer, e env, prof store.Profile, req apply.Request) {
	fmt.Fprintln(stderr, ui("These files will be modified:", "将修改这些文件："))
	for _, path := range filesToTouch(e, prof, req) {
		fmt.Fprintf(stderr, "  %s\n", path)
	}
	fmt.Fprintln(stderr, ui(
		"A backup is saved first. Undo with: deeprouter restore",
		"修改前会留下备份。撤销请运行：deeprouter restore",
	))
}

// filesToTouch is writePaths for display. The Windows user environment is
// shown as HKCU\Environment rather than deeprouter's record of it.
func filesToTouch(e env, prof store.Profile, req apply.Request) []string {
	record := ""
	if e.userEnv {
		record = userenv.RecordPath(e.layout.ConfigDir)
	}
	var out []string
	for _, path := range e.writePaths(prof, req) {
		if record != "" && path == record {
			out = append(out, userenv.Location)
			continue
		}
		out = append(out, e.show(path))
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// zhUI reports whether output is Simplified Chinese; see promptLocaleZH.
func zhUI() bool {
	return promptLocaleZH()
}

func providerFromEnv() (provider.Preset, bool, error) {
	env := strings.TrimSpace(os.Getenv(provider.EnvProvider))
	if env == "" {
		return provider.Preset{}, false, nil
	}
	p, err := provider.Parse(env)
	if err != nil {
		return provider.Preset{}, false, err
	}
	return p, true, nil
}

func platformDefault(list []provider.Preset) (int, error) {
	p, explicit, err := providerFromEnv()
	if err != nil || !explicit {
		return 1, err
	}
	for i, item := range list {
		if item.ID == p.ID {
			return i + 1, nil
		}
	}
	return 1, nil
}

// uiLang is set by --lang or DEEPROUTER_LANG. Empty follows the locale,
// and the default UI is Simplified Chinese.
var uiLang string

func setUILang(v string) error {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "zh", "zh-cn", "zh_cn", "zh-hans":
		uiLang = "zh"
		return nil
	case "en", "en-us", "en_us", "en-gb", "en_gb":
		uiLang = "en"
		return nil
	default:
		return fmt.Errorf("language must be zh or en")
	}
}

func ui(en, zh string) string {
	if promptLocaleZH() {
		return zh
	}
	return en
}

// promptLocaleZH is Simplified Chinese unless the locale is clearly English
// or --lang en / DEEPROUTER_LANG=en is set. LC_ALL wins over LANG.
// C, POSIX, and an empty locale are not English, so they stay Chinese.
func promptLocaleZH() bool {
	switch uiLang {
	case "en":
		return false
	case "zh":
		return true
	}
	loc := strings.TrimSpace(os.Getenv("LC_ALL"))
	if loc == "" {
		loc = os.Getenv("LANG")
	}
	return !localeIsEnglish(loc)
}

func localeIsEnglish(loc string) bool {
	loc = strings.ToLower(strings.TrimSpace(loc))
	if i := strings.IndexAny(loc, ".@"); i >= 0 {
		loc = loc[:i]
	}
	return loc == "en" || strings.HasPrefix(loc, "en_") || strings.HasPrefix(loc, "en-")
}

func promptPlatform(in *bufio.Reader, stderr io.Writer, zh bool, clients []apps.ID, current ...string) (string, bool, error) {
	list := provider.ForClients(clients)
	def, err := platformDefault(list)
	if err != nil {
		return "", false, err
	}
	if len(current) != 0 {
		def = presetDefault(list, def, current[0])
	}
	intro := "Choose a platform for the selected programs. Press Enter for the default."
	word := "Platform"
	if zh {
		intro = "选择这些程序使用的平台。直接回车使用默认项。"
		word = "平台"
	}
	p, custom, err := choosePreset(in, stderr, zh, list, def, intro, word)
	switch {
	case err != nil:
		return "", false, err
	case custom:
		return provider.CustomID, true, nil
	}
	return p.ID, false, nil
}

// choosePreset lists presets as "n) Name  URL", then the custom gateway
// entry, and reads a number. def is the 1-based Enter choice. The tool
// wizard and the image Skill address share it, so names and URLs come from
// the same provider table.
func choosePreset(in *bufio.Reader, stderr io.Writer, zh bool, list []provider.Preset, def int, intro, word string) (provider.Preset, bool, error) {
	last := len(list) + 1
	custom := "Custom base URL"
	defMark := " (default)"
	outOfRange := word + " %d is out of range"
	badChoice := fmt.Sprintf("Choose a number from 1 to %d.", last)
	if word == "Platform" {
		outOfRange = "platform %d is out of range"
	}
	if zh {
		custom = "自定义网关地址"
		defMark = "（默认）"
		outOfRange = word + " %d 超出范围"
		badChoice = fmt.Sprintf("请选择 1 到 %d。", last)
	}
	for {
		fmt.Fprintln(stderr, intro)
		for i, p := range list {
			mark := ""
			if i+1 == def {
				mark = defMark
			}
			fmt.Fprintf(stderr, "  %d) %s  %s%s\n", i+1, p.Name, p.BaseURL, mark)
		}
		mark := ""
		if def == last {
			mark = defMark
		}
		fmt.Fprintf(stderr, "  %d) %s%s\n", last, custom, mark)
		printMenuZero(stderr, false)
		line, err := readLine(in, stderr, fmt.Sprintf("%s [%d]: ", word, def))
		if err != nil {
			return provider.Preset{}, false, err
		}
		if line == "0" {
			return provider.Preset{}, false, errBack
		}
		if line == "" {
			line = strconv.Itoa(def)
		}
		n, convErr := strconv.Atoi(line)
		if convErr != nil || n < 1 || n > last {
			if convErr != nil {
				fmt.Fprintln(stderr, badChoice)
			} else {
				fmt.Fprintf(stderr, outOfRange+"\n", n)
			}
			continue
		}
		if n == last {
			return provider.Preset{}, true, nil
		}
		return list[n-1], false, nil
	}
}

// readLine prints label and reads one answer. End of input with nothing
// typed, which is Ctrl-D in a terminal, returns io.EOF.
func readLine(in *bufio.Reader, stderr io.Writer, label string) (string, error) {
	fmt.Fprint(stderr, label)
	s, err := in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	s = strings.TrimSpace(s)
	if err != nil && s == "" {
		fmt.Fprintln(stderr)
		return "", io.EOF
	}
	return s, nil
}

func printNextSteps(e env, req apply.Request) {
	fmt.Fprintln(e.stdout, ui("\nNext:", "\n接下来："))
	if req.TouchShell || req.TouchAntigravity {
		if e.userEnv {
			fmt.Fprintln(e.stdout, ui("Open a new terminal to pick up the user environment variables.", "打开一个新终端以使用用户环境变量。"))
		} else {
			fmt.Fprintln(e.stdout, sourceHint(e.layout.Shell, e.show(e.layout.RCFile)))
		}
	}
	if req.TouchClaude {
		fmt.Fprintln(e.stdout, cliRunLine(false, "claude"))
	}
	if req.TouchCodex {
		fmt.Fprintln(e.stdout, cliRunLine(req.TouchClaude, "codex"))
	}
	if req.TouchGrok {
		fmt.Fprintln(e.stdout, cliRunLine(false, "grok"))
	}
	if req.TouchAntigravity {
		fmt.Fprintln(e.stdout, cliRunLine(false, "agy"))
	}
	if line := reopenHint(req.TouchCodex, req.TouchDesktop, req.TouchShell || req.TouchAntigravity); line != "" {
		fmt.Fprintln(e.stdout, line)
	}
	if req.TouchGrok {
		fmt.Fprintln(e.stdout, ui("Start a new Grok Build session so it reads config.toml.", "新开一个 Grok Build 会话，以便读取 config.toml。"))
	}
	if req.TouchWorkBuddy {
		fmt.Fprintln(e.stdout, ui("Restart WorkBuddy, then select the new model manually in the Custom group. Saving the model does not switch the current selection.", "重启 WorkBuddy，然后在 Custom 分组中手动选择新模型。保存配置不会自动切换当前模型。"))
	}
}

func programMenuRows(withImage bool) []apps.Info {
	rows := writablePrograms()
	for index, info := range rows {
		if info.ID == apps.OpenCode {
			rows[index].Title = "OpenCode CLI / Desktop"
		}
		if promptLocaleZH() {
			rows[index].Note = zhProgramNote(info)
		}
	}
	if withImage {
		rows = append(rows, apps.Info{ID: imageSkillRow, Title: ui("Image Skill", "生图Skill"), Note: ui(
			"optional: install the image Skill, then set its own image address, token, and model",
			"可选：安装生图Skill，并设置它单独使用的生图地址、令牌和模型")})
	}
	return rows
}

func zhProgramNote(info apps.Info) string {
	switch info.ID {
	case apps.Codex:
		if runtime.GOOS == "windows" {
			return `Codex CLI 和 ChatGPT 桌面版共用 %USERPROFILE%\.codex\config.toml`
		}
		return "Codex CLI 和 ChatGPT 桌面版共用 ~/.codex/config.toml"
	case apps.OpenCode:
		if runtime.GOOS == "windows" {
			return `本地共用配置：%USERPROFILE%\.config\opencode\opencode.json(c)`
		}
		return "本地共用配置：~/.config/opencode/opencode.json(c)"
	case apps.ClaudeDesktop:
		if runtime.GOOS == "windows" {
			return info.Note
		}
		return "聊天、Cowork 和 Code 标签（configLibrary）"
	default:
		return info.Note
	}
}

// removedProgramError is the bilingual message for a dropped program id
// (the old "gemini" Gemini CLI host), pointing at antigravity/agy. Other
// errors pass through unchanged.
func removedProgramError(err error) error {
	var removed *apps.RemovedIDError
	if !errors.As(err, &removed) {
		return err
	}
	return fmt.Errorf("%s", ui(
		fmt.Sprintf("program %q was removed: Gemini CLI is replaced by Antigravity CLI. Use \"antigravity\" (alias \"agy\") instead.", removed.Name),
		fmt.Sprintf("程序 %q 已移除：Gemini CLI 已由 Antigravity CLI 取代，请改用 \"antigravity\"（别名 \"agy\"）。", removed.Name),
	))
}

func programSelectError(err error) string {
	if r := removedProgramError(err); r != err {
		return r.Error()
	}
	msg := err.Error()
	if !promptLocaleZH() {
		return msg
	}
	var n int
	if _, scanErr := fmt.Sscanf(msg, "program %d is out of range", &n); scanErr == nil && strings.Contains(msg, "out of range") {
		return fmt.Sprintf("程序 %d 超出范围", n)
	}
	if strings.HasPrefix(msg, "unknown program ") {
		return "未知程序 " + strings.TrimPrefix(msg, "unknown program ")
	}
	if msg == "no programs selected" {
		return "没有选择程序"
	}
	return msg
}

func modelRetryMessage(err error) string {
	msg := err.Error()
	var n int
	outOfRange := false
	if _, scanErr := fmt.Sscanf(msg, "model %d is out of range", &n); scanErr == nil && strings.Contains(msg, "out of range") {
		outOfRange = true
	}
	switch {
	case errors.Is(err, errModelRequired):
		return ui("Grok Build needs a specific model. Enter a listed number or id.", "Grok Build 必须选择一个具体模型。请输入列表中的编号或 id。")
	case errors.Is(err, errModelIDInvalid):
		return ui("That is not a valid model id (a yes/no answer, spaces, or control characters). Enter a listed number, or type a model id.", "这不是有效的模型 id（是 yes/no 之类的回答，或含空格、控制字符）。请输入列表中的编号，或输入模型 id。")
	case outOfRange:
		return ui(fmt.Sprintf("Model %d is out of range. Enter a listed number, a listed id, or press Enter.", n), fmt.Sprintf("模型 %d 超出范围。请输入列表中的编号或 id，或直接回车。", n))
	default:
		return ui("Enter a listed number, a model id, or press Enter.", "请输入列表中的编号或模型 id，或直接回车。")
	}
}

func keyRetryMessage(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "empty"):
		return ui("The token is empty. Enter it again.", "令牌不能为空，请重新输入。")
	case strings.Contains(msg, "single line"):
		return ui("The token must be a single line. Enter it again.", "令牌必须是一行，请重新输入。")
	case strings.Contains(msg, "UTF-8"):
		return ui("The token must be valid UTF-8. Enter it again.", "令牌必须是有效的 UTF-8，请重新输入。")
	case strings.Contains(msg, "too long"):
		return ui("The token is too long. Enter it again.", "令牌太长，请重新输入。")
	default:
		return ui("That token is not valid. Enter it again.", "令牌无效，请重新输入。")
	}
}

// maskConfirm is "sk-****abcd, 51 chars", or "sk-****abcd，51 个字符" in Chinese.
func maskConfirm(secret string) string {
	s := textutil.MaskConfirm(secret)
	if promptLocaleZH() {
		s = strings.Replace(s, ", ", "，", 1)
		s = strings.Replace(s, " chars", " 个字符", 1)
	}
	return s
}
