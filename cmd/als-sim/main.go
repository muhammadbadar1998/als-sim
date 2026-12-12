// Command als-sim runs the ALS axonal transport simulator, serves the embedded
// localhost dashboard, or executes headless batch experiments and exports.
package main

import (
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		os.Exit(runServe(args, os.Stdout, os.Stderr))
	}
	os.Exit(runCLI(args, os.Stdout, os.Stderr))
}
