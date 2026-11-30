package main

import (
	"context"
	"runtime"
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

func TestTickUntilDoneCancelled(t *testing.T) {
	before := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := TickUntilDone(ctx, time.Millisecond)
	if err != context.Canceled {
		t.Fatalf("err = %v, want context.Canceled", err)
	}

	// The goroutine closes its channel on exit; allow the runtime a moment
	// to reflect that in the goroutine count.
	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Errorf("goroutine leak: %d before, %d after", before, after)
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
