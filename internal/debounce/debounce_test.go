package debounce_test

import (
	"testing"
	"time"

	"hotreload/internal/debounce"
)

const testDelay = 50 * time.Millisecond

func waitSignal(t *testing.T, db *debounce.Debouncer, timeout time.Duration) bool {
	t.Helper()
	select {
	case <-db.C():
		return true
	case <-time.After(timeout):
		return false
	}
}

func TestSingleTrigger(t *testing.T) {
	db := debounce.New(testDelay)
	defer db.Stop()
	db.Trigger()
	if !waitSignal(t, db, testDelay*5) {
		t.Fatal("expected a signal after single trigger, got none")
	}
}

func TestBurstCoalesced(t *testing.T) {
	db := debounce.New(testDelay)
	defer db.Stop()
	for i := 0; i < 20; i++ {
		db.Trigger()
		time.Sleep(time.Millisecond)
	}
	if !waitSignal(t, db, testDelay*5) {
		t.Fatal("expected one signal for burst of triggers, got none")
	}
	if waitSignal(t, db, testDelay*3) {
		t.Fatal("expected no second signal after burst")
	}
}

func TestDelayRespected(t *testing.T) {
	db := debounce.New(testDelay)
	defer db.Stop()
	db.Trigger()
	if waitSignal(t, db, testDelay/2) {
		t.Fatal("signal fired before quiet period elapsed")
	}
	if !waitSignal(t, db, testDelay*3) {
		t.Fatal("signal never fired after quiet period")
	}
}

func TestResetOnRetrigger(t *testing.T) {
	db := debounce.New(testDelay)
	defer db.Stop()
	db.Trigger()
	time.Sleep(testDelay / 2)
	db.Trigger()
	if waitSignal(t, db, testDelay/2) {
		t.Fatal("signal fired too early — clock was not reset")
	}
	if !waitSignal(t, db, testDelay*3) {
		t.Fatal("signal never arrived after retrigger")
	}
}

func TestStop(t *testing.T) {
	db := debounce.New(testDelay)
	db.Trigger()
	db.Stop()
	if waitSignal(t, db, testDelay*3) {
		t.Fatal("signal fired after Stop() was called")
	}
}
