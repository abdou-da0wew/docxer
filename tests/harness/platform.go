package harness

import (
	"runtime"
	"strings"
)

func Executable(name string) string {
	if runtime.GOOS == "windows" {
		if !strings.HasSuffix(name, ".exe") {
			return name + ".exe"
		}
	}
	return name
}

func IsWindows() bool {
	return runtime.GOOS == "windows"
}

func LineSep() string {
	if IsWindows() {
		return "\r\n"
	}
	return "\n"
}

func NormalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}
