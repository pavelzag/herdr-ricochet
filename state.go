package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func stateFilePath() string {
	if dir := strings.TrimSpace(os.Getenv("HERDR_PLUGIN_STATE_DIR")); dir != "" {
		return filepath.Join(dir, "highscore.txt")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "state", "herdr-ricochet", "highscore.txt")
	}
	return ""
}

func loadBestRound() int {
	p := stateFilePath()
	if p == "" {
		return 0
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return 0
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || v < 0 {
		return 0
	}
	return v
}

func saveBestRound(round int) {
	p := stateFilePath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte(strconv.Itoa(round)+"\n"), 0o644)
}
