# temporal-playground

Local Temporal sandbox for learning the SDK concepts that power Airbyte.

## Start Temporal

```bash
docker compose up -d
```

- **gRPC** (SDK): `localhost:7233`
- **Web UI**: http://localhost:8080

## Run the worker

```bash
go run ./worker
```

Keep this running in a terminal. It polls for tasks on the `playground` task queue.

## Trigger workflows

In a second terminal:

```bash
# Hello world — simplest workflow, one activity
go run ./starter hello brendan

# Durable timer — kill the worker mid-sleep, restart it, timer continues
go run ./starter timer 30

# Signal — workflow blocks waiting for an external event
go run ./starter signal
# Then in another terminal, unblock it:
go run ./starter approve signal-demo

# Saga — distributed transaction with automatic compensation on failure
# ShipOrder fails ~50% of the time; watch compensations run in worker logs
go run ./starter saga order-123
```

## Key concepts (in order)

| Example | What it teaches |
|---------|----------------|
| `hello` | workflow → activity, `workflow.Context`, `ActivityOptions`, timeouts |
| `timer` | `workflow.Sleep` is durable — survives worker restarts |
| `signal` | external events into running workflows; `GetSignalChannel`, `Selector` |
| `saga` | compensating transactions; why Temporal beats hand-rolled rollback logic |

## Sticky cache experiment

This replicates the Airbyte production bug we debugged:

1. Start a `timer 60` workflow (60-second sleep)
2. While it's sleeping, kill the worker (`Ctrl+C`)
3. Wait a few seconds, restart the worker (`go run ./worker`)
4. Watch the timer complete — **Temporal replayed the workflow history and picked up the remaining sleep**

That replay is what makes the sticky queue important: the workflow re-attaches to the new worker's cache. If something queries the workflow *before* re-attachment completes, you get `FAILED_PRECONDITION: no poller seen` — exactly what Airbyte's `ConnectionManagerUtils` hits.

## Project structure

```
worker/         — polls Temporal and executes workflow/activity code
workflows/      — workflow definitions (deterministic, no I/O)
activities/     — activity definitions (regular Go code, can do I/O)
starter/        — CLI to submit workflows to Temporal
docker-compose.yaml — single-node Temporal + Web UI (SQLite, ephemeral)
```
