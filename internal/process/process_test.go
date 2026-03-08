package process_test

import (
	"context"
	"testing"
	"time"

	"hotreload/internal/process"
)

func TestStartAndStop(t *testing.T) {
	ctx := context.Background()
	p, err := process.Start(ctx, "powershell -Command Start-Sleep -Seconds 60")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	select {
	case <-p.Done():
		t.Fatal("process exited before Stop was called")
	default:
	}

	p.Stop()

	select {
	case <-p.Done():
		// expected
	case <-time.After(8 * time.Second):
		t.Fatal("process did not stop within timeout")
	}
}

func TestContextCancellationStopsProcess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p, err := process.Start(ctx, "powershell -Command Start-Sleep -Seconds 60")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	cancel()

	select {
	case <-p.Done():
		// expected
	case <-time.After(8 * time.Second):
		t.Fatal("process did not stop after context cancellation")
	}
}

func TestRunBuildSuccess(t *testing.T) {
	ctx := context.Background()
	if err := process.RunBuild(ctx, "cmd /C exit 0"); err != nil {
		t.Errorf("RunBuild success: unexpected error: %v", err)
	}
}

func TestRunBuildFailure(t *testing.T) {
	ctx := context.Background()
	if err := process.RunBuild(ctx, "cmd /C exit 1"); err == nil {
		t.Error("RunBuild failure: expected error, got nil")
	}
}

func TestRunBuildCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- process.RunBuild(ctx, "powershell -Command Start-Sleep -Seconds 60")
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Error("expected error from cancelled build, got nil")
		}
	case <-time.After(8 * time.Second):
		t.Fatal("RunBuild did not return after context cancellation")
	}
}

func TestStopAlreadyExited(t *testing.T) {
	ctx := context.Background()
	p, err := process.Start(ctx, "cmd /C exit 0")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	p.Wait()
	p.Stop() // must not panic or hang
}
