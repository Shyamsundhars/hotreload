package main

import (
	"context"
	"log"
	"time"
)

// startWorker runs a background loop that logs its heartbeat every second.
//
// This exists purely to demonstrate real-time log streaming. Because hotreload
// sets cmd.Stdout = os.Stdout directly (no buffering), you will see each
// heartbeat line appear immediately as it is printed — not in a batch when the
// process exits.
//
// When hotreload kills this process to restart it, the context is cancelled,
// the worker exits cleanly, and the log line "[worker] stopped" appears before
// the process dies — proving the shutdown path works correctly.
func startWorker(ctx context.Context) {
	log.Printf("[worker] started — will log every second to prove real-time streaming")

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	count := 0
	for {
		select {
		case <-ctx.Done():
			log.Printf("[worker] stopped after %d heartbeats", count)
			return
		case t := <-ticker.C:
			count++
			log.Printf("[worker] heartbeat #%d at %s (version=%s)",
				count, t.Format("15:04:05"), Version)
		}
	}
}
