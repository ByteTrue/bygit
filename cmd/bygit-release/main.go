package main

import (
	"context"
	"fmt"
	"os"

	"bygit/internal/release"
)

func main() {
	if err := release.Run(context.Background(), os.Args[1:], "", os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}
