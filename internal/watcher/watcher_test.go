package watcher

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

var errFetchFailed = errors.New("fetch failed")

func receive(t *testing.T, updates <-chan Result[int], timeout time.Duration) (Result[int], bool) {
	t.Helper()

	select {
	case update, open := <-updates:
		return update, open
	case <-time.After(timeout):
		t.Fatalf("no delivery within %s", timeout)

		return Result[int]{}, false
	}
}

func TestRunDeliversImmediately(t *testing.T) {
	var calls atomic.Int64

	updates := Run(t.Context(), time.Hour, func(context.Context) (*int, bool, error) {
		calls.Add(1)

		value := 7

		return &value, true, nil
	})

	update, open := receive(t, updates, time.Second)
	if !open {
		t.Fatal("channel closed before the first delivery")
	}

	if update.Value == nil || *update.Value != 7 || update.Err != nil {
		t.Errorf("update = %+v", update)
	}

	if update.FetchedAt.IsZero() {
		t.Error("FetchedAt is zero")
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("calls = %d, want 1", got)
	}
}

func TestRunPollsAtInterval(t *testing.T) {
	var counter atomic.Int64

	updates := Run(t.Context(), 2*time.Millisecond, func(context.Context) (*int, bool, error) {
		value := int(counter.Add(1))

		return &value, true, nil
	})

	for expected := 1; expected <= 3; expected++ {
		update, open := receive(t, updates, time.Second)
		if !open {
			t.Fatalf("channel closed before delivery %d", expected)
		}

		if update.Value == nil || *update.Value < expected {
			t.Fatalf("delivery %d = %+v", expected, update)
		}
	}
}

func TestRunSkipsUnchangedValues(t *testing.T) {
	value := 1

	updates := Run(t.Context(), time.Millisecond, func(context.Context) (*int, bool, error) {
		return &value, false, nil
	})

	select {
	case update := <-updates:
		t.Fatalf("unexpected delivery: %+v", update)
	case <-time.After(30 * time.Millisecond):
	}
}

func TestRunSkipsNilValues(t *testing.T) {
	updates := Run(t.Context(), time.Millisecond, func(context.Context) (*int, bool, error) {
		return nil, true, nil
	})

	select {
	case update := <-updates:
		t.Fatalf("unexpected delivery: %+v", update)
	case <-time.After(30 * time.Millisecond):
	}
}

func TestRunDeliversErrorsAndContinues(t *testing.T) {
	var calls atomic.Int64

	updates := Run(t.Context(), time.Millisecond, func(context.Context) (*int, bool, error) {
		if calls.Add(1) == 1 {
			return nil, false, errFetchFailed
		}

		value := 3

		return &value, true, nil
	})

	first, open := receive(t, updates, time.Second)
	if !open {
		t.Fatal("channel closed before the error delivery")
	}

	if !errors.Is(first.Err, errFetchFailed) || first.Value != nil {
		t.Errorf("error delivery = %+v", first)
	}

	second, open := receive(t, updates, time.Second)
	if !open {
		t.Fatal("polling stopped after an error")
	}

	if second.Err != nil || second.Value == nil || *second.Value != 3 {
		t.Errorf("recovery delivery = %+v", second)
	}
}

func TestRunCoalescesForSlowConsumer(t *testing.T) {
	var counter atomic.Int64

	updates := Run(t.Context(), time.Millisecond, func(context.Context) (*int, bool, error) {
		value := int(counter.Add(1))

		return &value, true, nil
	})

	time.Sleep(50 * time.Millisecond)

	update, open := receive(t, updates, time.Second)
	if !open {
		t.Fatal("channel closed before delivery")
	}

	if update.Coalesced == 0 {
		t.Error("Coalesced = 0, want dropped deliveries to be counted")
	}
}

func TestRunClosesChannelOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())

	value := 1

	updates := Run(ctx, time.Hour, func(context.Context) (*int, bool, error) {
		return &value, true, nil
	})

	receive(t, updates, time.Second)
	cancel()

	deadline := time.After(time.Second)

	for {
		select {
		case _, open := <-updates:
			if !open {
				return
			}
		case <-deadline:
			t.Fatal("channel was not closed after cancel")
		}
	}
}

func TestRunStopsPromptlyWhileWaiting(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())

	value := 1
	done := make(chan struct{})

	go func() {
		defer close(done)

		for range Run(ctx, time.Hour, func(context.Context) (*int, bool, error) {
			return &value, true, nil
		}) {
			cancel()
		}
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}
