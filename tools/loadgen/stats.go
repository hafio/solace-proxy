package main

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// maxNodes bounds the node names kept from announce lines.
const maxNodes = 64

// The events the notify hook hears; the number is the total so far.
const (
	eventEstablished = "established"
	eventFailed      = "failed"
	eventLost        = "lost"
	eventChurned     = "churned"
	eventStormed     = "stormed"
	eventRecovered   = "recovered"
	eventStalled     = "stalled"
	eventStallCut    = "stall-cut"
	eventEcho        = "echo"
	eventSent        = "sent"
	eventSample      = "sample"
)

// nodeSeen is what was established on one announced node.
type nodeSeen struct {
	Connections uint64    `json:"connections"`
	First       time.Time `json:"first_established_at"`
	Last        time.Time `json:"last_established_at"`
}

// stats holds the counters of a run. Its size does not grow with the run.
type stats struct {
	notify func(event string, n int64)

	attempts    atomic.Int64
	established atomic.Int64 // total
	open        atomic.Int64 // established and not ended
	peak        atomic.Int64
	openAtEnd   atomic.Int64 // established when the run ended, before closing
	errs        [nErrKinds]atomic.Int64
	failed      atomic.Int64
	lost        atomic.Int64
	churned     atomic.Int64
	stormed     atomic.Int64
	recovered   atomic.Int64
	stalled     atomic.Int64
	stallCut    atomic.Int64
	echoes      atomic.Int64
	sent        atomic.Int64 // messages written
	silent      atomic.Int64 // connections without an echo, at the end

	connect   histogram
	establish histogram
	echo      histogram
	cut       histogram

	mu          sync.Mutex
	firstErr    [nErrKinds]string // the first error text of each kind
	nodes       map[string]*nodeSeen
	otherNodes  uint64
	firstLost   time.Time
	lastLost    time.Time
	stormStart  time.Time
	stormTarget int64
	recoveredAt time.Time
}

func newStats(notify func(string, int64)) *stats {
	return &stats{notify: notify, nodes: map[string]*nodeSeen{}}
}

// connected counts a connection as established. It is open before it is in
// the total, so whoever has seen a total finds that many counted as open.
func (s *stats) connected(took time.Duration) {
	s.establish.observe(took)
	n := s.open.Add(1)
	for {
		p := s.peak.Load()
		if n <= p || s.peak.CompareAndSwap(p, n) {
			break
		}
	}
	s.notify(eventEstablished, s.established.Add(1))
}

// keep remembers the first error of a kind. The caller holds s.mu.
func (s *stats) keep(k errKind, err error) {
	if s.firstErr[k] == "" {
		s.firstErr[k] = model.BrokerText(err.Error())
	}
}

func (s *stats) failure(k errKind, err error) {
	s.errs[k].Add(1)
	s.mu.Lock()
	s.keep(k, err)
	s.mu.Unlock()
	s.notify(eventFailed, s.failed.Add(1))
}

func (s *stats) loss(k errKind, err error, at time.Time) {
	s.errs[k].Add(1)
	s.mu.Lock()
	s.keep(k, err)
	if s.firstLost.IsZero() {
		s.firstLost = at
	}
	s.lastLost = at
	s.mu.Unlock()
	s.notify(eventLost, s.lost.Add(1))
}

func (s *stats) node(name string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.nodes[name]
	if n == nil {
		if len(s.nodes) == maxNodes {
			s.otherNodes++
			return
		}
		n = &nodeSeen{First: at}
		s.nodes[name] = n
	}
	n.Connections++
	n.Last = at
}

// storm marks the start of the storm; target is how many connections must be
// established again for the run to have recovered.
func (s *stats) storm(at time.Time, target int64) {
	s.mu.Lock()
	s.stormStart, s.stormTarget = at, target
	s.mu.Unlock()
}

// recover counts a connection established again after the storm.
func (s *stats) recover(at time.Time) {
	n := s.recovered.Add(1)
	s.mu.Lock()
	if n == s.stormTarget {
		s.recoveredAt = at
	}
	s.mu.Unlock()
	s.notify(eventRecovered, n)
}
