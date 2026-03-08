// Package watcher provides recursive directory watching built on fsnotify.
// It dynamically adds newly created subdirectories and handles deletions
// gracefully. Works on Windows, Linux, and macOS.
package watcher

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/fsnotify/fsnotify"
	"hotreload/internal/filter"
)

// Event represents a single filesystem change.
type Event struct {
	Path string
	Op   fsnotify.Op
}

// Watcher watches a directory tree and delivers events on Events().
type Watcher struct {
	fw      *fsnotify.Watcher
	events  chan Event
	errors  chan error
	quit    chan struct{}
	watched atomic.Int64
}

// New creates a Watcher rooted at root, walks the tree immediately, and
// starts a background goroutine to forward events.
func New(root string) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		fw:     fw,
		events: make(chan Event, 256),
		errors: make(chan error, 16),
		quit:   make(chan struct{}),
	}

	if err := w.walkAndAdd(root); err != nil {
		_ = fw.Close()
		return nil, err
	}

	slog.Info("watcher initialised", "root", root, "dirs_watched", w.watched.Load())
	go w.loop()
	return w, nil
}

func (w *Watcher) walkAndAdd(root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			slog.Warn("walk error", "path", path, "err", err)
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if filter.ShouldIgnoreDir(path) {
			slog.Debug("skipping ignored directory", "path", path)
			return filepath.SkipDir
		}
		if addErr := w.fw.Add(path); addErr != nil {
			slog.Warn("failed to add watch (OS limit?)", "path", path, "err", addErr)
			return nil
		}
		w.watched.Add(1)
		slog.Debug("watching directory", "path", path)
		return nil
	})
}

func (w *Watcher) loop() {
	defer close(w.events)
	defer close(w.errors)

	for {
		select {
		case <-w.quit:
			return

		case event, ok := <-w.fw.Events:
			if !ok {
				return
			}
			if filter.ShouldIgnoreEvent(event.Name) {
				slog.Debug("ignoring filtered event", "path", event.Name)
				continue
			}
			// Dynamically watch newly created subdirectories.
			if event.Has(fsnotify.Create) {
				if info, statErr := os.Stat(event.Name); statErr == nil && info.IsDir() {
					if !filter.ShouldIgnoreDir(event.Name) {
						slog.Debug("new directory, adding watch", "path", event.Name)
						_ = w.walkAndAdd(event.Name)
					}
				}
			}
			select {
			case w.events <- Event{Path: event.Name, Op: event.Op}:
			default:
				slog.Debug("event channel full, dropping event", "path", event.Name)
			}

		case err, ok := <-w.fw.Errors:
			if !ok {
				return
			}
			select {
			case w.errors <- err:
			default:
			}
		}
	}
}

// Events returns the channel on which filesystem events are delivered.
func (w *Watcher) Events() <-chan Event { return w.events }

// Errors returns the channel on which watcher errors are delivered.
func (w *Watcher) Errors() <-chan error { return w.errors }

// Close shuts down the watcher and releases all OS resources.
func (w *Watcher) Close() error {
	close(w.quit)
	return w.fw.Close()
}
