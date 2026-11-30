// Command main demonstrates goroutines: a worker pool, a mutex-guarded
// shared counter and context-based cancellation.
package main

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Result is the outcome of processing a single job.
type Result struct {
	Input    int
	Output   int
	WorkerID int
}

// worker reads jobs until the channel is closed and sends back the square of
// each input.
func worker(id int, jobs <-chan int, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for n := range jobs {
		results <- Result{Input: n, Output: n * n, WorkerID: id}
	}
}

// RunWorkerPool processes inputs using numWorkers goroutines and returns the
// results sorted by input. A numWorkers below 1 is treated as 1.
func RunWorkerPool(numWorkers int, inputs []int) []Result {
	if numWorkers < 1 {
		numWorkers = 1
	}

	jobs := make(chan int)
	results := make(chan Result, len(inputs))

	var wg sync.WaitGroup
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	for _, in := range inputs {
		jobs <- in
	}
	close(jobs)

	wg.Wait()
	close(results)

	out := make([]Result, 0, len(inputs))
	for r := range results {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Input < out[j].Input })
	return out
}

// CountConcurrently starts the given number of goroutines, each incrementing a
// shared counter incrementsEach times under a mutex, and returns the total.
func CountConcurrently(goroutines, incrementsEach int) int {
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		counter int
	)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < incrementsEach; j++ {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return counter
}

// TickUntilDone counts ticks at the given interval in a goroutine until ctx is
// done, then returns the number of ticks seen and ctx's error. The goroutine
// always exits before the function returns.
func TickUntilDone(ctx context.Context, interval time.Duration) (int, error) {
	ticks := make(chan int, 1)
	go func() {
		defer close(ticks)
		t := time.NewTicker(interval)
		defer t.Stop()
		n := 0
		for {
			select {
			case <-ctx.Done():
				ticks <- n
				return
			case <-t.C:
				n++
			}
		}
	}()
	return <-ticks, ctx.Err()
}

func main() {
	inputs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println("Worker pool (3 workers, 10 jobs):")
	for _, r := range RunWorkerPool(3, inputs) {
		fmt.Printf("  %d squared = %d\n", r.Input, r.Output)
	}

	const goroutines, increments = 50, 1000
	fmt.Printf("Mutex counter: %d goroutines x %d increments = %d\n",
		goroutines, increments, CountConcurrently(goroutines, increments))

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	ticks, err := TickUntilDone(ctx, 10*time.Millisecond)
	fmt.Printf("Context: ticker goroutine stopped (%v), saw ticks: %t\n", err, ticks > 0)
}
