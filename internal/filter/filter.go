// Package filter decides which paths and files the watcher should ignore.
package filter

import (
	"path/filepath"
	"strings"
)

var ignoredDirs = map[string]bool{
	".git":         true,
	".hg":          true,
	".svn":         true,
	"node_modules": true,
	"vendor":       true,
	".idea":        true,
	".vscode":      true,
	"__pycache__":  true,
	".cache":       true,
	"dist":         true,
	"target":       true,
	".next":        true,
	".nuxt":        true,
	"coverage":     true,
	".terraform":   true,
}

var ignoredExts = map[string]bool{
	".swp":  true,
	".swx":  true,
	".swo":  true,
	".tmp":  true,
	".bak":  true,
	".orig": true,
}

// ShouldIgnoreDir returns true if the directory should be skipped entirely.
func ShouldIgnoreDir(path string) bool {
	base := filepath.Base(path)
	if len(base) > 1 && base[0] == '.' {
		return true
	}
	return ignoredDirs[base]
}

// ShouldIgnoreEvent returns true if a file-change event should not trigger a rebuild.
func ShouldIgnoreEvent(path string) bool {
	clean := filepath.ToSlash(filepath.Clean(path))
	for _, part := range strings.Split(clean, "/") {
		if ignoredDirs[part] {
			return true
		}
	}

	base := filepath.Base(path)

	if strings.HasSuffix(base, "~") {
		return true
	}
	if strings.HasPrefix(base, "#") && strings.HasSuffix(base, "#") {
		return true
	}
	if strings.HasPrefix(base, ".#") {
		return true
	}
	if base == ".DS_Store" || base == "Thumbs.db" || base == "desktop.ini" {
		return true
	}
	if base == "4913" {
		return true
	}

	ext := strings.ToLower(filepath.Ext(base))
	return ignoredExts[ext]
}
