// Package workerpool runs a bounded number of jobs and joins every worker
// before returning results to its caller.
package workerpool

import (
	"context"
	"fmt"
	"sync"
)

// Job is one unit of work submitted to a pool.
type Job struct {
	ID    int
	Value int
}

// Result is the value produced for a job.
type Result struct {
	JobID int
	Value int
}

// Processor performs one job. A pool may call it concurrently, and a
// processor should stop promptly when ctx is canceled.
type Processor func(context.Context, Job) (Result, error)

// Run processes jobs with at most workerCount processors at once. The first
// processor error cancels the remaining work. On success, results arrive in
// completion order; callers can use JobID to restore input order if needed.
func Run(parent context.Context, jobs []Job, workerCount int, process Processor) ([]Result, error) {
	if parent == nil {
		return nil, fmt.Errorf("workerpool: parent context is nil")
	}
	if workerCount < 1 {
		return nil, fmt.Errorf("workerpool: worker count must be positive")
	}
	if process == nil {
		return nil, fmt.Errorf("workerpool: processor is nil")
	}

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	jobQueue := make(chan Job)
	resultQueue := make(chan Result)
	var workers sync.WaitGroup
	var firstError error
	var errorOnce sync.Once

	worker := func() {
		defer workers.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case job, ok := <-jobQueue:
				if !ok {
					return
				}

				result, err := process(ctx, job)
				if err != nil {
					errorOnce.Do(func() {
						firstError = fmt.Errorf("process job %d: %w", job.ID, err)
						cancel()
					})
					return
				}

				select {
				case resultQueue <- result:
				case <-ctx.Done():
					return
				}
			}
		}
	}

	workers.Add(workerCount)
	for range workerCount {
		go worker()
	}

	go func() {
		defer close(jobQueue)
		for _, job := range jobs {
			select {
			case jobQueue <- job:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		workers.Wait()
		close(resultQueue)
	}()

	results := make([]Result, 0, len(jobs))
	for result := range resultQueue {
		results = append(results, result)
	}
	if firstError != nil {
		return nil, firstError
	}
	if err := parent.Err(); err != nil {
		return nil, fmt.Errorf("workerpool: work canceled: %w", err)
	}
	return results, nil
}
