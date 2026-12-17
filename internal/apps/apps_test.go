package apps

import (
	"errors"
	"runtime"
	"strings"
	"testing"
)

func TestParseSelection(t *testing.T) {
	got, err := ParseSelection("", true)
	if err != nil || len(got) != 1 || got[0] != Codex {
		t.Fatalf("%v %v", got, err)
	}
	got, err = ParseSelection("4,1", false)
	if err != nil || len(got) != 2 || got[0] != Antigravity || got[1] != Codex {
		t.Fatalf("%v %v", got, err)
	}
	got, err = ParseSelection("7", false)
	if err != nil || len(got) != 1 || got[0] != Grok {
		t.Fatalf("option 7: %v %v", got, err)
	}
	got, err = ParseSelection("grok, claude-desktop", false)
	if err != nil || got[0] != Grok || got[1] != ClaudeDesktop {
		t.Fatalf("%v %v", got, err)
	}
	got, err = ParseSelection("4", false)
	info, ok := ByID(Antigravity)
	if err != nil || got[0] != Antigravity || !ok || !info.Writable || info.ModelKind != "gemini" || info.Title != "Antigravity CLI" {
		t.Fatalf("%v writable %v kind %s", got, info.Writable, info.ModelKind)
	}
	if _, err := ParseSelection("9", false); err == nil {
		t.Fatal("expected range error")
	}
	if _, err := ParseSelection("nope", false); err == nil {
		t.Fatal("expected unknown program")
	}
	got, err = ParseSelection("1，2、3", false)
	if err != nil || len(got) != 3 || got[0] != Codex || got[1] != ClaudeCode || got[2] != ClaudeDesktop {
		t.Fatalf("full-width separators: %v %v", got, err)
	}
	got, err = ParseSelection("1\u30002", false)
	if err != nil || len(got) != 2 || got[0] != Codex || got[1] != ClaudeCode {
		t.Fatalf("full-width space: %v %v", got, err)
	}
	got, err = ParseSelectionOr("", []ID{ClaudeCode, Antigravity})
	if err != nil || len(got) != 2 || got[0] != ClaudeCode || got[1] != Antigravity {
		t.Fatalf("custom default: %v %v", got, err)
	}
}

func TestWorkBuddy(t *testing.T) {
	info, ok := ByID("workbuddy")
	if !ok || info.ID != WorkBuddy || !info.Writable || info.Title != "WorkBuddy" {
		t.Fatalf("%+v %v", info, ok)
	}
	got, err := ParseSelection("workbuddy", false)
	if err != nil || len(got) != 1 || got[0] != WorkBuddy {
		t.Fatalf("%v %v", got, err)
	}
	if got := WritableOnly([]ID{Codex, WorkBuddy, Pi}); len(got) != 3 || got[0] != Codex || got[1] != WorkBuddy || got[2] != Pi {
		t.Fatalf("WritableOnly dropped WorkBuddy: %v", got)
	}
	cmd, how, docs := installHelp(WorkBuddy, "linux")
	if cmd != "" || len(how) != 1 || docs != "" || strings.Contains(how[0], "http") {
		t.Fatal(cmd, how, docs)
	}
}

func TestCodexPickerLine(t *testing.T) {
	info, ok := ByID(Codex)
	if !ok || info.ID != "codex" || info.Title != "Codex / ChatGPT" {
		t.Fatalf("%+v", info)
	}
	var col = -1
	for i, row := range Catalog() {
		line := FormatPickerLine(i+1, row)
		at := strings.Index(line, row.Note)
		if at < 0 {
			t.Fatalf("note missing: %q", line)
		}
		if col < 0 {
			col = at
		} else if at != col {
			t.Fatalf("description column %d, want %d: %q", at, col, line)
		}
	}
	if runtime.GOOS == "windows" {
		return
	}
	const want = "1) Codex / ChatGPT   Codex CLI and ChatGPT desktop app share ~/.codex/config.toml"
	if got := FormatPickerLine(1, info); got != want {
		t.Fatalf("%q", got)
	}
	order := []ID{Codex, ClaudeCode, ClaudeDesktop, Antigravity, OpenCode, Pi, Grok, WorkBuddy}
	cat := Catalog()
	if len(cat) != len(order) {
		t.Fatalf("catalog %d", len(cat))
	}
	for i, id := range order {
		if cat[i].ID != id {
			t.Fatalf("option %d is %s", i+1, cat[i].ID)
		}
	}
	if info, _ := ByID(WorkBuddy); !info.Writable {
		t.Fatal("WorkBuddy must be writable")
	}
}

func TestAntigravityAliasAndRemovedGeminiID(t *testing.T) {
	got, err := ParseSelection("agy", false)
	if err != nil || len(got) != 1 || got[0] != Antigravity {
		t.Fatalf("%v %v", got, err)
	}
	got, err = ParseSelection("antigravity, AGY", false)
	if err != nil || len(got) != 1 || got[0] != Antigravity {
		t.Fatalf("alias dedupe: %v %v", got, err)
	}
	for _, old := range []string{"gemini", "gemini-cli", "GEMINI"} {
		_, err := ParseSelection(old, false)
		var removed *RemovedIDError
		if !errors.As(err, &removed) {
			t.Fatalf("%q: %v", old, err)
		}
	}
	if _, err := ParseSelection("nope", false); errors.As(err, new(*RemovedIDError)) || !strings.Contains(err.Error(), "unknown program") {
		t.Fatalf("unknown id changed: %v", err)
	}
	// The platform preset id and model names are not program ids.
	if _, ok := ByID("gemini"); ok {
		t.Fatal("gemini still a program")
	}
	info, ok := ByID(Antigravity)
	if !ok || !strings.Contains(info.Note, ".gemini/antigravity-cli/settings.json") {
		t.Fatalf("%+v", info)
	}
}

func TestInstallHelpPlatforms(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		_, pi, _ := installHelp(Pi, platform)
		_, openCode, _ := installHelp(OpenCode, platform)
		_, antigravity, _ := installHelp(Antigravity, platform)
		_, claude, _ := installHelp(ClaudeCode, platform)
		_, grok, _ := installHelp(Grok, platform)
		if pi[1] != "npm install -g --ignore-scripts @earendil-works/pi-coding-agent" || openCode[0] != "npm install -g @opencode/cli" {
			t.Fatal(pi, openCode)
		}
		if platform == "windows" {
			if !strings.Contains(pi[0], "install.ps1") || !strings.Contains(claude[0], "install.ps1") || !strings.Contains(grok[0], "install.ps1") || len(antigravity) != 1 || !strings.Contains(antigravity[0], "antigravity.google") {
				t.Fatal(platform, pi, claude, grok, antigravity)
			}
		} else if !strings.Contains(pi[0], "install.sh") || !strings.Contains(claude[0], "install.sh") || !strings.Contains(grok[0], "install.sh") || len(antigravity) != 1 || !strings.Contains(antigravity[0], "antigravity.google/cli/install.sh") {
			t.Fatal(platform, pi, claude, grok, antigravity)
		}
	}
}
