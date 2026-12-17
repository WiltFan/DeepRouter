// Package workbuddy manages WorkBuddy's custom model catalog.
package workbuddy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"strings"

	"github.com/zfg5118/deeprouter/internal/atomicfile"
)

type Model struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Vendor            string `json:"vendor"`
	URL               string `json:"url"`
	APIKey            string `json:"apiKey"`
	SupportsToolCall  bool   `json:"supportsToolCall"`
	SupportsImages    bool   `json:"supportsImages"`
	SupportsReasoning bool   `json:"supportsReasoning"`
}

// Endpoint normalizes a gateway URL to the WorkBuddy chat-completions route.
func Endpoint(base string) (string, error) {
	base = strings.TrimSpace(base)
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid gateway URL %q", base)
	}
	p := strings.TrimRight(u.Path, "/")
	switch {
	case strings.HasSuffix(p, "/v1/chat/completions"):
	case strings.HasSuffix(p, "/v1"):
		p += "/chat/completions"
	default:
		p = path.Join(p, "v1/chat/completions")
	}
	u.Path = p
	u.RawPath = ""
	return u.String(), nil
}

func SupportsReasoning(model string) bool {
	id := strings.ToLower(model)
	for _, family := range []string{"gpt", "claude", "gemini", "deepseek", "grok"} {
		if strings.Contains(id, family) {
			return true
		}
	}
	return false
}

// Merge preserves the input root shape and all unknown fields. Existing entries
// with the selected id are replaced in place; other entries remain untouched.
func Merge(raw []byte, model Model) ([]byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("WorkBuddy models file is empty")
	}
	var root any
	if err := json.Unmarshal(trimmed, &root); err != nil {
		return nil, fmt.Errorf("WorkBuddy models file is not valid JSON: %w", err)
	}
	var list []any
	var wrapped map[string]any
	switch value := root.(type) {
	case []any:
		list = value
	case map[string]any:
		wrapped = value
		items, ok := wrapped["models"].([]any)
		if !ok {
			return nil, fmt.Errorf("WorkBuddy models must be an array")
		}
		list = items
	default:
		return nil, fmt.Errorf("WorkBuddy models root must be an object or array")
	}
	encoded, _ := json.Marshal(model)
	var managed map[string]any
	_ = json.Unmarshal(encoded, &managed)
	found := false
	for i, item := range list {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if entry["id"] == model.ID {
			for key, value := range managed {
				entry[key] = value
			}
			list[i], found = entry, true
		}
	}
	if !found {
		list = append(list, managed)
	}
	if wrapped != nil {
		wrapped["models"] = list
		root = wrapped
	} else {
		root = list
	}
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// Write updates WorkBuddy and an existing CodeBuddy catalog atomically.
func Write(workPath, codePath string, rawModel Model) error {
	merged, err := mergeFile(workPath, rawModel)
	if err != nil {
		return err
	}
	var codeMerged []byte
	workBefore, err := capture(workPath)
	if err != nil {
		return err
	}
	var codeBefore fileState
	if codePath != "" {
		if _, err := os.Stat(codePath); err == nil {
			codeMerged, err = mergeFile(codePath, rawModel)
			if err != nil {
				return err
			}
			codeBefore, err = capture(codePath)
			if err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if err := atomicfile.Write(workPath, merged, 0o600, false); err != nil {
		return err
	}
	if codeMerged != nil {
		if err := atomicfile.Write(codePath, codeMerged, 0o600, false); err != nil {
			if rollbackErr := restore(workPath, workBefore); rollbackErr != nil {
				return fmt.Errorf("write CodeBuddy catalog: %v; restore WorkBuddy catalog: %w", err, rollbackErr)
			}
			if rollbackErr := restore(codePath, codeBefore); rollbackErr != nil {
				return fmt.Errorf("write CodeBuddy catalog: %v; restore its original file: %w", err, rollbackErr)
			}
			return err
		}
	}
	return nil
}

type fileState struct {
	data   []byte
	mode   os.FileMode
	exists bool
}

func capture(file string) (fileState, error) {
	info, err := os.Stat(file)
	if os.IsNotExist(err) {
		return fileState{}, nil
	}
	if err != nil {
		return fileState{}, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fileState{}, err
	}
	return fileState{data: data, mode: info.Mode().Perm(), exists: true}, nil
}

func restore(file string, state fileState) error {
	if !state.exists {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	mode := state.mode
	if mode == 0 {
		mode = 0o600
	}
	return atomicfile.Write(file, state.data, mode, false)
}

func mergeFile(file string, model Model) ([]byte, error) {
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return Merge([]byte("[]"), model)
	}
	if err != nil {
		return nil, err
	}
	return Merge(raw, model)
}
