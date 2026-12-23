// Package apply writes Claude Code, Codex, Claude Desktop, and shell configuration for one profile.
package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/zfg5118/deeprouter/internal/antigravity"
	"github.com/zfg5118/deeprouter/internal/atomicfile"
	"github.com/zfg5118/deeprouter/internal/backup"
	"github.com/zfg5118/deeprouter/internal/claudedesktop"
	"github.com/zfg5118/deeprouter/internal/clientconfig"
	"github.com/zfg5118/deeprouter/internal/codex"
	"github.com/zfg5118/deeprouter/internal/gateway"
	"github.com/zfg5118/deeprouter/internal/grok"
	"github.com/zfg5118/deeprouter/internal/jsonedit"
	"github.com/zfg5118/deeprouter/internal/provider"
	"github.com/zfg5118/deeprouter/internal/shellrc"
	"github.com/zfg5118/deeprouter/internal/userenv"
	"github.com/zfg5118/deeprouter/internal/workbuddy"
)

// Request describes one setup or switch.
type Request struct {
	ClaudePath string
	CodexPath  string
	RCFile     string
	Shell      string
	// UserEnv, when set, receives the shell variables instead of RCFile.
	// Windows setup uses this for HKCU\Environment.
	UserEnv userenv.Store
	// UserEnvRecord is the file that remembers previous user-environment values.
	UserEnvRecord string
	// DesktopDir is Claude Desktop's local configLibrary. Empty skips it.
	DesktopDir    string
	GrokPath      string
	WorkBuddyPath string
	CodeBuddyPath string
	// AntigravityPath is Antigravity CLI's user settings.json.
	AntigravityPath  string
	OpenCodePath     string
	PiDir            string
	OpenCodeModel    string
	PiModel          string
	OpenCodeProtocol string
	PiProtocol       string
	OpenCodeKey      string
	PiKey            string
	TouchOpenCode    bool
	TouchPi          bool

	BaseURL string
	APIKey  string
	Label   string
	// ProviderID is the config section id (deeprouter, wolfai, linkmesh, or custom).
	// Empty means deeprouter.
	ProviderID  string
	ClaudeModel string
	CodexModel  string
	// DesktopModel overrides ClaudeModel for Claude Desktop when set.
	DesktopModel     string
	GrokModel        string
	WorkBuddyModel   string
	AntigravityModel string
	WireAPI          string

	// Per-app keys override APIKey for that file. Empty uses APIKey.
	ClaudeKey      string
	DesktopKey     string
	CodexKey       string
	GrokKey        string
	WorkBuddyKey   string
	AntigravityKey string

	TouchClaude      bool
	TouchDesktop     bool
	TouchCodex       bool
	TouchGrok        bool
	TouchWorkBuddy   bool
	TouchAntigravity bool
	TouchShell       bool
	// AppsExplicit means TouchDesktop is independent of TouchClaude.
	// Older callers leave it false, and a Claude write still updates DesktopDir.
	AppsExplicit bool

	// SetClaudeModel writes ANTHROPIC_MODEL when ClaudeModel is non-empty.
	// When false, an existing model is left alone.
	// ClearClaudeModel removes a model this tool wrote so the app uses its default.
	SetClaudeModel        bool
	SetDesktopModel       bool
	SetCodexModel         bool
	SetGrokModel          bool
	SetAntigravityModel   bool
	ClearClaudeModel      bool
	ClearDesktopModel     bool
	ClearCodexModel       bool
	ClearGrokModel        bool
	ClearAntigravityModel bool

	Backups backup.Store
}

// Report is what Apply changed.
type Report struct {
	CodexUnelevated bool
	AnthropicBase   string
	OpenAIBase      string
	Changed         []string
	Unchanged       []string
	// DesktopProfile is the Claude Desktop configuration that holds the gateway.
	DesktopProfile string
	// GrokPath is the Grok Build config that holds the gateway.
	GrokPath      string
	WorkBuddyPath string
	// AntigravityPath is the Antigravity CLI settings file that selects the Gemini provider.
	AntigravityPath string
	OpenCodePath    string
	PiDir           string
}

