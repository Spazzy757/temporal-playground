package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// TimerWorkflow demonstrates durable timers — the killer feature that makes
// Temporal different from a job queue.
//
// If the worker crashes mid-sleep, Temporal replays the workflow history
// when the worker comes back. The sleep picks up exactly where it left off —
// no lost timers, no polling loops needed in your code.
//
// This is why Airbyte uses Temporal: ConnectionManagerWorkflow sleeps between
// retries using workflow.Sleep, and Temporal persists that state across restarts.
func TimerWorkflow(ctx workflow.Context, delaySeconds int) (string, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("workflow started, sleeping", "seconds", delaySeconds)

	// This sleep is durable — crash the worker and restart it; the sleep
	// continues from the remaining duration, not from scratch.
	workflow.Sleep(ctx, time.Duration(delaySeconds)*time.Second)

	logger.Info("sleep complete")
	return "done after sleep", nil
}
