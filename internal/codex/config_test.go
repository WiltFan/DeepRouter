package codex

import (
	"strings"
	"testing"
)

func TestApplyPreferMXC(t *testing.T) {
	for _, tc := range []struct {
		name    string
		windows bool
		input   string
		want    string
	}{
		{"no section", true, "", "[features]\nprefer_mxc = true\n"},
		{"existing section", true, "[features] # keep\r\nother = true\r\n[sandbox]\r\n", "[features] # keep\r\nprefer_mxc = true\r\nother = true\r\n[sandbox]\r\n"},
		{"false", true, "[features]\n  prefer_mxc = false # keep\n", "[features]\n  prefer_mxc = true # keep\n"},
		{"true", true, "[features]\nprefer_mxc=true # not false\n", "[features]\nprefer_mxc=true # not false\n"},
		{"duplicate key", true, "[features]\nprefer_mxc = false\nprefer_mxc = true\n", "[features]\nprefer_mxc = true\n"},
		{"non-Windows", false, "", ""},
		{"non-Windows false", false, "[features]\nprefer_mxc = false\n", "[features]\nprefer_mxc = false\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upd := Update{BaseURL: "https://example.com/v1", BearerToken: "test"}
			if tc.windows {
				upd.WindowsSandbox = PreferMXC
			}
			got, err := Apply(tc.input, upd)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, tc.want) || strings.Count(got, "[features]") != strings.Count(tc.want, "[features]") ||
				strings.Count(got, "prefer_mxc") != strings.Count(tc.want, "prefer_mxc") {
				t.Fatalf("want %q without duplicates, got %q", tc.want, got)
			}
			again, err := Apply(got, upd)
			if err != nil || again != got {
				t.Fatalf("second apply: %q, err: %v", again, err)
			}
		})
	}
}

func TestUnelevatedSandbox(t *testing.T) {
	upd := Update{BaseURL: "https://example.com/v1", BearerToken: "test", WindowsSandbox: Unelevated}
	for _, input := range []string{"", "[windows]\nother = true\n", "[windows]\nsandbox = 'elevated' # keep\n"} {
		got, err := Apply(input, upd)
		if err != nil || !strings.Contains(got, "[windows]\nsandbox = \"unelevated\"") || strings.Contains(got, "[features]") {
			t.Fatalf("fallback: %q, err: %v", got, err)
		}
		again, err := Apply(got, upd)
		if err != nil || again != got {
			t.Fatalf("second apply: %q, err: %v", again, err)
		}
	}
}

func TestWindowsSandboxTransition(t *testing.T) {
	input := "[features]\r\nprefer_mxc = true # old\r\n[windows] # first\r\n  sandbox='elevated' # keep\r\n[other]\r\nsandbox = 'custom'\r\n[windows] # second\r\nsandbox = 'duplicate' # note\r\nextra = true\r\n"
	upd := Update{BaseURL: "https://example.com/v1", BearerToken: "test"}
	for _, mode := range []WindowsSandbox{0, Unelevated, PreferMXC, Unelevated} {
		upd.WindowsSandbox = mode
		got, err := Apply(input, upd)
		if err != nil {
			t.Fatal(err)
		}
		if mode == 0 && !strings.Contains(got, input) {
			t.Fatalf("non-Windows changed sandbox: %q", got)
		}
		if mode != 0 {
			if strings.Count(got, "[windows]") != 1 || strings.Count(got, "[features]") != 1 ||
				strings.Contains(got, "prefer_mxc") != (mode == PreferMXC) || strings.Contains(got, "unelevated") != (mode == Unelevated) ||
				strings.Contains(got, "duplicate") || strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
				t.Fatalf("unexpected sandbox: %q", got)
			}
			for _, want := range []string{"# old", "# first", "# keep", "# second", "# note", "extra = true", "[other]\r\nsandbox = 'custom'"} {
				if !strings.Contains(got, want) {
					t.Fatalf("lost %q: %q", want, got)
				}
			}
			for _, ln := range parse(got, "\r\n") {
				if ln.key == "extra" && ln.section != "windows" {
					t.Fatalf("extra moved to %q", ln.section)
				}
			}
		}
		again, err := Apply(got, upd)
		if err != nil || again != got {
			t.Fatalf("second apply: %q, err: %v", again, err)
		}
		input = got
	}
}