// Apply backs up the files it is about to touch, then writes them.
// A second call with the same inputs does not duplicate keys or blocks.
func Apply(req Request) (Report, error) {
	ep, err := gateway.ParseBase(req.BaseURL)
	if err != nil {
		return Report{}, err
	}
	if req.APIKey == "" {
		return Report{}, fmt.Errorf("API key is empty")
	}
	if req.WireAPI == "" {
		req.WireAPI = "responses"
	}
	label := req.Label
	if label == "" {
		label = provider.DisplayName(req.ProviderID)
	}
	providerID := provider.NormalizeID(req.ProviderID)

	var report Report
	report.AnthropicBase = ep.AnthropicBase
	report.OpenAIBase = ep.OpenAIBase

	type planned struct {
		path    string
		mode    os.FileMode
		keep    bool
		next    []byte
		touch   bool
		private bool
	}
	var plans []planned
	var envRec userenv.Record
	envPlanned := false

	if req.TouchClaude {
		if req.ClaudePath == "" {
			return Report{}, fmt.Errorf("claude settings path is empty")
		}
		cur, err := readOptional(req.ClaudePath)
		if err != nil {
			return Report{}, err
		}
		var updates []jsonedit.KV
		updates = append(updates, claudeEnv(req, ep.AnthropicBase)...)
		if req.ClearClaudeModel {
			updates = append(updates, jsonedit.KV{Key: "ANTHROPIC_MODEL", Delete: true})
		} else if req.SetClaudeModel && req.ClaudeModel != "" {
			updates = append(updates, jsonedit.KV{Key: "ANTHROPIC_MODEL", Value: req.ClaudeModel})
		}
		next, err := jsonedit.SetEnv(cur, updates)
		if err != nil {
			return Report{}, err
		}
		plans = append(plans, planned{path: req.ClaudePath, mode: 0o600, keep: false, next: next, touch: true})
	}

	if req.TouchCodex {
		if req.CodexPath == "" {
			return Report{}, fmt.Errorf("codex config path is empty")
		}
		cur, err := readOptional(req.CodexPath)
		if err != nil {
			return Report{}, err
		}
		model := ""
		if req.SetCodexModel {
			model = req.CodexModel
		}
		sandbox := windowsSandbox()
		report.CodexUnelevated = sandbox == codex.Unelevated
		next, err := codex.Apply(string(cur), codex.Update{
			Model:          model,
			ClearModel:     req.ClearCodexModel,
			WindowsSandbox: sandbox,
			ProviderLabel:  label,
			ProviderID:     providerID,
			BaseURL:        ep.OpenAIBase,
			WireAPI:        req.WireAPI,
			BearerToken:    req.codexKey(),
		})
		if err != nil {
			return Report{}, err
		}
		// The bearer token lives in this file, so it is mode 0600 even when
		// an older config was world-readable.
		plans = append(plans, planned{path: req.CodexPath, mode: 0o600, keep: false, next: []byte(next), touch: true})
	}

	if req.TouchShell || req.TouchAntigravity {
		var pairs []shellrc.Pair
		if req.TouchShell && req.TouchClaude {
			pairs = append(pairs, claudeShell(req, ep.AnthropicBase)...)
			if req.ClearClaudeModel {
				pairs = append(pairs, shellrc.Pair{Key: "ANTHROPIC_MODEL", Drop: true})
			} else if req.SetClaudeModel && req.ClaudeModel != "" {
				pairs = append(pairs, shellrc.Pair{Key: "ANTHROPIC_MODEL", Value: req.ClaudeModel})
			}
		}
		if req.TouchShell && req.TouchCodex {
			pairs = append(pairs, shellrc.Pair{Key: "DEEPROUTER_API_KEY", Value: req.codexKey()})
		}
		if req.TouchAntigravity {
			pairs = append(pairs,
				shellrc.Pair{Key: "GOOGLE_GEMINI_BASE_URL", Value: ep.GeminiBase()},
				shellrc.Pair{Key: "GEMINI_API_KEY", Value: req.antigravityKey()},
			)
		}
		if req.UserEnv != nil {
			if req.UserEnvRecord == "" {
				return Report{}, fmt.Errorf("user environment record path is empty")
			}
			current, err := userenv.Load(req.UserEnvRecord)
			if err != nil && !os.IsNotExist(err) {
				return Report{}, err
			}
			updates := make([]userenv.Update, len(pairs))
			for i, p := range pairs {
				updates[i] = userenv.Update{Key: p.Key, Value: p.Value, Drop: p.Drop}
			}
			envRec, err = userenv.Plan(req.UserEnv, current, updates)
			if err != nil {
				return Report{}, err
			}
			if len(envRec.Values) > 0 || len(envRec.Prior) > 0 || fileExists(req.UserEnvRecord) {
				next, err := envRec.Marshal()
				if err != nil {
					return Report{}, err
				}
				plans = append(plans, planned{path: req.UserEnvRecord, mode: 0o600, keep: false, next: next, touch: true})
				envPlanned = true
			}
		} else {
			if req.RCFile == "" {
				return Report{}, fmt.Errorf("shell startup path is empty")
			}
			cur, err := readOptional(req.RCFile)
			if err != nil {
				return Report{}, err
			}
			shell := req.Shell
			if shell == "" {
				shell = "bash"
			}
			next, err := shellrc.Upsert(string(cur), shell, pairs)
			if err != nil {
				return Report{}, err
			}
			existed := false
			if info, err := os.Stat(req.RCFile); err == nil && info.Mode().IsRegular() {
				existed = true
			}
			mode := os.FileMode(0o644)
			plans = append(plans, planned{path: req.RCFile, mode: mode, keep: existed, next: []byte(next), touch: true})
		}
	}

	if req.writeDesktop() {
		model := req.DesktopModel
		setModel := req.SetDesktopModel
		clearModel := req.ClearDesktopModel
		if !setModel && !clearModel && model == "" {
			model = req.ClaudeModel
			setModel = req.SetClaudeModel
			clearModel = req.ClearClaudeModel
		}
		files, err := claudedesktop.Plan(req.DesktopDir, claudedesktop.Update{
			BaseURL:    ep.AnthropicBase,
			APIKey:     req.desktopKey(),
			Model:      model,
			SetModel:   setModel && !clearModel,
			ClearModel: clearModel,
			Name:       provider.DisplayName(providerID),
			AuthScheme: desktopAuthScheme(providerID),
		})
		if err != nil {
			return Report{}, err
		}
		report.DesktopProfile = files.ProfilePath
		// The API key lives in the profile, so both files are mode 0600.
		plans = append(plans,
			planned{path: files.ProfilePath, mode: 0o600, keep: false, next: files.Profile, touch: true},
			planned{path: files.MetaPath, mode: 0o600, keep: false, next: files.Meta, touch: true},
		)
	}

	if req.TouchGrok {
		if req.GrokPath == "" {
			return Report{}, fmt.Errorf("grok config path is empty")
		}
		cur, err := readOptional(req.GrokPath)
		if err != nil {
			return Report{}, err
		}
		model := ""
		if req.SetGrokModel {
			model = req.GrokModel
		}
		next, err := grok.Apply(string(cur), grok.Update{
			Model:      model,
			ClearModel: req.ClearGrokModel,
			BaseURL:    ep.OpenAIBase,
			APIKey:     req.grokKey(),
			Name:       label,
			SectionID:  providerID,
		})
		if err != nil {
			return Report{}, err
		}
		report.GrokPath = req.GrokPath
		plans = append(plans, planned{path: req.GrokPath, mode: 0o600, keep: false, next: []byte(next), touch: true})
	}
	if req.TouchWorkBuddy {
		if req.WorkBuddyPath == "" {
			return Report{}, fmt.Errorf("WorkBuddy models path is empty")
		}
		endpoint, err := workbuddy.Endpoint(req.BaseURL)
		if err != nil {
			return Report{}, err
		}
		model := workbuddy.Model{ID: req.WorkBuddyModel, Name: label + " · " + req.WorkBuddyModel, Vendor: "Custom", URL: endpoint, APIKey: req.workbuddyKey(), SupportsToolCall: true, SupportsImages: false, SupportsReasoning: workbuddy.SupportsReasoning(req.WorkBuddyModel)}
		for _, file := range []string{req.WorkBuddyPath, req.CodeBuddyPath} {
			if file == "" {
				continue
			}
			if file == req.CodeBuddyPath && !fileExists(file) {
				continue
			}
			cur, err := readOptional(file)
			if err != nil {
				return Report{}, err
			}
			if len(cur) == 0 {
				cur = []byte("[]")
			}
			next, err := workbuddy.Merge(cur, model)
			if err != nil {
				return Report{}, err
			}
			report.WorkBuddyPath = req.WorkBuddyPath
			plans = append(plans, planned{path: file, mode: 0o600, keep: false, next: next, touch: true, private: true})
		}
	}

	if req.TouchAntigravity {
		if req.AntigravityPath == "" {
			return Report{}, fmt.Errorf("antigravity settings path is empty")
		}
		cur, err := readOptional(req.AntigravityPath)
		if err != nil {
			return Report{}, err
		}
		// ClearAntigravityModel (the client default) writes no customModels
		// entry and removes none; modelProvider is written either way.
		next, err := antigravity.Apply(cur, antigravity.Update{
			Model:    req.AntigravityModel,
			SetModel: req.SetAntigravityModel && !req.ClearAntigravityModel,
		})
		if err != nil {
			return Report{}, err
		}
		report.AntigravityPath = req.AntigravityPath
		plans = append(plans, planned{path: req.AntigravityPath, mode: 0o600, keep: false, next: next, touch: true})
	}

	addClientFile := func(path string, update func([]byte) ([]byte, error)) error {
		if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("client configuration must be a regular file")
		} else if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("cannot inspect client configuration file")
		}
		cur, err := readOptional(path)
		if err != nil {
			return err
		}
		next, err := update(cur)
		if err != nil {
			return err
		}
		plans = append(plans, planned{path: path, mode: 0o600, next: next, private: true})
		return nil
	}
	if req.TouchOpenCode {
		if req.OpenCodePath == "" || req.OpenCodeModel == "" {
			return Report{}, fmt.Errorf("OpenCode requires a path and a concrete model ID")
		}
		conn := clientconfig.Connection{ID: providerID, Name: label, BaseURL: req.BaseURL, Key: req.OpenCodeKey, Model: req.OpenCodeModel, Protocol: req.OpenCodeProtocol}
		if conn.Key == "" {
			conn.Key = req.APIKey
		}
		if err := addClientFile(req.OpenCodePath, func(doc []byte) ([]byte, error) {
			return clientconfig.OpenCode(req.OpenCodePath, doc, conn)
		}); err != nil {
			return Report{}, err
		}
		report.OpenCodePath = req.OpenCodePath
	}
	if req.TouchPi {
		if req.PiDir == "" || req.PiModel == "" {
			return Report{}, fmt.Errorf("Pi requires an agent directory and a concrete model ID")
		}
		conn := clientconfig.Connection{ID: providerID, Name: label, BaseURL: req.BaseURL, Key: req.PiKey, Model: req.PiModel, Protocol: req.PiProtocol}
		if conn.Key == "" {
			conn.Key = req.APIKey
		}
		for _, name := range []string{clientconfig.PiModels, clientconfig.PiAuth, clientconfig.PiSettings} {
			if err := addClientFile(filepath.Join(req.PiDir, name), func(doc []byte) ([]byte, error) {
				return clientconfig.Pi(doc, name, conn)
			}); err != nil {
				return Report{}, err
			}
		}
		report.PiDir = req.PiDir
	}

	needsWrite := func(p planned) (bool, error) {
		cur, err := readOptional(p.path)
		if err != nil || string(cur) != string(p.next) {
			return true, err
		}
		if p.private && runtime.GOOS != "windows" {
			info, err := os.Stat(p.path)
			return err == nil && info.Mode().Perm() != p.mode, err
		}
		return false, nil
	}
	var changing []string
	workBuddyOriginals := map[string]fileSnapshot{}
	if req.TouchWorkBuddy {
		for _, path := range []string{req.WorkBuddyPath, req.CodeBuddyPath} {
			if path == "" {
				continue
			}
			state, err := snapshot(path)
			if err != nil {
				return Report{}, err
			}
			workBuddyOriginals[path] = state
		}
	}
	for _, p := range plans {
		change, err := needsWrite(p)
		if err != nil {
			return Report{}, err
		}
		if !change {
			report.Unchanged = append(report.Unchanged, p.path)
			continue
		}
		changing = append(changing, p.path)
	}
	for _, path := range changing {
		if err := req.Backups.EnsureOriginal(path); err != nil {
			return Report{}, err
		}
	}
	if _, err := req.Backups.SaveHistory(changing); err != nil {
		return Report{}, err
	}
	for _, p := range plans {
		change, err := needsWrite(p)
		if err != nil {
			return Report{}, err
		}
		if !change {
			continue
		}
		if err := atomicfile.Write(p.path, p.next, p.mode, p.keep); err != nil {
			if _, ok := workBuddyOriginals[p.path]; ok {
				var rollbackErr error
				for path, state := range workBuddyOriginals {
					if restoreErr := restoreSnapshot(path, state); restoreErr != nil && rollbackErr == nil {
						rollbackErr = restoreErr
					}
				}
				if rollbackErr != nil {
					return Report{}, fmt.Errorf("write %s: %v; WorkBuddy rollback failed: %w", p.path, err, rollbackErr)
				}
			}
			return Report{}, err
		}
		report.Changed = append(report.Changed, p.path)
	}
	if envPlanned {
		changed, err := userenv.ApplyValues(req.UserEnv, envRec)
		if err != nil {
			return Report{}, err
		}
		if changed {
			report.Unchanged = removePath(report.Unchanged, req.UserEnvRecord)
			if !containsPath(report.Changed, req.UserEnvRecord) {
				report.Changed = append(report.Changed, req.UserEnvRecord)
			}
		}
	}
	return report, nil
}

