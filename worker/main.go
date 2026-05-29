package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"github.com/spazzy/temporal-playground/workflows"
	"github.com/spazzy/temporal-playground/activities"
)

func main() {
	c, err := client.Dial(client.Options{HostPort: "localhost:7233"})
	if err != nil {
		log.Fatalln("unable to create Temporal client", err)
	}
	defer c.Close()

	w := worker.New(c, "playground", worker.Options{})

	// Register all workflows and activities here as you add examples.
	w.RegisterWorkflow(workflows.HelloWorkflow)
	w.RegisterWorkflow(workflows.TimerWorkflow)
	w.RegisterWorkflow(workflows.SignalWorkflow)
	w.RegisterWorkflow(workflows.SagaWorkflow)
	w.RegisterActivity(activities.SendEmail)
	w.RegisterActivity(activities.ChargeCard)
	w.RegisterActivity(activities.RefundCard)
	w.RegisterActivity(activities.CreateOrder)
	w.RegisterActivity(activities.ShipOrder)

	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalln("worker exited with error", err)
	}
}
