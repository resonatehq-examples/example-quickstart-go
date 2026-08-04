<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/banner-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="./assets/banner-light.png">
    <img alt="Quickstart — Resonate example" src="./assets/banner-dark.png">
  </picture>
</p>

<p align="center">
  <a href="https://resonatehq.github.io/examples-ci/">
    <img src="https://img.shields.io/endpoint?url=https://resonatehq.github.io/examples-ci/status/example-quickstart-go.json" alt="examples-ci status">
  </a>
</p>

# Quickstart | Resonate Go SDK

A durable countdown: register a function, invoke it from the CLI, and watch it tick down — surviving restarts along the way. This is the Go side of the [cross-language quickstart](https://docs.resonatehq.io/get-started/quickstart).

> `resonate-sdk-go` is pre-release. The SDK has no semver tag yet, so this example pins to a specific commit. Expect API changes until `v0.1.0`.

## The function you are about to activate

A countdown as a loop — plain Go, a `for` that prints each tick and sleeps between them. What makes it durable is that the loop can run for minutes, hours, or days, and resume exactly where it left off if the worker process dies and comes back.

## What this demonstrates

- Registering a Go function as a named, durable workflow with `resonate.Register`.
- Persisting each step with `ctx.Run` and suspending between ticks with `ctx.Sleep` — both durable across crashes.
- Invoking a registered function by name from the Resonate CLI with `resonate invoke`.

These primitives are the foundation every Resonate program is built on, from a simple countdown to distributed sagas and durable sleep.

## The code

The whole program is `main.go`:

<!-- sotto self:main.go -->

```go
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	resonate "github.com/resonatehq/resonate-sdk-go"
)

// CLI args arrive as a slice: `--arg 5 --arg 60` becomes args[0]=5, args[1]=60.
func countdown(ctx *resonate.Context, args []int) (struct{}, error) {
	count, delay := args[0], args[1]
	for i := count; i > 0; i-- {
		// Run a function, persist its result
		f, err := ctx.Run(notify, i)
		if err != nil {
			return struct{}{}, err
		}
		if err := f.Await(nil); err != nil {
			return struct{}{}, err
		}
		// Sleep
		s, err := ctx.Sleep(time.Duration(delay) * time.Second)
		if err != nil {
			return struct{}{}, err
		}
		if err := s.Await(nil); err != nil {
			return struct{}{}, err
		}
	}
	fmt.Println("Done!")
	return struct{}{}, nil
}

func notify(i int) (struct{}, error) {
	fmt.Printf("Countdown: %d\n", i)
	return struct{}{}, nil
}

func main() {
	// Instantiate Resonate
	r, err := resonate.New(resonate.Config{URL: "http://localhost:8001"})
	if err != nil {
		log.Fatalf("resonate.New: %v", err)
	}
	// Register the function
	if _, err := resonate.Register(r, "countdown", countdown); err != nil {
		log.Fatalf("Register: %v", err)
	}
	// Keep the worker alive to receive work
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
}
```

**Two things worth knowing:**

- The workflow's args arrive as a `[]int` slice — the CLI passes each `--arg` as one element of a JSON array, so `--arg 5 --arg 60` becomes `args[0]=5, args[1]=60`.
- `notify` is wrapped in `ctx.Run` so its result is recorded in a durable promise. On resume after a crash, already-printed ticks short-circuit instead of re-printing.

## The durable call graph

Every iteration of the loop creates two durable promises — one for the `ctx.Run` step, one for the `ctx.Sleep`. While the countdown is running, inspect them with `resonate tree`:

```sh
resonate tree countdown.1
```

```
countdown.1
├── countdown.1.1 🟢 (run)
└── countdown.1.2 🟡 (sleep)
```

`countdown.1` is the root invocation. `countdown.1.1` is the resolved `notify` run; `countdown.1.2` is the sleep still in progress. Kill the worker now and the green promise stays resolved — Resonate never re-runs work it has already recorded, so the countdown resumes from the pending sleep rather than starting over.

## Prerequisites

- Go 1.22+
- The Resonate CLI (it ships the dev server and the `invoke` command):

```sh
brew install resonatehq/tap/resonate
```

Prefer a prebuilt binary? Download one from the [releases page](https://github.com/resonatehq/resonate/releases).

## Setup

```sh
git clone https://github.com/resonatehq-examples/example-quickstart-go.git
cd example-quickstart-go
go mod download
```

## Run it

Start the server:

```sh
resonate dev
```

Start the worker (it registers `countdown` and waits for work):

```sh
go run .
```

Invoke the function with execution ID `countdown.1`:

```sh
resonate invoke countdown.1 --func countdown --arg 5 --arg 60
```

Expected worker output:

```
Countdown: 5
Countdown: 4
Countdown: 3
Countdown: 2
Countdown: 1
Done!
```

## What to try next

Once the countdown is working, here are natural next steps in rough order of complexity:

- **Crash resilience** — invoke with a long delay (`--arg 5 --arg 60`), kill the worker mid-countdown with Ctrl-C, then restart it. Resonate resumes the surviving promise where it stopped rather than starting over.
- **Durable sleep** — the `ctx.Sleep` here can suspend for hours, days, or weeks. See [`example-durable-sleep-go`](https://github.com/resonatehq-examples/example-durable-sleep-go).
- **Recursive workflows** — a factorial example that fans out sub-invocations. See [`example-recursive-factorial-go`](https://github.com/resonatehq-examples/example-recursive-factorial-go).
- **How Resonate works** — <https://docs.resonatehq.io/evaluate/how-it-works>
- **Go SDK docs** — <https://docs.resonatehq.io/develop/go>

## File structure

```
example-quickstart-go/
├── main.go        program entry point
├── go.mod         module declaration + SDK pin
├── go.sum         checksums
├── LICENSE        Apache-2.0
└── README.md
```

## Community

- Discord: <https://resonatehq.io/discord>
- X: <https://x.com/resonatehqio>
- LinkedIn: <https://www.linkedin.com/company/resonatehqio>
- YouTube: <https://www.youtube.com/@resonatehqio>
- Journal: <https://journal.resonatehq.io>

## License

[Apache-2.0](./LICENSE)
