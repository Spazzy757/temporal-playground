package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// SignalWorkflow demonstrates signals — external events sent into a running workflow.
//
// This is the mechanism Airbyte uses to control ConnectionManagerWorkflow:
// the server sends signals like "start sync", "cancel sync", "reset connection"
// into running workflows. That's why ConnectionManagerUtils.getConnectionManagerWorkflow()
// exists — to get a handle on a running workflow so the server can signal it.
//
// If the workflow is unreachable (no poller seen), signalling fails →
// safeTerminateWorkflow fires → your job fails. That's our bug.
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
