package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// SignalWorkflow demonstrates signals — external events sent into a running workflow.
//
// A signal lets external callers drive a workflow without polling: send "approve",
// "cancel", or any named event and the workflow unblocks immediately.
func SignalWorkflow(ctx workflow.Context) (string, error) {
	logger := workflow.GetLogger(ctx)

	// Channel that receives "approve" signals from external callers.
	approvalCh := workflow.GetSignalChannel(ctx, "approval")

	logger.Info("workflow waiting for approval signal (send via UI or starter)")

	// Block until the signal arrives or 5 minutes elapse.
	var approved bool
	workflow.NewSelector(ctx).
		AddReceive(approvalCh, func(c workflow.ReceiveChannel, _ bool) {
			c.Receive(ctx, nil)
			approved = true
		}).
		AddFuture(workflow.NewTimer(ctx, 5*time.Minute), func(_ workflow.Future) {}).
		Select(ctx)

	if !approved {
		return "timed out waiting for approval", nil
	}
	return "approved and completed", nil
}
