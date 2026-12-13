// Package apps is the set of programs deeprouter can configure.
package apps

import (
	"fmt"
	"runtime"
	"strings"
)

// ID is a program the user can select.
type ID string

const (
	ClaudeCode    ID = "claude-code"
	ClaudeDesktop ID = "claude-desktop"
	Codex         ID = "codex"
	Grok          ID = "grok"
	Antigravity   ID = "antigravity"
	OpenCode      ID = "opencode"
	Pi            ID = "pi"
	WorkBuddy     ID = "workbuddy"
)

// Info is one row in the program picker.
type Info struct {
	ID        ID
	Title     string
	ModelKind string
	Writable  bool
	// Note is a short path or the reason a program is not written.
	Note string
}

// Catalog is the picker order.
func Catalog() []Info {
	return []Info{
		{ID: Codex, Title: "Codex / ChatGPT", ModelKind: "gpt", Writable: true, Note: codexNote()},
		{ID: ClaudeCode, Title: "Claude Code", ModelKind: "claude", Writable: true, Note: claudeCodeNote()},
		{ID: ClaudeDesktop, Title: "Claude Desktop", ModelKind: "claude", Writable: true, Note: claudeDesktopNote()},
		{ID: Antigravity, Title: "Antigravity CLI", ModelKind: "gemini", Writable: true, Note: antigravityNote()},
		{ID: OpenCode, Title: "OpenCode", ModelKind: "chat", Writable: true, Note: "Local shared config: " + userPathNote(`.config/opencode/opencode.json(c)`)},
		{ID: Pi, Title: "Pi Coding CLI", ModelKind: "chat", Writable: true, Note: userPathNote(`.pi/agent/`)},
		{ID: Grok, Title: "Grok Build", ModelKind: "grok", Writable: true, Note: grokNote()},
		{ID: WorkBuddy, Title: "WorkBuddy", ModelKind: "chat", Writable: false, Note: workbuddyNote()},
	}
}

