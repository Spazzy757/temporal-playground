package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go.temporal.io/sdk/client"

	"github.com/spazzy/temporal-playground/workflows"
)

// starter is a CLI to kick off any workflow.
// Usage:
//
//	go run ./starter hello brendan
//	go run ./starter timer 30
//	go run ./starter signal
//	go run ./starter saga order-123
func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./starter <hello|timer|signal|saga> [args...]")
		os.Exit(1)
	}

	c, err := client.Dial(client.Options{HostPort: "localhost:7233"})
	if err != nil {
		log.Fatalln("unable to connect to Temporal", err)
	}
	defer c.Close()

	ctx := context.Background()

	switch os.Args[1] {
	case "hello":
		name := "world"
		if len(os.Args) > 2 {
			name = os.Args[2]
		}
		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        "hello-" + name,
			TaskQueue: "playground",
		}, workflows.HelloWorkflow, name)
		if err != nil {
			log.Fatalln(err)
		}
		var result string
		run.Get(ctx, &result)
		fmt.Println("result:", result)

	case "timer":
		seconds := 10
		if len(os.Args) > 2 {
			fmt.Sscan(os.Args[2], &seconds)
		}
		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        fmt.Sprintf("timer-%ds", seconds),
			TaskQueue: "playground",
		}, workflows.TimerWorkflow, seconds)
		if err != nil {
			log.Fatalln(err)
		}
		var result string
		run.Get(ctx, &result)
		fmt.Println("result:", result)

	case "signal":
		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        "signal-demo",
			TaskQueue: "playground",
		}, workflows.SignalWorkflow)
		if err != nil {
			log.Fatalln(err)
		}
		fmt.Println("workflow started:", run.GetID(), run.GetRunID())
		fmt.Println("send approval: go run ./starter approve signal-demo")

	case "approve":
		if len(os.Args) < 3 {
			log.Fatalln("usage: go run ./starter approve <workflow-id>")
		}
		err := c.SignalWorkflow(ctx, os.Args[2], "", "approval", nil)
		if err != nil {
			log.Fatalln(err)
		}
		fmt.Println("approval signal sent to", os.Args[2])

	case "saga":
		orderID := "order-123"
		if len(os.Args) > 2 {
			orderID = os.Args[2]
		}
		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        "saga-" + orderID,
			TaskQueue: "playground",
		}, workflows.SagaWorkflow, orderID)
		if err != nil {
			log.Fatalln(err)
		}
		if err := run.Get(ctx, nil); err != nil {
			fmt.Println("saga failed (compensations ran):", err)
		} else {
			fmt.Println("saga completed successfully")
		}

	default:
		fmt.Println("unknown command:", os.Args[1])
		os.Exit(1)
	}
}
