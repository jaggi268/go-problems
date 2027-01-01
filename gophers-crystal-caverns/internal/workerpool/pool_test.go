package workerpool

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	jobs := []Job{{ID: 1, Value: 3}, {ID: 2, Value: 4}, {ID: 3, Value: 5}}
	process := func(_ context.Context, job Job) (Result, error) {
		return Result{JobID: job.ID, Value: job.Value * job.Value}, nil
	}

	tests := []struct {
		name    string
		workers int
	}{
		{name: "one worker", workers: 1},
		{name: "several workers", workers: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Run(context.Background(), jobs, tt.workers, process)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			sort.Slice(got, func(i, j int) bool { return got[i].JobID < got[j].JobID })
			want := []Result{{JobID: 1, Value: 9}, {JobID: 2, Value: 16}, {JobID: 3, Value: 25}}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Run() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestRunRejectsInvalidSetup(t *testing.T) {
	process := func(_ context.Context, job Job) (Result, error) { return Result{JobID: job.ID}, nil }
	tests := []struct {
		name    string
		ctx     context.Context
		workers int
		process Processor
		want    string
	}{
		{name: "nil context", workers: 1, process: process, want: "parent context is nil"},
		{name: "zero workers", ctx: context.Background(), workers: 0, process: process, want: "worker count must be positive"},
		{name: "nil processor", ctx: context.Background(), workers: 1, want: "processor is nil"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Run(tt.ctx, nil, tt.workers, tt.process)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Run() error = %v, want text %q", err, tt.want)
			}
		})
	}
}

func TestRunWrapsProcessorError(t *testing.T) {
	wantErr := errors.New("broken parcel")
	process := func(_ context.Context, job Job) (Result, error) {
		if job.ID == 2 {
			return Result{}, wantErr
		}
		return Result{JobID: job.ID}, nil
	}

	_, err := Run(context.Background(), []Job{{ID: 1}, {ID: 2}, {ID: 3}}, 2, process)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Run() error = %v, want wrapped %v", err, wantErr)
	}
}

func TestRunObservesCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	process := func(_ context.Context, job Job) (Result, error) { return Result{JobID: job.ID}, nil }

	_, err := Run(ctx, []Job{{ID: 1}}, 1, process)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
}