type fileSnapshot struct {
	data   []byte
	mode   os.FileMode
	exists bool
}

func snapshot(path string) (fileSnapshot, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return fileSnapshot{}, nil
	}
	if err != nil {
		return fileSnapshot{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fileSnapshot{}, err
	}
	return fileSnapshot{data: data, mode: info.Mode().Perm(), exists: true}, nil
}

func restoreSnapshot(path string, state fileSnapshot) error {
	if !state.exists {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	mode := state.mode
	if mode == 0 {
		mode = 0o600
	}
	return atomicfile.Write(path, state.data, mode, false)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func containsPath(paths []string, path string) bool {
	for _, item := range paths {
		if item == path {
			return true
		}
	}
	return false
}

func removePath(paths []string, path string) []string {
	var out []string
	for _, item := range paths {
		if item != path {
			out = append(out, item)
		}
	}
	return out
}

func (req Request) writeDesktop() bool {
	if req.DesktopDir == "" {
		return false
	}
	if req.AppsExplicit {
		return req.TouchDesktop
	}
	return req.TouchClaude
}

// officialAnthropic reports the Anthropic preset, whose API keys use
// x-api-key. DeepRouter, WolfAI, LinkMesh, and a custom URL stay on the
// bearer token those gateways already accept.
func officialAnthropic(providerID string) bool {
	return provider.NormalizeID(providerID) == "anthropic"
}

func claudeEnv(req Request, base string) []jsonedit.KV {
	if officialAnthropic(req.ProviderID) {
		return []jsonedit.KV{
			{Key: "ANTHROPIC_BASE_URL", Value: base},
			{Key: "ANTHROPIC_API_KEY", Value: req.claudeKey()},
			{Key: "ANTHROPIC_AUTH_TOKEN", Delete: true},
		}
	}
	return []jsonedit.KV{
		{Key: "ANTHROPIC_BASE_URL", Value: base},
		{Key: "ANTHROPIC_AUTH_TOKEN", Value: req.claudeKey()},
	}
}

func claudeShell(req Request, base string) []shellrc.Pair {
	if officialAnthropic(req.ProviderID) {
		return []shellrc.Pair{
			{Key: "ANTHROPIC_BASE_URL", Value: base},
			{Key: "ANTHROPIC_API_KEY", Value: req.claudeKey()},
			{Key: "ANTHROPIC_AUTH_TOKEN", Drop: true},
		}
	}
	return []shellrc.Pair{
		{Key: "ANTHROPIC_BASE_URL", Value: base},
		{Key: "ANTHROPIC_AUTH_TOKEN", Value: req.claudeKey()},
	}
}

func desktopAuthScheme(providerID string) string {
	if officialAnthropic(providerID) {
		return "x-api-key"
	}
	return "bearer"
}

func (req Request) claudeKey() string      { return firstKey(req.ClaudeKey, req.APIKey) }
func (req Request) desktopKey() string     { return firstKey(req.DesktopKey, req.APIKey) }
func (req Request) codexKey() string       { return firstKey(req.CodexKey, req.APIKey) }
func (req Request) grokKey() string        { return firstKey(req.GrokKey, req.APIKey) }
func (req Request) workbuddyKey() string   { return firstKey(req.WorkBuddyKey, req.APIKey) }
func (req Request) antigravityKey() string { return firstKey(req.AntigravityKey, req.APIKey) }

func firstKey(specific, fallback string) string {
	if specific != "" {
		return specific
	}
	return fallback
}

func readOptional(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	info, statErr := os.Lstat(path)
	if statErr == nil && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	return data, nil
}
