package proxy

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// defaultKeepalive is the keepalive block at its defaults: 15 s / 5 s / 3 on
// both legs and a user timeout of 10 s (design 3, 6.4, D12).
func defaultKeepalive() model.KeepaliveSpec {
	leg := model.KeepaliveLeg{Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3}
	return model.KeepaliveSpec{Client: leg, Upstream: leg, UserTimeout: 10 * time.Second}
}

func TestKeepAliveConfigCarriesTheLeg(t *testing.T) {
	got := KeepAliveConfig(model.KeepaliveLeg{Idle: 20 * time.Second, Interval: 7 * time.Second, Count: 4})
	want := net.KeepAliveConfig{Enable: true, Idle: 20 * time.Second, Interval: 7 * time.Second, Count: 4}
	if got != want {
		t.Errorf("KeepAliveConfig = %+v, want %+v", got, want)
	}
}

func TestSetLegOptionsWithoutAUserTimeoutSucceeds(t *testing.T) {
	g := newRig(t)
	ka := defaultKeepalive()
	ka.UserTimeout = 0
	for name, c := range map[string]*net.TCPConn{"client leg": g.pc, "upstream leg": g.pu} {
		if err := SetLegOptions(c, ka.Client, ka.UserTimeoutFor(ka.Client)); err != nil {
			t.Errorf("%s: SetLegOptions = %v, want nil", name, err)
		}
	}
}

func TestSetLegOptionsOnAClosedConnectionFails(t *testing.T) {
	g := newRig(t)
	if err := g.pc.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	ka := defaultKeepalive()
	err := SetLegOptions(g.pc, ka.Client, ka.UserTimeoutFor(ka.Client))
	if err == nil || !strings.Contains(err.Error(), "set keepalive 15s / 5s / 3") {
		t.Errorf("SetLegOptions on a closed connection = %v, want an error naming the keepalive", err)
	}
}