func TestApplyPreservesUnrelatedConfig(t *testing.T) {
	in := `# keep
model = "gpt-old" # daily driver
model_provider = "openai"

[sandbox]
mode = "read-only"

[model_providers.openai]
name = "OpenAI"
base_url = "https://api.openai.com/v1"
env_key = "OPENAI_API_KEY"

[profiles.dev]
model = "inside"
`
	want := `# keep
model = "gpt-4.1"
model_provider = "deeprouter"

[sandbox]
mode = "read-only"

[model_providers.openai]
name = "OpenAI"
base_url = "https://api.openai.com/v1"
env_key = "OPENAI_API_KEY"

[profiles.dev]
model = "inside"

[model_providers.deeprouter]
name = "Officially"
base_url = "https://deeprouter.top/v1"
experimental_bearer_token = "sk-codex-token"
wire_api = "responses"
requires_openai_auth = false
`
	got, err := Apply(in, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "Officially",
		BaseURL:       "https://deeprouter.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	again, err := Apply(got, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "Officially",
		BaseURL:       "https://deeprouter.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if again != got {
		t.Fatalf("not idempotent\n%s\n%s", got, again)
	}
}

func TestApplyInsertsRootKeysBeforeTables(t *testing.T) {
	in := "# comment\n\n[sandbox]\nmode = \"read-only\"\n"
	got, err := Apply(in, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "DeepRouter",
		BaseURL:       "https://deeprouter.top/v1",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	modelAt := strings.Index(got, "model = ")
	tableAt := strings.Index(got, "[sandbox]")
	if modelAt < 0 || tableAt < 0 || modelAt > tableAt {
		t.Fatalf("model key is not in the root table:\n%s", got)
	}
	if !strings.Contains(got, "model_provider = \"deeprouter\"\n\n[sandbox]") {
		t.Fatalf("root keys were not placed before the first table:\n%s", got)
	}
	if strings.Contains(got, "model = \"inside\"") {
		t.Fatal(got)
	}
}

func TestApplyUpdatesExistingProviderAndKeepsCustomKey(t *testing.T) {
	in := `model = "old"
model_provider = "deeprouter"

[model_providers.deeprouter]
name = "Old"
base_url = "https://old.example/v1"
env_key = "DEEPROUTER_API_KEY"
wire_api = "responses"
requires_openai_auth = false
custom_note = "keep"
env_key = "OTHER_KEY"
`
	got, err := Apply(in, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "Azure",
		BaseURL:       "https://deeprouter.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, "[model_providers.deeprouter]") != 1 {
		t.Fatalf("duplicated section:\n%s", got)
	}
	if !strings.Contains(got, "custom_note = \"keep\"") {
		t.Fatalf("dropped custom key:\n%s", got)
	}
	if !strings.Contains(got, "name = \"Azure\"") || !strings.Contains(got, "wire_api = \"responses\"") {
		t.Fatalf("provider not updated:\n%s", got)
	}
	if strings.Contains(got, "https://old.example") {
		t.Fatalf("old url remains:\n%s", got)
	}
	if strings.Contains(got, "env_key") {
		t.Fatalf("deeprouter env_key remains:\n%s", got)
	}
	if !strings.Contains(got, `experimental_bearer_token = "sk-codex-token"`) {
		t.Fatalf("bearer token missing:\n%s", got)
	}
	if !KeyReady(got, "sk-codex-token") {
		t.Fatalf("key not ready:\n%s", got)
	}
	again, err := Apply(got, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "Azure",
		BaseURL:       "https://deeprouter.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if again != got {
		t.Fatalf("not idempotent\n%s\n%s", got, again)
	}
}

func TestApplyRemovesIgnoredResponseStorageKey(t *testing.T) {
	in := `disable_response_storage = true # old
sandbox_mode = "workspace-write"
model = "old"

[sandbox]
mode = "read-only"

[profiles.zdr]
disable_response_storage = true
model = "o3"

[model_providers."deeprouter"]
name = "Old"
disable_response_storage = true
custom_note = "keep"
base_url = "https://old.example/v1"
`
	upd := Update{
		Model:         "gpt-4.1",
		ProviderLabel: "Officially",
		BaseURL:       "https://deeprouter.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	}
	want := `sandbox_mode = "workspace-write"
model = "gpt-4.1"
model_provider = "deeprouter"

[sandbox]
mode = "read-only"

[profiles.zdr]
disable_response_storage = true
model = "o3"

[model_providers."deeprouter"]
name = "Officially"
custom_note = "keep"
base_url = "https://deeprouter.top/v1"
experimental_bearer_token = "sk-codex-token"
wire_api = "responses"
requires_openai_auth = false
`
	got, err := Apply(in, upd)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	again, err := Apply(got, upd)
	if err != nil {
		t.Fatal(err)
	}
	if again != got {
		t.Fatalf("not idempotent\n%s\n%s", got, again)
	}

	fresh, err := Apply("", upd)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fresh, removedCodexKey) {
		t.Fatalf("fresh config wrote %s:\n%s", removedCodexKey, fresh)
	}

	only := "disable_response_storage = true\n\n[sandbox]\nmode = \"read-only\"\n"
	stripped, err := Apply(only, upd)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stripped, removedCodexKey) {
		t.Fatalf("root key remains:\n%s", stripped)
	}
	if !strings.Contains(stripped, "model_provider = \"deeprouter\"\n\n[sandbox]\nmode = \"read-only\"\n") {
		t.Fatalf("unrelated table changed:\n%s", stripped)
	}
}

