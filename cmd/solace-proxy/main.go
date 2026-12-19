// Command solace-proxy is a Layer 4 pass-through proxy for Solace PubSub+
// software brokers. Only the version output works so far.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/hafio/solace-proxy/internal/model"
)

// Link-time variables, set with -ldflags "-X main.version=... -X main.commit=...".
var (
	version = "dev"
	commit  = "unknown"
)

const usage = "usage: solace-proxy <run|check-config|healthcheck|version> [flags]\n" +
	"       solace-proxy --version\n"

func main() {
	info := model.BuildInfo{Version: version, Commit: commit}
	os.Exit(execute(os.Args[1:], info, os.Stdout, os.Stderr))
}

// execute runs one command line and returns the process exit code.
func execute(args []string, info model.BuildInfo, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, "solace-proxy: no command given; pick one of run, check-config, healthcheck, version\n"+usage)
		return 2
	}
	switch args[0] {
	case "--version":
		fmt.Fprintln(stdout, info.Short())
		return 0
	case "version":
		fmt.Fprintln(stdout, info.Long())
		return 0
	case "run", "check-config", "healthcheck":
		fmt.Fprintf(stderr, "solace-proxy: %s: not implemented yet\n", args[0])
		return 2
	default:
		fmt.Fprintf(stderr, "solace-proxy: unknown command %q; pick one of run, check-config, healthcheck, version\n%s", args[0], usage)
		return 2
	}
}
