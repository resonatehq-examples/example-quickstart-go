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
