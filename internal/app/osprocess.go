package app

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/sysinfo"
)

// OSProcess returns the Process of the real operating system and the function
// that gives the signal registration back. It is the one place where the
// product touches the process-wide facilities: signals, the file system, the
// host name, the sockets, the system clock and the resolver.
func OSProcess(info model.BuildInfo, configPath string) (Process, func()) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	// A SIGHUP is a reload trigger. It is caught, never left to its default
	// action, which would end the process at once with every connection cut.
	// The channel holds one: a second SIGHUP while one waits is the same
	// trigger.
	reloads := make(chan os.Signal, 1)
	signal.Notify(reloads, syscall.SIGHUP)
	var p Process
	p.Build = info
	p.ConfigPath = configPath
	p.ReadFile = config.ReadFile
	p.Files = config.OSReader()
	p.Hostname = os.Hostname
	p.Listen = osListen
	p.Signals = signals
	p.Reload = reloads
	p.Clock = model.NewSystemClock()
	p.WallClock = model.NewSystemClock()
	p.LogWriter = os.Stderr
	p.Dialer = proxy.NewDialer()
	p.Resolver = net.DefaultResolver
	p.Sys = sysinfo.OS()
	return p, func() { signal.Stop(signals); signal.Stop(reloads) }
}

// osListen is Process.Listen on the real network.
func osListen(ctx context.Context, bind string, client model.KeepaliveLeg) (proxy.Socket, error) {
	l, err := proxy.Listen(ctx, bind, client)
	if err != nil {
		// Not "return l, err": a nil *net.TCPListener in the interface would
		// not compare equal to nil.
		return nil, err
	}
	return l, nil
}

// RunOS is `solace-proxy run`: Run on the real operating system.
func RunOS(info model.BuildInfo, configPath string) error {
	p, done := OSProcess(info, configPath)
	defer done()
	return Run(context.Background(), p)
}

// HealthcheckOS is `solace-proxy healthcheck` on the real operating system.
func HealthcheckOS(configPath string) error {
	return Healthcheck(context.Background(), Health{ConfigPath: configPath, ReadFile: config.ReadFile, Get: osGet})
}
