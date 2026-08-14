package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rescache", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "cache", "cache directory")
	ttl := fs.Duration("ttl", 10*time.Minute, "entry ttl")
	key := fs.String("key", "", "request hash key")
	op := fs.String("op", "get", "get, set, delete, or prune")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cache, err := NewCache(*dir, *ttl)
	if err != nil {
		fmt.Fprintf(stderr, "rescache: %v\n", err)
		return 2
	}
	switch strings.ToLower(*op) {
	case "set":
		if *key == "" {
			fmt.Fprintln(stderr, "rescache: --key is required for set")
			return 2
		}
		body, err := io.ReadAll(io.LimitReader(stdin, 4<<20))
		if err != nil {
			fmt.Fprintf(stderr, "rescache: read stdin: %v\n", err)
			return 1
		}
		entry, err := cache.Put(*key, body)
		if err != nil {
			fmt.Fprintf(stderr, "rescache: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "stored %s expires %s\n", entry.Key, entry.ExpiresAt.Format(time.RFC3339))
		return 0
	case "get":
		if *key == "" {
			fmt.Fprintln(stderr, "rescache: --key is required for get")
			return 2
		}
		body, ok, err := cache.Get(*key)
		if err != nil {
			fmt.Fprintf(stderr, "rescache: %v\n", err)
			return 1
		}
		if !ok {
			fmt.Fprintln(stderr, "rescache: miss")
			return 1
		}
		if _, err := stdout.Write(body); err != nil {
			return 1
		}
		if len(body) == 0 || body[len(body)-1] != '\n' {
			fmt.Fprintln(stdout)
		}
		return 0
	case "delete":
		if *key == "" {
			fmt.Fprintln(stderr, "rescache: --key is required for delete")
			return 2
		}
		if err := cache.Delete(*key); err != nil {
			fmt.Fprintf(stderr, "rescache: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "deleted %s\n", *key)
		return 0
	case "prune":
		removed, err := cache.Prune()
		if err != nil {
			fmt.Fprintf(stderr, "rescache: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "removed %d entries\n", removed)
		return 0
	default:
		fmt.Fprintf(stderr, "rescache: unknown op %q\n", *op)
		return 2
	}
}
