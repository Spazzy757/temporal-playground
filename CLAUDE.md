# temporal-playground

Local Temporal sandbox for learning SDK concepts hands-on.

## Repo structure

```
worker/
  main.go           — creates Temporal client, registers all workflows and
                      activities, polls the "playground" task queue

workflows/
  hello.go          — HelloWorkflow: simplest workflow → one activity
  timer.go          — TimerWorkflow: durable sleep via workflow.Sleep
  signal.go         — SignalWorkflow: blocks on an external "approval" signal
  saga.go           — SagaWorkflow: compensating transactions (LIFO deferred)

activities/
  activities.go     — SendEmail, ChargeCard, RefundCard, CreateOrder, ShipOrder
                      (ShipOrder fails ~50 % intentionally for saga demo)

starter/
  main.go           — CLI to trigger workflows; subcommands:
                        hello <name>
                        timer <seconds>
                        signal
                        approve <workflow-id>
                        saga <orderID>

docker-compose.yaml — temporal (auto-setup:1.27, Postgres) + temporal-ui (2.36.0)
                      gRPC on localhost:7233, Web UI on localhost:8080
go.mod / go.sum     — module github.com/spazzy/temporal-playground, Go 1.24
                      SDK: go.temporal.io/sdk v1.44.1
```

## Adding a new example

1. Add workflow function to `workflows/<name>.go`
2. Add activity functions to `activities/activities.go` (or a new file)
3. Register both in `worker/main.go`
4. Add a `case` in `starter/main.go`
