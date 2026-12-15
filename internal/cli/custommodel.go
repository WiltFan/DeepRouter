package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// codexChatDiscussion is OpenAI's notice that Codex dropped Chat Completions.
const codexChatDiscussion = "https://github.com/openai/codex/discussions/7782"

// errCodexChatUnsupported is wire_api = "chat". Current Codex (0.95 and
// later; checked with 0.166.0) stops at config load with "`wire_api =
// "chat"` is no longer supported", so deeprouter refuses it before any
// file is written. It does not fall back to responses.
var errCodexChatUnsupported = errors.New("codex chat wire api is not supported")

// codexChatError is errCodexChatUnsupported with the explanation as its text.
func codexChatError() error {
	return chatWireError{codexChatLine()}
}

type chatWireError struct{ msg string }

func (e chatWireError) Error() string        { return e.msg }
func (e chatWireError) Is(target error) bool { return target == errCodexChatUnsupported }

func codexChatLine() string {
	return ui(
		`Chat Completions (wire_api = "chat") is not supported by current Codex. Codex 0.95 and later, including 0.166.0, refuses to load a config.toml with wire_api = "chat". Use responses (the default, POST /v1/responses). See `+codexChatDiscussion+`. Nothing was written.`,
		`当前 Codex 不支持 Chat Completions（wire_api = "chat"）。Codex 0.95 及以后的版本（包括 0.166.0）遇到 wire_api = "chat" 会拒绝加载 config.toml。请使用 responses（默认，POST /v1/responses）。详见 `+codexChatDiscussion+`。没有写入配置。`,
	)
}

// errModelIDInvalid is a typed or flag model id that cannot be a model id
// or would not be safe in a config file. It is a format error, not a test
// result.
var errModelIDInvalid = errors.New("invalid model id")

// maxModelIDLen bounds a typed or flag model id.
const maxModelIDLen = 200

func (e env) readModelLine(in *bufio.Reader, prompt string) (string, error) {
	backHint(e.stderr)
	for {
		fmt.Fprint(e.stderr, prompt)
		var line string
		var err error
		if file, ok := e.stdin.(*os.File); ok && isTerminal(file) && in.Buffered() == 0 {
			line, err = readMasked(file, e.stderr)
			if errors.Is(err, errMaskedUnavailable) {
				return "", errors.New(ui("Could not hide model input. Check your terminal settings.", "无法隐藏模型输入，请检查终端设置。"))
			}
			line = strings.TrimSpace(line)
		} else {
			line, err = readLine(in, e.stderr, "")
		}
		if err != nil {
			return "", err
		}
		if backCommand(line) {
			return "", errBack
		}
		if !looksLikeToken(line) {
			return line, nil
		}
		fmt.Fprintln(e.stderr, modelTokenLine())
	}
}

func looksLikeToken(value string) bool {
	value = strings.TrimSpace(value)
	return strings.HasPrefix(strings.ToLower(value), "sk-") || utf8.RuneCountInString(value) > 64
}

func modelTokenLine() string {
	return ui("This looks like a token, not a model id. Please enter it again.", "这看起来是令牌，不是模型 id，请重新输入")
}

func validateModelID(s string) error {
	if s == "" {
		return fmt.Errorf("%w: empty", errModelIDInvalid)
	}
	if !utf8.ValidString(s) {
		return fmt.Errorf("%w: not UTF-8", errModelIDInvalid)
	}
	if len(s) > maxModelIDLen {
		return fmt.Errorf("%w: too long", errModelIDInvalid)
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return fmt.Errorf("%w: control character or space", errModelIDInvalid)
		}
	}
	if !plausibleModelID(s) {
		return fmt.Errorf("%w: not a model id", errModelIDInvalid)
	}
	return nil
}

// flagModelError is a --*-model value that failed validateModelID.
func flagModelError(flagName, value string, err error) error {
	return fmt.Errorf("%s", ui(
		fmt.Sprintf("--%s %q is not a valid model id (empty, a yes/no answer, spaces, or control characters). Nothing was written.", flagName, value),
		fmt.Sprintf("--%s %q 不是有效的模型 id（为空、是 yes/no 之类的回答，或含空格、控制字符）。没有写入配置。", flagName, value),
	))
}

// validateFlagModel checks an explicit model flag. "default" and an empty
// value keep their old meaning and are not ids.
func validateFlagModel(flagName, raw string, explicit bool) error {
	if !explicit {
		return nil
	}
	v := strings.TrimSpace(raw)
	if v == "" || strings.EqualFold(v, "default") {
		return nil
	}
	if looksLikeToken(v) {
		return errors.New(modelTokenLine())
	}
	if err := validateModelID(raw); err != nil {
		// A surrounding space is trimmed, but a newline or control
		// character anywhere is refused.
		if strings.ContainsFunc(raw, unicode.IsControl) {
			return flagModelError(flagName, raw, err)
		}
		if err := validateModelID(v); err != nil {
			return flagModelError(flagName, raw, err)
		}
	}
	return nil
}