func TestApplyLeavesModelWhenUnset(t *testing.T) {
	in := "model = \"gpt-old\"\n"
	got, err := Apply(in, Update{BaseURL: "https://deeprouter.top/v1", ProviderLabel: "DeepRouter", BearerToken: "sk-codex-token"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "model = \"gpt-old\"") {
		t.Fatalf("model changed:\n%s", got)
	}
	if !strings.Contains(got, "model_provider = \"deeprouter\"") {
		t.Fatalf("provider missing:\n%s", got)
	}
}

func TestApplyQuotedHeader(t *testing.T) {
	in := "[model_providers.\"deeprouter\"]\nname = \"Old\"\n"
	got, err := Apply(in, Update{BaseURL: "https://deeprouter.top/v1", ProviderLabel: "DeepRouter", BearerToken: "sk-codex-token"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, "deeprouter") < 1 {
		t.Fatal(got)
	}
	if strings.Count(got, "name = ") != 1 {
		t.Fatalf("duplicated name:\n%s", got)
	}
	if !strings.Contains(got, "base_url = \"https://deeprouter.top/v1\"") {
		t.Fatalf("missing base\n%s", got)
	}
}

func TestApplyRequiresBearerAndRoundTripsEscapes(t *testing.T) {
	if _, err := Apply("model = \"x\"\n", Update{BaseURL: "https://deeprouter.top/v1"}); err == nil {
		t.Fatal("empty bearer token was accepted")
	}
	token := "sk-\"quoted\"\\path"
	got, err := Apply("", Update{
		ProviderLabel: "DeepRouter",
		BaseURL:       "https://deeprouter.top/v1",
		BearerToken:   token,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !KeyReady(got, token) {
		t.Fatalf("round trip failed:\n%s", got)
	}
	auth := ReadAuth(got)
	if auth.BearerToken != token || auth.EnvKey != "" {
		t.Fatalf("auth %+v", auth)
	}
}

func TestReadAuthIgnoresOtherProviders(t *testing.T) {
	in := `
env_key = "ROOT"
[model_providers.openai]
env_key = "OPENAI_API_KEY"
experimental_bearer_token = "other"

[model_providers.deeprouter]
experimental_bearer_token = "sk-ours"
`
	auth := ReadAuth(in)
	if auth.BearerToken != "sk-ours" || auth.EnvKey != "" {
		t.Fatalf("%+v", auth)
	}
	if KeyReady(in, "sk-ours") != true || KeyReady(in, "other") {
		t.Fatal("ready check")
	}
}

func TestApplySwitchesProviderAndDropsOldSection(t *testing.T) {
	in := `model = "gpt-4.1"
model_provider = "deeprouter"
disable_response_storage = true

[sandbox]
mode = "read-only"

[model_providers.openai]
name = "OpenAI"
base_url = "https://api.openai.com/v1"

[model_providers."deeprouter"]
name = "DeepRouter"
base_url = "https://deeprouter.top/v1"
experimental_bearer_token = "sk-old"
disable_response_storage = true
custom_note = "drop-with-section"

[profiles.dev]
model = "inside"
`
	got, err := Apply(in, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "WolfAI",
		ProviderID:    "wolfai",
		BaseURL:       "https://wolfai.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "model_providers.deeprouter") || strings.Contains(got, `model_providers."deeprouter"`) || strings.Contains(got, "custom_note") {
		t.Fatalf("old section remains:\n%s", got)
	}
	if strings.Contains(got, "disable_response_storage") {
		t.Fatalf("removed key remains:\n%s", got)
	}
	if !strings.Contains(got, `model_provider = "wolfai"`) || !strings.Contains(got, "[model_providers.wolfai]") || !strings.Contains(got, "https://wolfai.top/v1") {
		t.Fatalf("wolfai missing:\n%s", got)
	}
	if !strings.Contains(got, "[model_providers.openai]") || !strings.Contains(got, "[sandbox]") || !strings.Contains(got, "[profiles.dev]") || !strings.Contains(got, `model = "inside"`) {
		t.Fatalf("unrelated tables changed:\n%s", got)
	}
	auth := ReadAuth(got)
	if auth.BearerToken != "sk-codex-token" || auth.EnvKey != "" || ActiveProvider(got) != "wolfai" || ActiveProvider(in) != "deeprouter" {
		t.Fatalf("auth %+v active %s\n%s", auth, ActiveProvider(got), got)
	}
	again, err := Apply(got, Update{
		Model:         "gpt-4.1",
		ProviderLabel: "WolfAI",
		ProviderID:    "wolfai",
		BaseURL:       "https://wolfai.top/v1",
		WireAPI:       "responses",
		BearerToken:   "sk-codex-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if again != got {
		t.Fatalf("not idempotent\n%s\n%s", got, again)
	}
}

func TestRootModelIgnoresOtherTables(t *testing.T) {
	in := "model = \"gpt-old\"\n\n[profiles.work]\nmodel = \"gpt-other\"\n"
	if got := RootModel(in); got != "gpt-old" {
		t.Fatalf("root %q", got)
	}
	if got := RootModel("model_provider = \"deeprouter\"\n"); got != "" {
		t.Fatalf("empty root %q", got)
	}
}

func TestActiveProviderDoesNotCrossSections(t *testing.T) {
	in := "model_provider = \"wolfai\"\n\n[model_providers.deeprouter]\nexperimental_bearer_token = \"sk-deep-token\"\n\n[model_providers.wolfai]\nexperimental_bearer_token = \"sk-wolf-token\"\n"
	if ActiveProvider(in) != "wolfai" || ReadAuth(in).BearerToken != "sk-wolf-token" {
		t.Fatalf("%s %+v", ActiveProvider(in), ReadAuth(in))
	}
}

func TestApplyRefusesChatWire(t *testing.T) {
	in := "model = \"gpt-5.4\"\n"
	for _, wire := range []string{"chat", "Chat", "grpc"} {
		got, err := Apply(in, Update{
			BaseURL:     "https://deeprouter.top/v1",
			WireAPI:     wire,
			BearerToken: "sk-codex-token",
		})
		if err == nil || got != "" {
			t.Fatalf("%s: wrote %q err %v", wire, got, err)
		}
	}
}
