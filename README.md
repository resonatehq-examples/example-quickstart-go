# Quickstart | Resonate Go SDK

A durable countdown: register a function, invoke it from the CLI, and watch it tick down — surviving restarts along the way. This is the Go side of the [cross-language quickstart](https://docs.resonatehq.io/get-started/quickstart).

> `resonate-sdk-go` is pre-release. The SDK has no semver tag yet, so this example pins to a specific commit. Expect API changes until `v0.1.0`.

## What this demonstrates

- Registering a Go function as a named, durable workflow with `resonate.Register`.
- Persisting each step with `ctx.Run` and suspending between ticks with `ctx.Sleep` — both durable across crashes.
- Invoking a registered function by name from the Resonate CLI with `resonate invoke`.

These primitives are the foundation every Resonate program is built on, from a simple countdown to distributed sagas and durable sleep.

## The code

```go
func countdown(ctx *resonate.Context, args []int) (struct{}, error) {
    count, delay := args[0], args[1]
    for i := count; i > 0; i-- {
        // Run a function, persist its result
        f, _ := ctx.Run(notify, i)
        f.Await(nil)
        // Sleep
        s, _ := ctx.Sleep(time.Duration(delay) * time.Second)
        s.Await(nil)
    }
    fmt.Println("Done!")
    return struct{}{}, nil
}

func notify(i int) (struct{}, error) {
    fmt.Printf("Countdown: %d\n", i)
    return struct{}{}, nil
}

func main() {
    r, _ := resonate.New(resonate.Config{URL: "http://localhost:8001"})
    resonate.Register(r, "countdown", countdown)
    // ... keep the worker alive to receive CLI-invoked work
}
```

**Two things worth knowing:**

- The workflow's args arrive as a `[]int` slice — the CLI passes each `--arg` as one element of a JSON array, so `--arg 5 --arg 60` becomes `args[0]=5, args[1]=60`.
- `notify` is wrapped in `ctx.Run` so its result is recorded in a durable promise. On resume after a crash, already-printed ticks short-circuit instead of re-printing.

## Prerequisites

- Go 1.22+
- The Resonate CLI (it ships the dev server and the `invoke` command):

```sh
brew install resonatehq/tap/resonate
```

Other install paths: <https://docs.resonatehq.io/get-started/install>.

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

Inspect the call graph as durable promises:

```sh
resonate tree countdown.1
```

## What to try next

Once the countdown is working, here are natural next steps in rough order of complexity:

- **Crash resilience** — invoke with a long delay (`--arg 5 --arg 60`), kill the worker mid-countdown with Ctrl-C, then restart it. Resonate resumes the surviving promise where it stopped rather than starting over.
- **Durable sleep** — the `ctx.Sleep` here can suspend for hours, days, or weeks. See [`example-durable-sleep-go`](https://github.com/resonatehq-examples/example-durable-sleep-go).
- **Recursive workflows** — a factorial example that fans out sub-invocations. See [`example-recursive-factorial-go`](https://github.com/resonatehq-examples/example-recursive-factorial-go).
- **Full concepts** — <https://docs.resonatehq.io/concepts>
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
- LinkedIn: <https://linkedin.com/company/resonatehq>
- YouTube: <https://youtube.com/@resonatehq>
- Journal: <https://journal.resonatehq.io>

## License

[Apache-2.0](./LICENSE)