func userPathNote(path string) string {
	if runtime.GOOS == "windows" {
		return `%USERPROFILE%\` + strings.ReplaceAll(path, "/", `\`)
	}
	return "~/" + path
}

func workbuddyNote() string {
	if runtime.GOOS == "windows" {
		return `Skill-only: installs the image Skill to %USERPROFILE%\.workbuddy\skills; does not configure models`
	}
	return "Skill-only: installs the image Skill to ~/.workbuddy/skills; does not configure models"
}

func claudeCodeNote() string {
	if runtime.GOOS == "windows" {
		return `%USERPROFILE%\.claude\settings.json`
	}
	return "~/.claude/settings.json"
}

func claudeDesktopNote() string {
	if runtime.GOOS == "windows" {
		return `%LOCALAPPDATA%\Claude-3p\configLibrary`
	}
	return "Chat, Cowork, and the Code tab (configLibrary)"
}

func codexNote() string {
	if runtime.GOOS == "windows" {
		return `Codex CLI and ChatGPT desktop app share %USERPROFILE%\.codex\config.toml`
	}
	return "Codex CLI and ChatGPT desktop app share ~/.codex/config.toml"
}

// pickerNameWidth is the program-name column. Codex / ChatGPT is the longest
// title, and the width leaves the descriptions in one column.
const pickerNameWidth = 17

// FormatPickerLine is one program-picker row. Option 1 is
// "1) Codex / ChatGPT   Codex CLI and ChatGPT desktop app share ~/.codex/config.toml".
func FormatPickerLine(index int, info Info) string {
	return fmt.Sprintf("%d) %-*s %s", index, pickerNameWidth, info.Title, info.Note)
}

func grokNote() string {
	if runtime.GOOS == "windows" {
		return `%USERPROFILE%\.grok\config.toml`
	}
	return "~/.grok/config.toml"
}

func antigravityNote() string {
	if runtime.GOOS == "windows" {
		return `%USERPROFILE%\.gemini\antigravity-cli\settings.json`
	}
	return "~/.gemini/antigravity-cli/settings.json"
}

// InstallHelp is the official install commands and docs for a program.
// command is the executable name. It is empty for Claude Desktop.
// how is every install command to show.
func InstallHelp(id ID) (command string, how []string, docs string) {
	return installHelp(id, runtime.GOOS)
}

func installHelp(id ID, goos string) (command string, how []string, docs string) {
	switch id {
	case ClaudeCode:
		if goos == "windows" {
			return "claude", []string{"irm https://claude.ai/install.ps1 | iex"}, "https://code.claude.com/docs/en/setup"
		}
		return "claude", []string{"curl -fsSL https://claude.ai/install.sh | bash"}, "https://code.claude.com/docs/en/setup"
	case ClaudeDesktop:
		return "", []string{"https://claude.com/download"}, "https://claude.com/download"
	case Codex:
		return "codex", []string{"npm install -g @openai/codex"}, "https://developers.openai.com/codex/cli"
	case Grok:
		if goos == "windows" {
			return "grok", []string{"irm https://x.ai/cli/install.ps1 | iex"}, "https://docs.x.ai/build/overview"
		}
		return "grok", []string{"curl -fsSL https://x.ai/cli/install.sh | bash"}, "https://docs.x.ai/build/overview"
	case Antigravity:
		if goos == "windows" {
			// No official PowerShell installer address is confirmed; point at the docs.
			return "agy", []string{"https://antigravity.google"}, "https://antigravity.google"
		}
		return "agy", []string{"curl -fsSL https://antigravity.google/cli/install.sh | bash"}, "https://antigravity.google"
	case OpenCode:
		return "opencode", []string{"npm install -g @opencode/cli"}, "https://opencode.ai/docs/"
	case Pi:
		native := "curl -fsSL https://pi.dev/install.sh | sh"
		if goos == "windows" {
			native = `powershell -c "irm https://pi.dev/install.ps1 | iex"`
		}
		return "pi", []string{native, "npm install -g --ignore-scripts @earendil-works/pi-coding-agent"}, "https://pi.dev/"
	case WorkBuddy:
		return "", []string{"Download and install the WorkBuddy desktop app"}, ""
	default:
		return "", nil, ""
	}
}

// DefaultIDs is the Enter selection, shown as [1]: Codex / ChatGPT.
func DefaultIDs() []ID {
	return []ID{Codex}
}

// ByID returns the catalog entry.
func ByID(id ID) (Info, bool) {
	for _, info := range Catalog() {
		if info.ID == id {
			return info, true
		}
	}
	return Info{}, false
}

// ParseSelection reads "1,3" or "claude-code,grok".
// An empty answer is DefaultIDs when emptyIsDefault is set.
// Separators are ASCII comma and space, a tab, a full-width comma (，),
// an ideographic comma (、), and a full-width space.
func ParseSelection(answer string, emptyIsDefault bool) ([]ID, error) {
	return parseSelection(answer, emptyIsDefault, DefaultIDs())
}

// ParseSelectionOr is ParseSelection with an explicit empty-answer default.
// An empty fallback means DefaultIDs.
func ParseSelectionOr(answer string, emptyDefault []ID) ([]ID, error) {
	if len(emptyDefault) == 0 {
		emptyDefault = DefaultIDs()
	}
	return parseSelection(answer, true, emptyDefault)
}

// ParseIndexed reads numbers against rows, which is the menu on screen.
// A name such as "codex" still resolves through the full catalog.
// An empty answer is emptyDefault.
func ParseIndexed(answer string, rows []Info, emptyDefault []ID) ([]ID, error) {
	if len(emptyDefault) == 0 && len(rows) > 0 {
		emptyDefault = []ID{rows[0].ID}
	}
	return parseSelectionRows(answer, true, emptyDefault, rows)
}

func parseSelection(answer string, emptyIsDefault bool, emptyDefault []ID) ([]ID, error) {
	return parseSelectionRows(answer, emptyIsDefault, emptyDefault, Catalog())
}

func parseSelectionRows(answer string, emptyIsDefault bool, emptyDefault []ID, rows []Info) ([]ID, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		if emptyIsDefault {
			out := make([]ID, len(emptyDefault))
			copy(out, emptyDefault)
			return out, nil
		}
		return nil, fmt.Errorf("no programs selected")
	}
	fields := strings.FieldsFunc(answer, isSelectionSep)
	if len(fields) == 0 {
		return nil, fmt.Errorf("no programs selected")
	}
	var out []ID
	seen := map[ID]bool{}
	for _, field := range fields {
		field = strings.TrimSpace(field)
		var id ID
		if n, err := parseIndex(field); err == nil {
			if n < 1 || n > len(rows) {
				return nil, fmt.Errorf("program %d is out of range", n)
			}
			id = rows[n-1].ID
		} else if info, ok := lookup(field); ok {
			id = info.ID
		} else if err := removedError(field); err != nil {
			return nil, err
		} else {
			return nil, fmt.Errorf("unknown program %q", field)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

// WritableOnly drops programs that cannot be configured.
func WritableOnly(ids []ID) []ID {
	var out []ID
	for _, id := range ids {
		info, ok := ByID(id)
		if ok && info.Writable {
			out = append(out, id)
		}
	}
	return out
}

// Contains reports whether id is in the selection.
func Contains(ids []ID, id ID) bool {
	for _, item := range ids {
		if item == id {
			return true
		}
	}
	return false
}

// aliases are extra names ParseSelection accepts for a program id.
var aliases = map[string]ID{"agy": Antigravity}

// removedIDs are program ids that were dropped and are not mapped silently.
// Gemini CLI was replaced by Antigravity CLI (agy).
var removedIDs = map[string]bool{"gemini": true, "gemini-cli": true}

// RemovedIDError is returned for a dropped program id. The cli package turns
// it into a bilingual message; Error is the English text.
type RemovedIDError struct{ Name string }

func (e *RemovedIDError) Error() string {
	return fmt.Sprintf("program %q was removed: Gemini CLI is replaced by Antigravity CLI; use \"antigravity\" (alias \"agy\")", e.Name)
}

// removedError is a *RemovedIDError when name is a dropped id, else nil.
// Only program selection uses it: the "gemini" provider preset and gemini-*
// model names are unrelated.
func removedError(name string) error {
	if removedIDs[strings.ToLower(strings.TrimSpace(name))] {
		return &RemovedIDError{Name: name}
	}
	return nil
}

func lookup(name string) (Info, bool) {
	if id, ok := aliases[strings.ToLower(name)]; ok {
		return ByID(id)
	}
	for _, info := range Catalog() {
		if strings.EqualFold(string(info.ID), name) || strings.EqualFold(info.Title, name) {
			return info, true
		}
	}
	return Info{}, false
}

func isSelectionSep(r rune) bool {
	switch r {
	case ',', ' ', '\t',
		'\u3001', // 、
		'\uff0c', // ，
		'\u3000': // full-width space
		return true
	default:
		return false
	}
}

func parseIndex(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number")
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}
