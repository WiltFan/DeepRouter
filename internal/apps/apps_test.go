package apps

import (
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
	if err != nil || len(got) != 2 || got[0] != Grok || got[1] != Codex {
		t.Fatalf("%v %v", got, err)
	}
	got, err = ParseSelection("grok, claude-desktop", false)
	if err != nil || got[0] != Grok || got[1] != ClaudeDesktop {
		t.Fatalf("%v %v", got, err)
	}
	got, err = ParseSelection("5", false)
	info, ok := ByID(Gemini)
	if err != nil || got[0] != Gemini || !ok || !info.Writable || info.ModelKind != "gemini" {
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
	got, err = ParseSelectionOr("", []ID{ClaudeCode, Gemini})
	if err != nil || len(got) != 2 || got[0] != ClaudeCode || got[1] != Gemini {
		t.Fatalf("custom default: %v %v", got, err)
	}
}

func TestWorkBuddy(t *testing.T) {
	info, ok := ByID("workbuddy")
	if !ok || info.ID != WorkBuddy || info.Writable || info.Title != "WorkBuddy" {
		t.Fatalf("%+v %v", info, ok)
	}
	got, err := ParseSelection("workbuddy", false)
	if err != nil || len(got) != 1 || got[0] != WorkBuddy {
		t.Fatalf("%v %v", got, err)
	}
	if got := WritableOnly([]ID{Codex, WorkBuddy, Pi}); len(got) != 2 || got[0] != Codex || got[1] != Pi {
		t.Fatalf("WritableOnly kept WorkBuddy: %v", got)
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
	order := []ID{Codex, ClaudeCode, ClaudeDesktop, Gemini, OpenCode, Pi, Grok, WorkBuddy}
	cat := Catalog()
	if len(cat) != len(order) {
		t.Fatalf("catalog %d", len(cat))
	}
	for i, id := range order {
		if cat[i].ID != id {
			t.Fatalf("option %d is %s", i+1, cat[i].ID)
		}
	}
}

func TestInstallHelpPlatforms(t *testing.T) {
	for _, platform := range []string{"windows", "linux", "darwin"} {
		_, pi, _ := installHelp(Pi, platform)
		_, openCode, _ := installHelp(OpenCode, platform)
		_, gemini, _ := installHelp(Gemini, platform)
		_, claude, _ := installHelp(ClaudeCode, platform)
		_, grok, _ := installHelp(Grok, platform)
		if pi[1] != "npm install -g --ignore-scripts @earendil-works/pi-coding-agent" || openCode[0] != "npm install -g @opencode/cli" {
			t.Fatal(pi, openCode)
		}
		if platform == "windows" {
			if !strings.Contains(pi[0], "install.ps1") || !strings.Contains(claude[0], "install.ps1") || !strings.Contains(grok[0], "install.ps1") || len(gemini) != 1 {
				t.Fatal(platform, pi, claude, grok, gemini)
			}
		} else if !strings.Contains(pi[0], "install.sh") || !strings.Contains(claude[0], "install.sh") || !strings.Contains(grok[0], "install.sh") || len(gemini) != 2 {
			t.Fatal(platform, pi, claude, grok, gemini)
		}
	}
}
