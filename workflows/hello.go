package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"

	"github.com/spazzy/temporal-playground/activities"
)

// HelloWorkflow is the simplest possible workflow: one activity, one result.
//
// Key concepts demonstrated:
//   - workflow.Context (NOT context.Context — Temporal's deterministic wrapper)
//   - ExecuteActivity — schedules an activity on a task queue
//   - ActivityOptions — timeout config that every activity needs
func HelloWorkflow(ctx workflow.Context, name string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

	var result string
	err := workflow.ExecuteActivity(ctx, activities.SendEmail, name).Get(ctx, &result)
	return result, err
}
