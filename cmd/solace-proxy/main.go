// Command solace-proxy is a Layer 4 pass-through proxy for Solace PubSub+
// software brokers.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/hafio/solace-proxy/internal/app"
	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
)

// Link-time variables, set with -ldflags "-X main.version=... -X main.commit=...".
var (
	version = "dev"
	commit  = "unknown"
)

const usage = "usage: solace-proxy <run|check-config|healthcheck|version> [flags]\n" +
	"       solace-proxy --version\n"

// defaultConfigPath is where the image puts the config file.
const defaultConfigPath = "/etc/solace-proxy/config.yaml"

// env is what the commands need of the operating system, injected so that
// tests need no real files.
type env struct {
	readFile func(path string) ([]byte, error)
	files    config.Reader
	// run is `run` and health is `healthcheck`: the application on the real
	// operating system, in package app.
	run    func(info model.BuildInfo, configPath string) error
	health func(configPath string) error
}

// osEnv is the real operating system.
func osEnv() env {
	return env{readFile: config.ReadFile, files: config.OSReader(), run: app.RunOS, health: app.HealthcheckOS}
}

func main() {
	info := model.BuildInfo{Version: version, Commit: commit}
	os.Exit(execute(os.Args[1:], info, osEnv(), os.Stdout, os.Stderr))
}

// execute runs one command line and returns the process exit code.
func execute(args []string, info model.BuildInfo, e env, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		complain(stderr, "solace-proxy: no command given; pick one of run, check-config, healthcheck, version\n%s", usage)
		return 2
	}
	switch args[0] {
	case "--version":
		return printLine(stdout, info.Short())
	case "version":
		return printLine(stdout, info.Long())
	case "check-config":
		return checkConfig(args[1:], e, stdout, stderr)
	case "run":
		return runCmd(args[1:], info, e, stderr)
	case "healthcheck":
		return healthcheck(args[1:], e, stdout, stderr)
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

// checkConfig is `solace-proxy check-config --config <file> [--files]`: the
// strict parse and every rule, and with --files the read of the credential
// and CA files. It prints the figures of the config in force. Exit codes:
// 0 loaded, 1 the file or a rule failed, 2 a bad command line.
func checkConfig(args []string, e env, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check-config", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("config", defaultConfigPath, "path of the config file")
	files := fs.Bool("files", false, "also read the credential files and the CA file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		complain(stderr, "solace-proxy: check-config: unexpected argument %q; the flags are --config <file> and --files\n", fs.Arg(0))
		return 2
	}
	data, err := e.readFile(*path)
	if err != nil {
		complain(stderr, "solace-proxy: check-config: cannot read the config file %q: %v; check the path given with --config\n", *path, err)
		return 1
	}
	cfg, err := config.Parse(data)
	if err != nil {
		complain(stderr, "%v\nsolace-proxy: check-config: %q has problems; fix every line above and run it again\n", err, *path)
		return 1
	}
	checked := "files: not checked; add --files to check that the credential files and the CA file can be read"
	if *files {
		if _, err := config.ResolveFiles(cfg, e.files); err != nil {
			complain(stderr, "%v\nsolace-proxy: check-config: a file of %q cannot be read; fix every line above and run it again\n", err, *path)
			return 1
		}
		checked = "files: ok; the credential files and the CA file (when set) can be read"
	}
	return printLine(stdout, cfg.Report()+checked)
}

// configFlag parses the one flag of run and healthcheck, --config <file>. ok
// is false when the command line is bad (exit code 2), after the diagnostic.
func configFlag(name string, args []string, stderr io.Writer) (path string, ok bool) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	cfg := fs.String("config", defaultConfigPath, "path of the config file")
	if err := fs.Parse(args); err != nil {
		return "", false
	}
	if fs.NArg() > 0 {
		complain(stderr, "solace-proxy: %s: unexpected argument %q; the only flag is --config <file>\n", name, fs.Arg(0))
		return "", false
	}
	return *cfg, true
}

// runCmd is `solace-proxy run --config <file>`: it serves until SIGINT or
// SIGTERM. Exit codes: 0 after a clean stop, 1 when it could not start or
// did not stop cleanly (the error says why), 2 for a bad command line.
func runCmd(args []string, info model.BuildInfo, e env, stderr io.Writer) int {
	path, ok := configFlag("run", args, stderr)
	if !ok {
		return 2
	}
	if err := e.run(info, path); err != nil {
		complain(stderr, "solace-proxy: run: %v\n", err)
		return 1
	}
	return 0
}

// healthcheck is `solace-proxy healthcheck --config <file>`: it asks /readyz
// on the admin address of the config. Exit codes: 0 ready, 1 not ready or
// not reachable (the error says what it saw), 2 for a bad command line.
func healthcheck(args []string, e env, stdout, stderr io.Writer) int {
	path, ok := configFlag("healthcheck", args, stderr)
	if !ok {
		return 2
	}
	if err := e.health(path); err != nil {
		complain(stderr, "solace-proxy: %v\n", err)
		return 1
	}
	return printLine(stdout, "ready")
}
