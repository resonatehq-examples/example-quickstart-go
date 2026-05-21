// Package main is the Resonate Go SDK quickstart: register a function, invoke
// it durably, read the typed result — no external server required.
//
// By default the program runs against localnet, the in-process Resonate
// transport that ships with the SDK. Pass -url=http://localhost:8001 (or any
// Resonate server address) to run against a real server instead.
//
// WHAT THIS DEMONSTRATES
//
//   - Constructing a Resonate instance: localnet (zero setup) or a server URL.
//   - Registering a Go function as a named, durable workflow.
//   - Running it with fn.Run(ctx, id, args) and reading the typed result.
//
// The same primitives — Register, Run, Result — power arbitrarily complex
// workflows: fan-out/fan-in, durable sleep, sagas, recursive algorithms.
// This program keeps it minimal so the call path is easy to trace.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	resonate "github.com/resonatehq/resonate-sdk-go"
	"github.com/resonatehq/resonate-sdk-go/localnet"
)

// GreetArgs is the input to the greet workflow.
// Struct fields are JSON-serialised into the durable promise payload, so the
// workflow can resume on any worker that has the function registered.
type GreetArgs struct {
	Name string `json:"name"`
}

// greet is the workflow function. The *resonate.Context gives access to
// durable primitives (ctx.Run, ctx.Sleep, ctx.RPC); for this quickstart it
// only uses the function's own return value.
func greet(_ *resonate.Context, args GreetArgs) (string, error) {
	return fmt.Sprintf("hello, %s!", args.Name), nil
}

func main() {
	serverURL := flag.String("url", "", "Resonate server URL (e.g. http://localhost:8001); omit to use localnet")
	flag.Parse()

	// Build the Resonate config. localnet runs the server state machine
	// in-process — no external process required. For a real server, pass -url.
	cfg := resonate.Config{}
	if *serverURL != "" {
		cfg.URL = *serverURL
	} else {
		pid := "quickstart-worker"
		cfg.Network = localnet.NewLocal("default", &pid)
		// NoopHeartbeat is required for localnet: the default AsyncHeartbeat
		// issues HTTP keep-alive requests that have no endpoint in localnet.
		cfg.Heartbeat = resonate.NoopHeartbeat{}
	}

	r, err := resonate.New(cfg)
	if err != nil {
		log.Fatalf("resonate.New: %v", err)
	}
	defer func() { _ = r.Stop() }()

	// Register the workflow function under a stable name. The name is stored
	// in the promise record so Resonate can route replay to the right handler.
	greetFn, err := resonate.Register(r, "greet", greet)
	if err != nil {
		log.Fatalf("Register: %v", err)
	}

	ctx := context.Background()
	// Promise IDs must be unique per invocation. Using a nanosecond timestamp
	// is fine for demos; production code should use a domain-meaningful ID so
	// re-submissions of the same logical operation are idempotent.
	id := fmt.Sprintf("hello-%d", time.Now().UnixNano())

	// Run starts a durable invocation. If the process crashes and restarts
	// before the function returns, Run with the same id resumes the existing
	// promise rather than starting a new execution.
	h, err := greetFn.Run(ctx, id, GreetArgs{Name: "world"})
	if err != nil {
		log.Fatalf("Run: %v", err)
	}

	// Result blocks until the workflow completes and returns the typed value.
	out, err := h.Result(ctx)
	if err != nil {
		log.Fatalf("Result: %v", err)
	}

	fmt.Println(out) // hello, world!
}
