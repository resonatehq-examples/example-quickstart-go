# Quickstart | Resonate Go SDK

The minimal Resonate program: register a function, invoke it durably, read the result. Runs with zero external setup using `localnet` — the in-process Resonate transport that ships with the SDK.

> `resonate-sdk-go` is pre-release. The SDK has no semver tag yet, so this example pins to a specific commit. Expect API changes until `v0.1.0`.

## What this demonstrates

- Constructing a `*resonate.Resonate` instance against **localnet** (default, no server required) or a live Resonate server (`-url` flag).
- Registering a Go function as a named, durable workflow with `resonate.Register`.
- Running it with `fn.Run(ctx, id, args)` and reading the typed result with `h.Result(ctx)`.

These three calls are the foundation every Resonate program is built on, from a simple hello-world to distributed sagas and durable sleep.

## The code

```go
type GreetArgs struct {
    Name string `json:"name"`
}

func greet(_ *resonate.Context, args GreetArgs) (string, error) {
    return fmt.Sprintf("hello, %s!", args.Name), nil
}

func main() {
    pid := "quickstart-worker"
    r, err := resonate.New(resonate.Config{
        Network:   localnet.NewLocal("default", &pid),
        Heartbeat: resonate.NoopHeartbeat{}, // required for localnet
    })
    // ...

    greetFn, _ := resonate.Register(r, "greet", greet)

    id := fmt.Sprintf("hello-%d", time.Now().UnixNano())
    h, _ := greetFn.Run(ctx, id, GreetArgs{Name: "world"})

    out, _ := h.Result(ctx)
    fmt.Println(out) // hello, world!
}
```

**Two localnet notes worth knowing:**

- `localnet.NewLocal` takes `(group string, pid *string)` — the pid is a pointer.
- `Heartbeat: resonate.NoopHeartbeat{}` is required. The default `AsyncHeartbeat` issues HTTP keep-alive requests that have no endpoint when there is no server process.

## Prerequisites

- Go 1.22+
- Nothing else for the default localnet path.

To run against a live Resonate server, install the CLI:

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

### No-server path (default)

```sh
go run .
```

Expected output:

```
hello, world!
```

The function ran on a durable invocation backed by an in-process promise. No server process required.

### With a live server

In one terminal:

```sh
resonate dev
```

In another:

```sh
go run . -url=http://localhost:8001
```

When running against a live server, you can inspect the promise on the dashboard at <http://localhost:8001> after the program exits.

## What to try next

Once `hello, world!` is working, here are natural next steps in rough order of complexity:

- **Crash-resilient invocation** — run `go run . -url=http://localhost:8001`, kill it mid-run with Ctrl-C, rerun with the same command. Resonate resumes the promise rather than starting a new execution.
- **Durable sleep** — add `ctx.Sleep(5 * time.Second)` inside the workflow to suspend execution across crashes. See [`example-durable-sleep-go`](https://github.com/resonatehq-examples/example-durable-sleep-go).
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
