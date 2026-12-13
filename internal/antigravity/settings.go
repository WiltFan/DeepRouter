// Package antigravity edits Antigravity CLI (agy) user settings.json.
//
// The API key and gateway host are environment variables (GEMINI_API_KEY and
// GOOGLE_GEMINI_BASE_URL). This file selects the Gemini model provider and,
// when a model is chosen, registers it under customModelsConfig so agy lists
// it. agy rewrites this file on start, keeping unknown keys, so every edit is
// a merge that leaves the user's other keys and custom models alone.
package antigravity

import (
	"encoding/json"
	"path/filepath"

	"github.com/zfg5118/deeprouter/internal/jsonedit"
)

const (
	// ModelProvider is agy's provider for the Gemini native protocol.
	ModelProvider = "gemini"
	// ModelNamePrefix starts every customModels modelName. The model id
	// follows directly; the gateway host is never part of it.
	ModelNamePrefix = "gemini-api://"
	// ToolFormatter is the toolFormatterType agy needs for these models.
	ToolFormatter = "TOOL_FORMATTER_TYPE_NONE"
	// LabelPrefix starts the label agy shows for a model this tool wrote.
	LabelPrefix = "DeepRouter "
)

// Update is one settings edit.
//
// modelProvider is always written. When SetModel is set and Model is not
// empty, customModelsConfig.customModels[Model] is created or refreshed. When
// no model is chosen (the client default), no customModels entry is written
// and existing entries stay as they are: agy then uses its built-in model
// list through the same GEMINI_API_KEY and base URL.
type Update struct {
	Model    string
	SetModel bool
}

// SettingsPath is ~/.gemini/antigravity-cli/settings.json.
func SettingsPath(home string) string {
	return filepath.Join(home, ".gemini", "antigravity-cli", "settings.json")
}

// Apply merges modelProvider and an optional custom model into a settings
// document. Other keys, and other customModels entries, keep their place.
// An existing entry for the same model id is updated field by field, so keys
// the user added to it survive. The result uses the file's indent. An empty
// document becomes a new object.
func Apply(doc []byte, upd Update) ([]byte, error) {
	updates := []jsonedit.Nested{{Path: []string{"modelProvider"}, Value: ModelProvider}}
	if upd.SetModel && upd.Model != "" {
		entry := []string{"customModelsConfig", "customModels", upd.Model}
		path := func(key string) []string { return append(append([]string{}, entry...), key) }
		updates = append(updates,
			jsonedit.Nested{Path: path("modelName"), Value: ModelNamePrefix + upd.Model},
			jsonedit.Nested{Path: path("label"), Value: LabelPrefix + upd.Model},
			jsonedit.Nested{Path: path("toolFormatterType"), Value: ToolFormatter},
		)
	}
	return jsonedit.SetNested(doc, updates)
}

// Wired reports whether a settings document selects the Gemini provider.
func Wired(doc []byte) bool {
	var v struct {
		ModelProvider string `json:"modelProvider"`
	}
	return json.Unmarshal(doc, &v) == nil && v.ModelProvider == ModelProvider
}
