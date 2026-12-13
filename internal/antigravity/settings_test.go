package antigravity

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func decode(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	return doc
}

func customModels(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	cfg, _ := doc["customModelsConfig"].(map[string]any)
	models, _ := cfg["customModels"].(map[string]any)
	return models
}

func TestSettingsPath(t *testing.T) {
	got := SettingsPath(filepath.Join("h", "u"))
	if got != filepath.Join("h", "u", ".gemini", "antigravity-cli", "settings.json") {
		t.Fatal(got)
	}
}

func TestApplyEmptyDocumentWithModel(t *testing.T) {
	out, err := Apply(nil, Update{Model: "gemini-2.5-pro", SetModel: true})
	if err != nil {
		t.Fatal(err)
	}
	doc := decode(t, out)
	if doc["modelProvider"] != "gemini" {
		t.Fatalf("%v", doc)
	}
	entry := customModels(t, doc)["gemini-2.5-pro"].(map[string]any)
	if entry["modelName"] != "gemini-api://gemini-2.5-pro" || entry["label"] != "DeepRouter gemini-2.5-pro" || entry["toolFormatterType"] != "TOOL_FORMATTER_TYPE_NONE" {
		t.Fatalf("%v", entry)
	}
}

func TestApplyKeepsUserKeysAndModelsAndIsIdempotent(t *testing.T) {
	in := []byte("{\n  \"theme\": \"dark\",\n  \"customModelsConfig\": {\n    \"other\": 1,\n    \"customModels\": {\n      \"mine\": {\"modelName\": \"gemini-api://mine\", \"label\": \"Mine\"},\n      \"gemini-2.5-pro\": {\"modelName\": \"old\", \"label\": \"old\", \"extra\": true}\n    }\n  },\n  \"modelProvider\": \"other\",\n  \"tail\": [1, 2]\n}\n")
	upd := Update{Model: "gemini-2.5-pro", SetModel: true}
	first, err := Apply(in, upd)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Apply(first, upd)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("not idempotent:\n%s\n%s", first, second)
	}
	doc := decode(t, first)
	if doc["theme"] != "dark" || doc["modelProvider"] != "gemini" {
		t.Fatalf("%v", doc)
	}
	if doc["customModelsConfig"].(map[string]any)["other"] != float64(1) {
		t.Fatalf("%v", doc)
	}
	models := customModels(t, doc)
	if mine := models["mine"].(map[string]any); mine["label"] != "Mine" || mine["modelName"] != "gemini-api://mine" {
		t.Fatalf("user model changed: %v", mine)
	}
	same := models["gemini-2.5-pro"].(map[string]any)
	if same["modelName"] != "gemini-api://gemini-2.5-pro" || same["label"] != "DeepRouter gemini-2.5-pro" || same["toolFormatterType"] != "TOOL_FORMATTER_TYPE_NONE" || same["extra"] != true {
		t.Fatalf("same-id entry: %v", same)
	}
	text := string(first)
	if strings.Index(text, `"theme"`) > strings.Index(text, `"customModelsConfig"`) || strings.Index(text, `"customModelsConfig"`) > strings.Index(text, `"modelProvider"`) || strings.Index(text, `"modelProvider"`) > strings.Index(text, `"tail"`) {
		t.Fatalf("order:\n%s", text)
	}
}

func TestApplyWithoutModelWritesProviderOnlyAndKeepsModels(t *testing.T) {
	in := []byte(`{"customModelsConfig":{"customModels":{"mine":{"modelName":"gemini-api://mine"}}}}`)
	out, err := Apply(in, Update{})
	if err != nil {
		t.Fatal(err)
	}
	doc := decode(t, out)
	if doc["modelProvider"] != "gemini" {
		t.Fatalf("%v", doc)
	}
	models := customModels(t, doc)
	if len(models) != 1 || models["mine"] == nil {
		t.Fatalf("%v", models)
	}
	// A fresh file gets no customModelsConfig at all.
	fresh, err := Apply(nil, Update{SetModel: true})
	if err != nil {
		t.Fatal(err)
	}
	if d := decode(t, fresh); len(d) != 1 || d["modelProvider"] != "gemini" {
		t.Fatalf("%v", d)
	}
}

func TestApplyRejectsNonObjectSettings(t *testing.T) {
	if _, err := Apply([]byte(`[1]`), Update{}); err == nil {
		t.Fatal("array accepted")
	}
}
