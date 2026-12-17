package workbuddy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMergePreservesEntriesAndUnknownFields(t *testing.T) {
	for _, raw := range []string{
		`[{"id":"keep","extra":7},{"id":"chosen","old":true,"custom":{"x":1}}]`,
		`{"other":9,"models":[{"id":"keep","extra":7},{"id":"chosen","old":true,"custom":{"x":1}}]}`,
	} {
		got, err := Merge([]byte(raw), Model{ID: "chosen", Name: "Brand · chosen", Vendor: "Custom"})
		if err != nil {
			t.Fatal(err)
		}
		var root any
		if err := json.Unmarshal(got, &root); err != nil {
			t.Fatal(err)
		}
		var entries []any
		if wrapped, ok := root.(map[string]any); ok {
			entries = wrapped["models"].([]any)
			if wrapped["other"] != float64(9) {
				t.Fatalf("root unknown lost: %s", got)
			}
		} else {
			entries = root.([]any)
		}
		if len(entries) != 2 {
			t.Fatalf("unexpected catalog: %s", got)
		}
		first := entries[0].(map[string]any)
		if first["id"] != "keep" || first["extra"] != float64(7) {
			t.Fatalf("other entry changed: %s", got)
		}
		second := entries[1].(map[string]any)
		if second["old"] != true || second["custom"] == nil || second["name"] != "Brand · chosen" {
			t.Fatalf("selected model not merged: %s", got)
		}
	}
}

func TestEndpointVariants(t *testing.T) {
	cases := map[string]string{
		"https://gateway.example":                      "https://gateway.example/v1/chat/completions",
		"https://gateway.example/":                     "https://gateway.example/v1/chat/completions",
		"https://gateway.example/v1/":                  "https://gateway.example/v1/chat/completions",
		"https://gateway.example/proxy/v1":             "https://gateway.example/proxy/v1/chat/completions",
		"https://gateway.example/v1/chat/completions/": "https://gateway.example/v1/chat/completions",
	}
	for input, want := range cases {
		got, err := Endpoint(input)
		if err != nil || got != want {
			t.Errorf("Endpoint(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
}

func TestSupportsReasoningHeuristic(t *testing.T) {
	for _, id := range []string{"gpt-5", "claude-sonnet", "gemini-2.5", "deepseek-r1", "grok-4"} {
		if !SupportsReasoning(id) {
			t.Errorf("%s should support reasoning", id)
		}
	}
	for _, id := range []string{"qwen-max", "llama-3", "command-r"} {
		if SupportsReasoning(id) {
			t.Errorf("%s should conservatively disable reasoning", id)
		}
	}
}

func TestMergeRejectsMalformedRoots(t *testing.T) {
	for _, raw := range []string{"{", `null`, `"x"`, `3`, `{}`, `{"models":null}`, `{"models":{}}`} {
		if _, err := Merge([]byte(raw), Model{ID: "x"}); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
}

func TestWriteSyncsExistingCodeBuddyAndPreservesBoth(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, ".workbuddy", "models.json")
	code := filepath.Join(dir, ".codebuddy", "models.json")
	if err := os.MkdirAll(filepath.Dir(work), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(code), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(work, []byte(`[{"id":"keep"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(code, []byte(`{"models":[{"id":"codekeep"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	model := Model{ID: "new", Name: "new"}
	if err := Write(work, code, model); err != nil {
		t.Fatal(err)
	}
	workRaw, _ := os.ReadFile(work)
	codeRaw, _ := os.ReadFile(code)
	var w, c any
	_ = json.Unmarshal(workRaw, &w)
	_ = json.Unmarshal(codeRaw, &c)
	workEntries := w.([]any)
	codeEntries := c.(map[string]any)["models"].([]any)
	if workEntries[0].(map[string]any)["id"] != "keep" || codeEntries[0].(map[string]any)["id"] != "codekeep" || len(workEntries) != 2 || len(codeEntries) != 2 {
		t.Fatalf("catalog entries not preserved: %s / %s", workRaw, codeRaw)
	}
	for _, file := range []string{work, code} {
		info, _ := os.Stat(file)
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s mode %o", file, info.Mode().Perm())
		}
	}
}

func TestWriteParseFailureLeavesFilesUntouched(t *testing.T) {
	dir := t.TempDir()
	work := filepath.Join(dir, "work.json")
	code := filepath.Join(dir, "code.json")
	bad := []byte(`{"models":false}`)
	original := []byte(`[ {"id":"keep"} ]`)
	_ = os.WriteFile(work, original, 0o600)
	_ = os.WriteFile(code, bad, 0o600)
	if err := Write(work, code, Model{ID: "new"}); err == nil {
		t.Fatal("expected parse error")
	}
	gotWork, _ := os.ReadFile(work)
	gotCode, _ := os.ReadFile(code)
	if !reflect.DeepEqual(gotWork, original) || !reflect.DeepEqual(gotCode, bad) {
		t.Fatal("parse failure changed a file")
	}
}
