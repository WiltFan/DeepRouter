package paths

import (
	"path/filepath"
	"testing"
)

func TestResolveWorkBuddyCatalogPathsFromInjectedHome(t *testing.T) {
	home := filepath.Join("test-home", "profile")
	layout := Resolve(home, "", "bash", "")
	if want := filepath.Join(home, ".workbuddy", "models.json"); layout.WorkBuddyPath != want {
		t.Fatalf("WorkBuddy path %q, want %q", layout.WorkBuddyPath, want)
	}
	if want := filepath.Join(home, ".codebuddy", "models.json"); layout.CodeBuddyPath != want {
		t.Fatalf("CodeBuddy path %q, want %q", layout.CodeBuddyPath, want)
	}
}
