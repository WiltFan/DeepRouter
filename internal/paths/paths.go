package paths

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Layout is where deeprouter reads and writes on one machine.
type Layout struct {
	Home       string
	ConfigDir  string
	ClaudePath string
	CodexPath  string
	RCFile     string
	Shell      string
	// DesktopLibrary is Claude Desktop's local configLibrary.
	DesktopLibrary string
	// GrokPath is Grok Build's user config.toml.
	GrokPath      string
	WorkBuddyPath string
	CodeBuddyPath string
	// AntigravityPath is Antigravity CLI's user settings.json.
	AntigravityPath string
}

// Resolve builds a layout from the home directory and an optional Codex home.
// On Windows, home is %USERPROFILE% (os.UserHomeDir). Claude Code, Codex, and
// Grok Build then use %USERPROFILE%\.claude, .codex, and .grok. The caller
// stores shell variables in the user environment instead of RCFile.
func Resolve(home, codexHome, shell, rcFile string) Layout {
	if shell == "" {
		shell = "bash"
	}
	rc := rcFile
	if rc == "" {
		rc = DefaultRC(home, shell)
	}
	codexDir := codexHome
	if codexDir == "" {
		codexDir = filepath.Join(home, ".codex")
	}
	return Layout{
		Home:            home,
		ConfigDir:       filepath.Join(home, ".deeprouter"),
		ClaudePath:      filepath.Join(home, ".claude", "settings.json"),
		CodexPath:       filepath.Join(codexDir, "config.toml"),
		GrokPath:        filepath.Join(home, ".grok", "config.toml"),
		WorkBuddyPath:   filepath.Join(home, ".workbuddy", "models.json"),
		CodeBuddyPath:   filepath.Join(home, ".codebuddy", "models.json"),
		AntigravityPath: filepath.Join(home, ".gemini", "antigravity-cli", "settings.json"),
		RCFile:          rc,
		Shell:           shell,
	}
}

// DetectShell maps a SHELL value to the syntax we write.
func DetectShell(shellEnv, goos string) string {
	base := shellEnv
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	base = strings.TrimSuffix(strings.ToLower(base), ".exe")
	switch base {
	case "zsh", "bash", "fish":
		return base
	case "pwsh", "powershell":
		return "powershell"
	default:
		if goos == "windows" {
			return "powershell"
		}
		return "bash"
	}
}

// DefaultRC is the startup file for a shell kind.
func DefaultRC(home, shell string) string {
	switch shell {
	case "zsh":
		return filepath.Join(home, ".zshrc")
	case "fish":
		return filepath.Join(home, ".config", "fish", "config.fish")
	case "powershell":
		if runtime.GOOS == "windows" {
			return filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
		}
		return filepath.Join(home, ".config", "powershell", "Microsoft.PowerShell_profile.ps1")
	default:
		return filepath.Join(home, ".bashrc")
	}
}
