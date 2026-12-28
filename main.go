// consul-kv-sync writes the keys given as JSON on standard input to Consul KV,
// where they differ. It leaves every other key alone.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

const (
	exitDifferences = 1
	exitError       = 2
)

func main() {
	apply := flag.Bool("apply", false, "make the changes instead of only printing them")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Usage = usage
	flag.Parse()

	if *showVersion {
		printVersion()
		return
	}
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(exitError)
	}

	differs, err := run(*apply)
	if err != nil {
		fmt.Fprintf(os.Stderr, "consul-kv-sync: %v\n", err)
		os.Exit(exitError)
	}
	if differs {
		os.Exit(exitDifferences)
	}
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintln(out, "Usage: consul-kv-sync [-apply] < kv.json")
	fmt.Fprintln(out, "\nCONSUL_HTTP_ADDR must be set. CONSUL_HTTP_TOKEN is optional.")
	fmt.Fprintln(out)
	flag.PrintDefaults()
}

func run(apply bool) (differs bool, err error) {
	addr := os.Getenv("CONSUL_HTTP_ADDR")
	if addr == "" {
		return false, errors.New("CONSUL_HTTP_ADDR must be set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	c := newConsul(addr, os.Getenv("CONSUL_HTTP_TOKEN"))
	return sync(ctx, c, os.Stdin, os.Stdout, apply)
}
