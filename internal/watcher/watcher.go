// Package watcher runs a sequential polling loop and delivers results on a
// channel with latest-value-wins semantics.
package watcher

import (
	"context"
	"time"
)

// Result is one delivery: either a value or an error.
type Result[T any] struct {
	// Value is nil when Err is set.
	Value *T
	// Err is set when the fetch failed. Polling continues.
	Err error
	// FetchedAt is when this delivery was produced.
	FetchedAt time.Time
	// Coalesced counts earlier deliveries that were replaced because the
	// consumer was slower than the polling interval.
	Coalesced int
}

// Fetch returns the current value. It reports changed as false when nothing new
// is available, for example because the upstream answered 304 Not Modified.
type Fetch[T any] func(ctx context.Context) (*T, bool, error)

// Run fetches immediately and then once per interval until ctx is done, then
// closes the channel. Fetches never overlap, so the effective cadence is the
// fetch duration plus the interval.
//
// The channel is buffered with one slot and holds the most recent delivery: if
// the consumer is slower than the interval, older deliveries are dropped and
// counted in Result.Coalesced instead of blocking the loop. The channel is meant
// for a single consumer; values are not broadcast.
func Run[T any](ctx context.Context, interval time.Duration, fetch Fetch[T]) <-chan Result[T] {
	out := make(chan Result[T], 1)

	go func() {
		defer close(out)

		for {
			value, changed, err := fetch(ctx)
			if ctx.Err() != nil {
				return
			}

			switch {
			case err != nil:
				deliver(out, Result[T]{Err: err, FetchedAt: time.Now()})
			case changed && value != nil:
				deliver(out, Result[T]{Value: value, FetchedAt: time.Now()})
			}

			if !wait(ctx, interval) {
				return
			}
		}
	}()

	return out
}

func deliver[T any](out chan Result[T], result Result[T]) {
	for {
		select {
		case out <- result:
			return
		default:
		}

		select {
		case dropped := <-out:
			result.Coalesced += dropped.Coalesced + 1
		default:
		}
	}
}

func wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
