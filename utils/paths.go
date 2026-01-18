package utils

import (
	"os"
	"path/filepath"
	"strings"
)

// ExpandPath заменяет ~ на домашнюю директорию
func ExpandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}
