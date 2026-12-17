// Package store persists named gateway profiles on disk.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zfg5118/deeprouter/internal/atomicfile"
)

// Profile is one gateway credential. The API key selects the group.
type Profile struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	BaseURL string `json:"base_url"`
	// Provider is the preset id written into tool config (deeprouter, wolfai,
	// linkmesh, or custom). Empty on older profiles means deeprouter.
	Provider         string `json:"provider,omitempty"`
	APIKey           string `json:"api_key"`
	ClaudeModel      string `json:"claude_model,omitempty"`
	CodexModel       string `json:"codex_model,omitempty"`
	DesktopModel     string `json:"desktop_model,omitempty"`
	GrokModel        string `json:"grok_model,omitempty"`
	WorkBuddyModel   string `json:"workbuddy_model,omitempty"`
	AntigravityModel string `json:"antigravity_model,omitempty"`
	OpenCodeModel    string `json:"opencode_model,omitempty"`
	PiModel          string `json:"pi_model,omitempty"`
	OpenCodeProtocol string `json:"opencode_protocol,omitempty"`
	PiProtocol       string `json:"pi_protocol,omitempty"`
	// Per-app keys override APIKey when that program was given its own token.
	ClaudeKey      string `json:"claude_key,omitempty"`
	DesktopKey     string `json:"desktop_key,omitempty"`
	CodexKey       string `json:"codex_key,omitempty"`
	GrokKey        string `json:"grok_key,omitempty"`
	WorkBuddyKey   string `json:"workbuddy_key,omitempty"`
	AntigravityKey string `json:"antigravity_key,omitempty"`
	OpenCodeKey    string `json:"opencode_key,omitempty"`
	PiKey          string `json:"pi_key,omitempty"`
	WireAPI        string `json:"wire_api,omitempty"`
}

// KeyFor returns the token stored for one program, or the shared profile key.
func (p Profile) KeyFor(app string) string {
	switch app {
	case "claude-code":
		if p.ClaudeKey != "" {
			return p.ClaudeKey
		}
	case "claude-desktop":
		if p.DesktopKey != "" {
			return p.DesktopKey
		}
	case "codex":
		if p.CodexKey != "" {
			return p.CodexKey
		}
	case "grok":
		if p.GrokKey != "" {
			return p.GrokKey
		}
	case "workbuddy":
		if p.WorkBuddyKey != "" {
			return p.WorkBuddyKey
		}
	case "antigravity":
		if p.AntigravityKey != "" {
			return p.AntigravityKey
		}
	case "opencode":
		if p.OpenCodeKey != "" {
			return p.OpenCodeKey
		}
	case "pi":
		if p.PiKey != "" {
			return p.PiKey
		}
	}
	return p.APIKey
}

// Apply remembers which files setup last wired, so switch can update them.
type Apply struct {
	Claude          bool   `json:"claude"`
	Desktop         bool   `json:"desktop,omitempty"`
	Codex           bool   `json:"codex"`
	Grok            bool   `json:"grok,omitempty"`
	WorkBuddy       bool   `json:"workbuddy,omitempty"`
	Antigravity     bool   `json:"antigravity,omitempty"`
	OpenCode        bool   `json:"opencode,omitempty"`
	Pi              bool   `json:"pi,omitempty"`
	Shell           bool   `json:"shell"`
	ShellKind       string `json:"shell_kind,omitempty"`
	RCFile          string `json:"rc_file,omitempty"`
	ClaudePath      string `json:"claude_path,omitempty"`
	CodexPath       string `json:"codex_path,omitempty"`
	GrokPath        string `json:"grok_path,omitempty"`
	WorkBuddyPath   string `json:"workbuddy_path,omitempty"`
	AntigravityPath string `json:"antigravity_path,omitempty"`
	// Selective is set when the user picked programs. Desktop then follows
	// Desktop instead of Claude. Older profiles leave this false.
	Selective bool `json:"selective,omitempty"`
}

// State is ~/.deeprouter/config.json.
type State struct {
	Version  int       `json:"version"`
	Active   string    `json:"active_profile,omitempty"`
	Profiles []Profile `json:"profiles"`
	Apply    Apply     `json:"apply"`
}

// File is the profile database.
type File struct {
	Path string
}

func Path(configDir string) string {
	return filepath.Join(configDir, "config.json")
}

func Load(path string) (State, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return State{Version: 1}, nil
	}
	if err != nil {
		return State{}, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return State{Version: 1}, nil
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		return State{}, fmt.Errorf("profile config is not valid JSON: %w", err)
	}
	if st.Version > 1 {
		return State{}, fmt.Errorf("profile config version %d is newer than this build", st.Version)
	}
	if st.Version == 0 {
		st.Version = 1
	}
	adoptLegacy(raw, &st)
	return st, nil
}

// legacyApply carries the pre-rename fields for the Gemini CLI host. setup
// saved them before Antigravity CLI (agy) replaced it, with the same meaning:
// the shell variables and the settings file are now agy's.
type legacyApply struct {
	Gemini     bool   `json:"gemini"`
	GeminiPath string `json:"gemini_path"`
}

// adoptLegacy moves the old gemini apply flag and saved path to the
// antigravity fields, so a switch after upgrading still updates the same
// files. New keys win when both are present.
func adoptLegacy(raw []byte, st *State) {
	if st.Apply.Antigravity && st.Apply.AntigravityPath != "" {
		return
	}
	var old struct {
		Apply legacyApply `json:"apply"`
	}
	if json.Unmarshal(raw, &old) != nil {
		return
	}
	if old.Apply.Gemini && !st.Apply.Antigravity {
		st.Apply.Antigravity = true
	}
	if old.Apply.GeminiPath != "" && st.Apply.AntigravityPath == "" {
		st.Apply.AntigravityPath = old.Apply.GeminiPath
	}
}

func Save(path string, st State) error {
	if st.Version == 0 {
		st.Version = 1
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := atomicfile.Write(path, raw, 0o600, false); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func (st State) Find(name string) (Profile, bool) {
	for _, p := range st.Profiles {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

func (st *State) Upsert(p Profile) {
	for i := range st.Profiles {
		if st.Profiles[i].Name == p.Name {
			st.Profiles[i] = p
			return
		}
	}
	st.Profiles = append(st.Profiles, p)
}

func (st *State) Remove(name string) error {
	if st.Active == name {
		return fmt.Errorf("profile %q is active; switch to another profile before removing it", name)
	}
	next := st.Profiles[:0]
	found := false
	for _, p := range st.Profiles {
		if p.Name == name {
			found = true
			continue
		}
		next = append(next, p)
	}
	if !found {
		return fmt.Errorf("no profile %q", name)
	}
	st.Profiles = next
	return nil
}

// ValidName reports whether name can be used as a profile id.
func ValidName(name string) error {
	if name == "" || len(name) > 64 {
		return fmt.Errorf("profile name must be 1 to 64 characters")
	}
	for i, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-'
		if !ok || (i == 0 && (r == '.' || r == '-' || r == '_')) {
			return fmt.Errorf("profile name %q must start with a letter or digit and contain only letters, digits, '.', '_' and '-'", name)
		}
	}
	return nil
}
