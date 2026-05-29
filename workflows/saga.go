package workflows

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/spazzy/temporal-playground/activities"
)

// SagaWorkflow demonstrates the saga pattern — the most important distributed
// systems pattern Temporal enables cleanly.
//
// Problem: you have 3 steps (charge, create order, ship). If step 3 fails,
// you need to undo steps 1 and 2. Normally this means complex rollback logic
// scattered across services. With Temporal you define compensations inline.
//
// This is directly analogous to what Airbyte does: if a sync fails mid-way,
// EnsureCleanJobStateActivity runs compensations to mark the job failed cleanly.
func SagaWorkflow(ctx workflow.Context, orderID string) error {
	opts := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, opts)

	// Compensations run in LIFO order if anything fails.
	var compensations []func(workflow.Context)

	defer func() {
		if len(compensations) == 0 {
			return
		}
		// Run compensations on a disconnected context so they aren't
		// cancelled when the main workflow context is cancelled.
		dCtx, _ := workflow.NewDisconnectedContext(ctx)
		for i := len(compensations) - 1; i >= 0; i-- {
			compensations[i](dCtx)
		}
	}()

	// Step 1: charge card
	if err := workflow.ExecuteActivity(ctx, activities.ChargeCard, orderID).Get(ctx, nil); err != nil {
		return err
	}
	compensations = append(compensations, func(dCtx workflow.Context) {
		workflow.ExecuteActivity(dCtx, activities.RefundCard, orderID).Get(dCtx, nil)
	})

	// Step 2: create order
	if err := workflow.ExecuteActivity(ctx, activities.CreateOrder, orderID).Get(ctx, nil); err != nil {
		return err // triggers RefundCard compensation
	}

	// Step 3: ship order (intentionally fails 50% of the time for demo purposes)
	if err := workflow.ExecuteActivity(ctx, activities.ShipOrder, orderID).Get(ctx, nil); err != nil {
		return err // triggers CreateOrder + RefundCard compensations (in reverse)
	}

	return nil
}
