package app

import (
	"log/slog"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/state"
)

// The mapping of design 11: the validated config to the settings of each
// package. Config already holds them as model structs, so each is a field read.

// logLevel maps the validated `log.level` word to the slog level. The config
// accepts debug, info, warn and error only; info is also the answer for
// anything else, which Parse never lets through.
func logLevel(word string) slog.Level {
	switch word {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func stateSettings(c *config.Config) state.Settings {
	return state.Settings{
		Mode:       c.Mode,
		Nodes:      c.Nodes(),
		VPNs:       c.VPNs,
		Listeners:  c.Listeners,
		Probes:     c.Probes,
		Resolution: c.Resolution,
	}
}

func probeSettings(c *config.Config) probe.Settings {
	return probe.Settings{Mode: c.Mode, Nodes: c.Nodes(), VPNs: c.VPNs, Probes: c.Probes}
}

func proxySettings(c *config.Config) proxy.Settings {
	return proxy.Settings{
		Limits:         c.Limits,
		Keepalive:      c.Keepalive,
		LogConnections: c.Log.Connections,
		Topology:       c.Topology,
	}
}
