package subtask

import (
	"context"
	"time"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

func StartTask(ctx context.Context) (string, error) {
	subCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	type taskResult struct {
		value string
		err   error
	}

	// The buffered result lets the goroutine exit even if StartTask already returned.
	results := make(chan taskResult, 1)
	go func() {
		defer close(results)
		value, err := SubTask(subCtx)
		results <- taskResult{value, err}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case result := <-results:
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if result.err != nil {
			return "", result.err
		}
		return "Main task status: " + result.value, nil
	}
}

func SubTask(ctx context.Context) (string, error) {
	timer := time.NewTimer(200 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return "", err
		}
		return "Subtask completed successfully", nil
	}
}
