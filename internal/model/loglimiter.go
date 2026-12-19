package model

import (
	"sync"
	"time"
)

// LogLimiter decides whether a rate-limited log line may be written now
// (design 11). The key names the line, for example the node, the request
// kind and the class of a probe failure. Keys must come from a bounded set
// (config names and fixed words, never client input), since the
// implementation remembers each one.
type LogLimiter interface {
	// Allow reports whether the line of this key may be written, and counts it
	// as written when it returns true.
	Allow(key string) bool
}

// logLimiterPruneAt is the number of remembered keys above which Allow drops
// the keys that have expired, so that the map stays small.
const logLimiterPruneAt = 1024

type logLimiter struct {
	clock Clock
	every time.Duration
	mu    sync.Mutex
	last  map[string]time.Time
}

// NewLogLimiter returns the clock-driven LogLimiter: the first line of a key
// is allowed, and the next one only when at least every has passed since the
// last allowed line of that key. It is safe for concurrent use.
func NewLogLimiter(clock Clock, every time.Duration) LogLimiter {
	return &logLimiter{clock: clock, every: every, last: make(map[string]time.Time)}
}

func (l *logLimiter) Allow(key string) bool {
	now := l.clock.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if prev, ok := l.last[key]; ok && now.Sub(prev) < l.every {
		return false
	}
	if len(l.last) >= logLimiterPruneAt {
		for k, t := range l.last {
			if now.Sub(t) >= l.every {
				delete(l.last, k)
			}
		}
	}
	l.last[key] = now
	return true
}
