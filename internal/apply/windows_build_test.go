package apply

import (
	"testing"

	"github.com/zfg5118/deeprouter/internal/codex"
)

func TestWindowsBuild(t *testing.T) {
	for _, tc := range []struct {
		version         string
		build, revision int
		want            codex.WindowsSandbox
	}{
		{"10.0.19045.9999", 19045, 9999, codex.Unelevated},
		{"10.0.22631.9999", 22631, 9999, codex.Unelevated},
		{"10.0.26100.9277", 26100, 9277, codex.Unelevated},
		{"\r\nMicrosoft Windows [版本 10.0.26100.9278]\r\n", 26100, 9278, codex.PreferMXC},
		{"10.0.26100.10000", 26100, 10000, codex.PreferMXC},
		{"10.0.26200.9277", 26200, 9277, codex.Unelevated},
		{"Microsoft Windows [Version 10.0.26200.9278]", 26200, 9278, codex.PreferMXC},
		{"10.0.26200.9279", 26200, 9279, codex.PreferMXC},
		{"10.0.26201.0", 26201, 0, codex.PreferMXC},
	} {
		build, revision, ok := parseWindowsBuild(tc.version)
		if !ok || build != tc.build || revision != tc.revision || sandboxForVersion(tc.version) != tc.want {
			t.Errorf("%q: got %d.%d, ok=%v, sandbox=%v", tc.version, build, revision, ok, sandboxForVersion(tc.version))
		}
	}
	for _, version := range []string{"", "unknown", "10.0.26200", "10.0.26200.bad", "10.0.26200.999999999999999999999"} {
		if _, _, ok := parseWindowsBuild(version); ok || sandboxForVersion(version) != codex.Unelevated {
			t.Errorf("expected fallback for %q", version)
		}
	}
}
