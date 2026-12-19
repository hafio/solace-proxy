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
		complain(stderr, "solace-proxy: no command given; pick one of run, check-config, healthcheck, version\n%s", usage)
		return 2
	}
	switch args[0] {
	case "--version":
		return printLine(stdout, info.Short())
	case "version":
		return printLine(stdout, info.Long())
	case "run", "check-config", "healthcheck":
		complain(stderr, "solace-proxy: %s: not implemented yet\n", args[0])
		return 2
	default:
		complain(stderr, "solace-proxy: unknown command %q; pick one of run, check-config, healthcheck, version\n%s", args[0], usage)
		return 2
	}
}

// printLine writes one line of command output. A failed write (a closed pipe,
// a full disk) means the command did not do its job, so it is exit code 1.
func printLine(w io.Writer, s string) int {
	if _, err := fmt.Fprintln(w, s); err != nil {
		return 1
	}
	return 0
}

// complain writes a diagnostic to stderr. When stderr itself cannot be
// written there is nowhere left to report it; the exit code carries the
// failure.
func complain(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintf(w, format, a...)
}
