// Package process launches child processes, streams their output in real time,
// and terminates them reliably — including all child processes they spawn.
//
// On Windows, termination uses `taskkill /F /T /PID` which kills the entire
// process tree (the process and every child it has spawned).
package process

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"time"
)

const killTimeout = 3 * time.Second

// Process wraps an exec.Cmd and provides clean shutdown semantics.
type Process struct {
	cmd  *exec.Cmd
	done chan struct{} // closed when cmd.Wait() returns
	err  error        // exit error, set before done is closed
}

// Start launches command using cmd /C so it runs in a Windows shell.
// Stdout and stderr are written directly to the terminal in real time.
// If ctx is cancelled the process is stopped automatically.
func Start(ctx context.Context, command string) (*Process, error) {
	cmd := exec.Command("cmd", "/C", command) //nolint:gosec
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start process: %w", err)
	}

	p := &Process{
		cmd:  cmd,
		done: make(chan struct{}),
	}

	go func() {
		defer close(p.done)
		p.err = cmd.Wait()
	}()

	// Stop the process if the context is cancelled.
	go func() {
		select {
		case <-ctx.Done():
			p.Stop()
		case <-p.done:
		}
	}()

	slog.Info("▶  server started", "pid", cmd.Process.Pid, "cmd", command)
	return p, nil
}

// Wait blocks until the process exits and returns its exit error (nil = success).
func (p *Process) Wait() error {
	<-p.done
	return p.err
}

// Done returns a channel closed when the process has fully exited.
func (p *Process) Done() <-chan struct{} {
	return p.done
}

// Stop kills the process and all its child processes using taskkill.
// Safe to call on an already-exited process.
func (p *Process) Stop() {
	if p.cmd.Process == nil {
		return
	}
	pid := p.cmd.Process.Pid
	slog.Debug("stopping process tree", "pid", pid)

	// /F = force, /T = include entire child tree
	kill := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid)) //nolint:gosec
	if err := kill.Run(); err != nil {
		// Process may have already exited — not a real error.
		slog.Debug("taskkill returned error (process may already be gone)", "err", err)
	}

	select {
	case <-p.done:
	case <-time.After(killTimeout):
		slog.Error("process still alive after taskkill", "pid", pid)
	}
}

// RunBuild runs a build command to completion.
// Output lines are prefixed with "[build] " for easy reading.
// The build is killed immediately if ctx is cancelled (e.g. a newer save arrived).
func RunBuild(ctx context.Context, command string) error {
	cmd := exec.Command("cmd", "/C", command) //nolint:gosec
	cmd.Stdout = newPrefixWriter(os.Stdout, "[build] ")
	cmd.Stderr = newPrefixWriter(os.Stderr, "[build] ")

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start build: %w", err)
	}

	// Kill the build if ctx is cancelled (a newer file change arrived).
	waitDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			if cmd.Process != nil {
				pid := cmd.Process.Pid
				kill := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(pid)) //nolint:gosec
				_ = kill.Run()
			}
		case <-waitDone:
		}
	}()

	err := cmd.Wait()
	close(waitDone)
	return err
}

// ─── prefixWriter ─────────────────────────────────────────────────────────────

type prefixWriter struct {
	w      io.Writer
	prefix []byte
	atBOL  bool
}

func newPrefixWriter(w io.Writer, prefix string) *prefixWriter {
	return &prefixWriter{w: w, prefix: []byte(prefix), atBOL: true}
}

func (pw *prefixWriter) Write(p []byte) (int, error) {
	total := 0
	for _, b := range p {
		if pw.atBOL {
			if _, err := pw.w.Write(pw.prefix); err != nil {
				return total, err
			}
			pw.atBOL = false
		}
		if _, err := pw.w.Write([]byte{b}); err != nil {
			return total, err
		}
		total++
		if b == '\n' {
			pw.atBOL = true
		}
	}
	return total, nil
}
