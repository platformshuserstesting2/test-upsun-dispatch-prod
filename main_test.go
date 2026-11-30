package main

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRunWorkerPool(t *testing.T) {
	tests := []struct {
		name    string
		workers int
		inputs  []int
	}{
		{"normal", 4, []int{5, 3, 1, 4, 2, 9, 8, 7, 6}},
		{"empty", 3, nil},
		{"workers greater than jobs", 10, []int{2, 1}},
		{"single worker", 1, []int{3, 2, 1}},
		{"zero workers falls back to one", 0, []int{4, 3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RunWorkerPool(tc.workers, tc.inputs)
			if len(got) != len(tc.inputs) {
				t.Fatalf("got %d results, want %d", len(got), len(tc.inputs))
			}
			want := map[int]int{}
			for _, in := range tc.inputs {
				want[in] = in * in
			}
			for i, r := range got {
				if i > 0 && got[i-1].Input > r.Input {
					t.Errorf("results not sorted at index %d", i)
				}
				if r.Output != want[r.Input] {
					t.Errorf("input %d: got %d, want %d", r.Input, r.Output, want[r.Input])
				}
				delete(want, r.Input)
			}
			if len(want) != 0 {
				t.Errorf("inputs not processed: %v", want)
			}
		})
	}
}

func TestCountConcurrently(t *testing.T) {
	tests := []struct {
		goroutines, increments, want int
	}{
		{0, 100, 0},
		{1, 1000, 1000},
		{50, 1000, 50000},
	}
	for _, tc := range tests {
		if got := CountConcurrently(tc.goroutines, tc.increments); got != tc.want {
			t.Errorf("CountConcurrently(%d, %d) = %d, want %d",
				tc.goroutines, tc.increments, got, tc.want)
		}
	}
}

// tickGoroutineRunning reports whether a goroutine started by TickUntilDone
// is still alive. Unlike a global goroutine count, it is not affected by
// goroutines left over from other tests.
func tickGoroutineRunning() bool {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	return strings.Contains(string(buf), "main.TickUntilDone.func")
}

func TestTickUntilDoneCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := TickUntilDone(ctx, time.Millisecond)
	if err != context.Canceled {
		t.Fatalf("err = %v, want context.Canceled", err)
	}

	// The goroutine's last step is closing its channel; give it a moment to
	// return.
	deadline := time.Now().Add(5 * time.Second)
	for tickGoroutineRunning() && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if tickGoroutineRunning() {
		t.Error("goroutine leak: TickUntilDone goroutine still running")
	}
}

func TestTickUntilDoneInvalidInterval(t *testing.T) {
	for _, interval := range []time.Duration{0, -time.Millisecond} {
		n, err := TickUntilDone(context.Background(), interval)
		if err == nil || n != 0 {
			t.Errorf("TickUntilDone(ctx, %v) = %d, %v; want 0 and an error", interval, n, err)
		}
	}
}

func TestTickUntilDoneTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := TickUntilDone(ctx, 5*time.Millisecond)
	if err != context.DeadlineExceeded {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}
