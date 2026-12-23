package apply

import (
	"os/exec"
	"regexp"
	"runtime"
	"strconv"

	"github.com/zfg5118/deeprouter/internal/codex"
)

var windowsVersion = regexp.MustCompile(`(?:^|[^0-9.])[0-9]+\.[0-9]+\.([0-9]+)\.([0-9]+)(?:$|[^0-9.])`)

func parseWindowsBuild(version string) (build, revision int, ok bool) {
	match := windowsVersion.FindStringSubmatch(version)
	if match == nil {
		return 0, 0, false
	}
	build, buildErr := strconv.Atoi(match[1])
	revision, revisionErr := strconv.Atoi(match[2])
	return build, revision, buildErr == nil && revisionErr == nil
}

func sandboxForVersion(version string) codex.WindowsSandbox {
	build, revision, ok := parseWindowsBuild(version)
	if ok && (build > 26200 || ((build == 26100 || build == 26200) && revision >= 9278)) {
		return codex.PreferMXC
	}
	return codex.Unelevated
}

func windowsSandbox() codex.WindowsSandbox {
	if runtime.GOOS != "windows" {
		return 0
	}
	version, err := exec.Command("cmd.exe", "/d", "/c", "ver").Output()
	if err != nil {
		return codex.Unelevated
	}
	return sandboxForVersion(string(version))
}
