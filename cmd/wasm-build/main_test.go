// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package main

import "testing"

func TestCheckTinyGoVersion(t *testing.T) {
	valid := []string{
		"tinygo version 0.45.0 darwin/arm64 (using go version go1.26.8 and LLVM version 22.1.4)",
		"tinygo version 0.45.1 linux/amd64 (using go version go1.26.8 and LLVM version 22.1.4)",
		"tinygo version 0.46.0 linux/amd64",
		"tinygo version 1.0.0 linux/amd64",
	}
	for _, line := range valid {
		if err := checkTinyGoVersion(line); err != nil {
			t.Errorf("checkTinyGoVersion(%q) unexpected error: %v", line, err)
		}
	}

	invalid := []string{
		"",
		"go version go1.26.8 darwin/arm64",
		"tinygo version 0.44.0 darwin/arm64 (using go version go1.26.8 and LLVM version 22.1.4)",
		"tinygo version 0.43.0 linux/amd64",
		"tinygo version 0.45.0-dev-abcdef12 darwin/arm64",
		"tinygo version 0.45 linux/amd64",
	}
	for _, line := range invalid {
		if err := checkTinyGoVersion(line); err == nil {
			t.Errorf("checkTinyGoVersion(%q) succeeded, want error", line)
		}
	}
}
