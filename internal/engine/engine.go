// Package engine orchestrates the watch → debounce → build → run lifecycle.
//
// Key behaviours:
//   - Triggers an initial build immediately on startup (no file change needed).
//   - A new file change while a build is running cancels the old build instantly.
//   - A failed build keeps the old server alive so you still have a live endpoint.
//   - Crash-loop protection: if the server exits within 2 s three times in a row,
//     the engine stops auto-restarting until the next file save.
package engine

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"hotreload/internal/debounce"
	"hotreload/internal/process"
	"hotreload/internal/watcher"
)

const (
	debounceDelay      = 150 * time.Millisecond
	crashFastThreshold = 2 * time.Second
	crashMaxFast       = 3
)

// Engine orchestrates the watch-build-run lifecycle.
type Engine struct {
	root     string
	buildCmd string
	execCmd  string
}

// New creates an Engine.
func New(root, buildCmd, execCmd string) *Engine {
	return &Engine{root: root, buildCmd: buildCmd, execCmd: execCmd}
}

// Run starts the engine and blocks until ctx is cancelled.
func (e *Engine) Run(ctx context.Context) error {
	w, err := watcher.New(e.root)
	if err != nil {
		return err
	}
	defer w.Close()

	db := debounce.New(debounceDelay)
	defer db.Stop()

	// Feed file-change events into the debouncer.
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-w.Events():
				if !ok {
					return
				}
				slog.Debug("file changed", "path", ev.Path, "op", ev.Op.String())
				db.Trigger()
			case watchErr, ok := <-w.Errors():
				if !ok {
					return
				}
				slog.Warn("watcher error", "err", watchErr)
			}
		}
	}()

	// Trigger the first build immediately — no save needed.
	db.Trigger()

	lc := &lifecycle{buildCmd: e.buildCmd, execCmd: e.execCmd}

	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down...")
			lc.shutdown()
			return nil
		case <-db.C():
			slog.Info("🔄  change detected — rebuilding")
			lc.rebuild(ctx)
		}
	}
}

// ─── lifecycle ────────────────────────────────────────────────────────────────

type lifecycle struct {
	buildCmd string
	execCmd  string

	mu             sync.Mutex
	buildCancel    context.CancelFunc
	currentSrv     *process.Process
	fastCrashCount int
	lastStartTime  time.Time
}

func (lc *lifecycle) rebuild(ctx context.Context) {
	lc.mu.Lock()
	if lc.buildCancel != nil {
		lc.buildCancel()
	}
	buildCtx, cancel := context.WithCancel(ctx)
	lc.buildCancel = cancel
	lc.fastCrashCount = 0
	lc.mu.Unlock()

	go func() {
		defer cancel()

		// 1. Build
		start := time.Now()
		slog.Info("⚙  building", "cmd", lc.buildCmd)

		if err := process.RunBuild(buildCtx, lc.buildCmd); err != nil {
			if buildCtx.Err() != nil {
				slog.Info("⏭  build cancelled (newer change arrived)")
				return
			}
			slog.Error("✗  build failed",
				"err", err,
				"elapsed", time.Since(start).Round(time.Millisecond),
			)
			slog.Info("   old server kept running — fix the error and save again")
			return
		}
		slog.Info("✔  build succeeded", "elapsed", time.Since(start).Round(time.Millisecond))

		// 2. Check we haven't been superseded by a newer build.
		if buildCtx.Err() != nil {
			slog.Info("⏭  build result discarded (newer change arrived)")
			return
		}

		// 3. Stop old server.
		lc.mu.Lock()
		old := lc.currentSrv
		lc.currentSrv = nil
		lc.mu.Unlock()

		if old != nil {
			slog.Info("■  stopping old server")
			old.Stop()
		}

		// 4. Start new server.
		srv, err := process.Start(ctx, lc.execCmd)
		if err != nil {
			slog.Error("failed to start server", "err", err)
			return
		}

		lc.mu.Lock()
		if buildCtx.Err() != nil {
			lc.mu.Unlock()
			srv.Stop()
			return
		}
		lc.currentSrv = srv
		lc.lastStartTime = time.Now()
		lc.mu.Unlock()

		// 5. Monitor for crashes.
		go lc.monitorServer(ctx, srv)
	}()
}

func (lc *lifecycle) monitorServer(ctx context.Context, srv *process.Process) {
	exitErr := srv.Wait()

	if ctx.Err() != nil {
		return
	}

	lc.mu.Lock()
	isCurrent := lc.currentSrv == srv
	if isCurrent {
		lc.currentSrv = nil
	}
	uptime := time.Since(lc.lastStartTime)
	if uptime < crashFastThreshold {
		lc.fastCrashCount++
	} else {
		lc.fastCrashCount = 0
	}
	count := lc.fastCrashCount
	lc.mu.Unlock()

	if !isCurrent {
		return
	}

	if exitErr != nil {
		slog.Error("✗  server crashed", "err", exitErr)
	} else {
		slog.Info("■  server exited cleanly")
	}

	if count >= crashMaxFast {
		slog.Error("crash loop detected — save a file to try again", "crashes", count)
		return
	}

	slog.Info("server stopped — waiting for next file change")
}

func (lc *lifecycle) shutdown() {
	lc.mu.Lock()
	if lc.buildCancel != nil {
		lc.buildCancel()
	}
	srv := lc.currentSrv
	lc.currentSrv = nil
	lc.mu.Unlock()

	if srv != nil {
		slog.Info("■  stopping server")
		srv.Stop()
	}
}
