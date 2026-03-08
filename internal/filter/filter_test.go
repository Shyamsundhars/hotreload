package filter_test

import (
	"testing"

	"hotreload/internal/filter"
)

func TestShouldIgnoreDir(t *testing.T) {
	cases := []struct {
		path   string
		ignore bool
	}{
		{".git", true},
		{"node_modules", true},
		{"vendor", true},
		{".idea", true},
		{".hidden", true},
		{"src", false},
		{"cmd", false},
		{"internal", false},
		{"testserver", false},
	}
	for _, c := range cases {
		got := filter.ShouldIgnoreDir(c.path)
		if got != c.ignore {
			t.Errorf("ShouldIgnoreDir(%q) = %v, want %v", c.path, got, c.ignore)
		}
	}
}

func TestShouldIgnoreEvent(t *testing.T) {
	cases := []struct {
		path   string
		ignore bool
	}{
		{"main.go~", true},
		{"#main.go#", true},
		{".#main.go", true},
		{"file.swp", true},
		{"file.tmp", true},
		{"Thumbs.db", true},
		{"desktop.ini", true},
		{"4913", true},
		{".git/config", true},
		{"node_modules/lodash/index.js", true},
		{"main.go", false},
		{"internal/engine/engine.go", false},
		{"config.yaml", false},
	}
	for _, c := range cases {
		got := filter.ShouldIgnoreEvent(c.path)
		if got != c.ignore {
			t.Errorf("ShouldIgnoreEvent(%q) = %v, want %v", c.path, got, c.ignore)
		}
	}
}
