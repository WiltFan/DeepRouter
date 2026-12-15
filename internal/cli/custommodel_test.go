package cli

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zfg5118/deeprouter/internal/testgate"
)

func catalogOnlyServer(t *testing.T) string {
	t.Helper()
	var gets atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
			return
		}
		gets.Add(1)
		io.WriteString(w, `{"data":[{"id":"gpt-5.5"},{"id":"gpt-5.4"},{"id":"gpt-4.1"}]}`)
	}))
	t.Cleanup(func() {
		srv.Close()
		if gets.Load() != 1 {
			t.Errorf("got %d catalog requests", gets.Load())
		}
	})
	return srv.URL
}

// noClients hides installed client programs so a test never runs them.
func noClients(t *testing.T) {
	t.Helper()
	stubCLIs(t, func(string) (string, error) { return "", os.ErrNotExist },
		func(context.Context, io.Writer, io.Writer, string, ...string) error { return os.ErrNotExist })
}

const (
	existingCodex  = "# hand-written\nmodel = \"keep-me\"\n[model_providers.mine]\nbase_url = \"https://example.invalid/v1\"\n"
	existingClaude = "{\n  \"model\": \"keep-me\",\n  \"env\": {\"KEEP\": \"1\"}\n}\n"
)

// seedConfigs writes existing client configs that must survive a refusal.
func seedConfigs(t *testing.T, home string) (codexPath, claudePath string) {
	t.Helper()
	codexPath = filepath.Join(home, ".codex", "config.toml")
	claudePath = filepath.Join(home, ".claude", "settings.json")
	for path, body := range map[string]string{codexPath: existingCodex, claudePath: existingClaude} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return codexPath, claudePath
}

func assertBytes(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s changed:\n%s", path, got)
	}
}

func TestCodexChatFlagKeepsExistingConfigBytes(t *testing.T) {
	noClients(t)
	url := "http://127.0.0.1:1"
	home := t.TempDir()
	codexPath, claudePath := seedConfigs(t, home)
	stdout, stderr, code := run(t, home, nil, "setup", "--base-url", url, "--api-key", testgate.GoodKey, "--no-shell",
		"--apps", "codex", "--codex-model", "gemini-4-carbon", "--codex-wire-api", "chat")
	if code == 0 {
		t.Fatalf("chat accepted\n%s\n%s", stdout, stderr)
	}
	if !strings.Contains(stderr, `wire_api = "chat"`) || !strings.Contains(stderr, "Nothing was written.") {
		t.Fatalf("stderr:\n%s", stderr)
	}
	assertBytes(t, codexPath, existingCodex)
	assertBytes(t, claudePath, existingClaude)
}

func TestSetupCustomModelsWithoutProbes(t *testing.T) {
	noClients(t)
	home := t.TempDir()
	codexPath, claudePath := seedConfigs(t, home)
	stdout, stderr, code := run(t, home, nil, "setup", "--base-url", catalogOnlyServer(t), "--api-key", testgate.GoodKey, "--no-shell", "--apps", "codex,claude-code", "--codex-model", "gemini-4-carbon", "--claude-model", "custom-claude")
	if code != 0 || !strings.Contains(mustRead(t, codexPath), "gemini-4-carbon") || !strings.Contains(mustRead(t, claudePath), "custom-claude") {
		t.Fatalf("setup %d\n%s\n%s", code, stdout, stderr)
	}
}

func TestInvalidCustomModelIDsWriteNothing(t *testing.T) {
	noClients(t)
	url := "http://127.0.0.1:1"
	for _, flag := range []string{"codex-model", "claude-model"} {
		for _, id := range []string{"n", "yes", "bad\nid", "bad\x01id", "two words"} {
			home := t.TempDir()
			codexPath, claudePath := seedConfigs(t, home)
			apps := "codex"
			if flag == "claude-model" {
				apps = "claude-code"
			}
			stdout, stderr, code := run(t, home, nil, "setup", "--base-url", url, "--api-key", testgate.GoodKey, "--no-shell",
				"--apps", apps, "--"+flag, id)
			if code == 0 {
				t.Fatalf("--%s %q accepted\n%s\n%s", flag, id, stdout, stderr)
			}
			if !strings.Contains(stderr, "is not a valid model id") {
				t.Fatalf("--%s %q stderr:\n%s", flag, id, stderr)
			}

			assertBytes(t, codexPath, existingCodex)
			assertBytes(t, claudePath, existingClaude)
		}
	}
}

func TestWizardCatalogOnly(t *testing.T) {
	noClients(t)
	withTerminal(t)
	boundary := strings.Repeat("x", 64)
	for _, tc := range []struct{ input, model string }{
		{"2", "gpt-5.5"}, {"3", "gpt-5.4"}, {"4", "gpt-4.1"},
		{"custom-id", "custom-id"}, {boundary, boundary},
	} {
		t.Run(tc.model, func(t *testing.T) {
			home := t.TempDir()
			isolateHome(t, home)
			secret := "Sk-private-token"
			long := strings.Repeat("x", 65)
			stdout, stderr, code := runWizard(t, home, "", wizardCustom("1", catalogOnlyServer(t)+"\n"+testgate.GoodKey+"\n"+secret+"\n"+long+"\n"+tc.input+"\n"))
			if code != 0 || strings.Count(stderr, "This looks like a token") != 2 || strings.Contains(stderr, "answered a test request") {
				t.Fatalf("wizard %d\n%s\n%s", code, stdout, stderr)
			}
			config := mustRead(t, filepath.Join(home, ".codex", "config.toml"))
			if !strings.Contains(config, `model = "`+tc.model+`"`) || strings.Contains(stdout+stderr+config, secret) || strings.Contains(stdout+stderr+config, long) {
				t.Fatal("wrong model or leaked input")
			}
		})
	}
}

func TestWizardEmptyCatalog(t *testing.T) {
	withTerminal(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/models" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		io.WriteString(w, `{"data":[]}`)
	}))
	defer server.Close()
	for _, lang := range backLangs {
		t.Run(lang.name, func(t *testing.T) {
			setBackLang(t, lang.lang)
			home := t.TempDir()
			_, stderr, code := runWizard(t, home, "", wizardCustom("1", server.URL+"\n"+testgate.GoodKey+"\n"))
			if code == 0 || !strings.Contains(stderr, emptyCatalogLine()) {
				t.Fatalf("empty catalog %d\n%s", code, stderr)
			}
		})
	}
}

// The wizard does not ask for a Codex protocol: after the platform comes
// the gateway, and there is no Chat choice on screen.
func TestWizardHasNoCodexProtocolMenu(t *testing.T) {
	noClients(t)
	withTerminal(t)
	srv := testgate.New()
	defer srv.Close()
	home := t.TempDir()
	stdout, stderr, code := runWizard(t, home, "", wizardCustom("1", srv.URL+"\n"+testgate.GoodKey+"\n\n"))
	if code != 0 {
		t.Fatalf("wizard %d\n%s\n%s", code, stdout, stderr)
	}
	for _, bad := range []string{"Codex protocol", "Chat Completions", "接口协议"} {
		if strings.Contains(stderr, bad) {
			t.Fatalf("menu shown (%q):\n%s", bad, stderr)
		}
	}
	if text := mustRead(t, filepath.Join(home, ".codex", "config.toml")); !strings.Contains(text, `wire_api = "responses"`) {
		t.Fatalf("config.toml:\n%s", text)
	}
}
