package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	stampLayout = "20060102T150405.000Z"
	timeLayout  = "2006-01-02T15:04:05.000Z"
)

// fileEntry is one stored file in manifest.json.
type fileEntry struct {
	File   string `json:"file"`
	Run    int    `json:"run"`
	Node   string `json:"node"`
	Kind   string `json:"kind"`
	Page   int    `json:"page,omitempty"`
	Status int    `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

// stopEntry records why the capture of one node stopped before its end.
type stopEntry struct {
	Run    int    `json:"run"`
	Node   string `json:"node"`
	Page   int    `json:"page"`
	Reason string `json:"reason"`
}

type manifestNode struct {
	Name    string `json:"name"`
	Host    string `json:"host"`
	Monitor bool   `json:"monitor,omitempty"`
}

type manifest struct {
	Tool     string              `json:"tool"`
	Mode     string              `json:"mode"`
	Label    string              `json:"label"`
	Started  string              `json:"started"`
	Finished string              `json:"finished"`
	Runs     int                 `json:"runs"`
	Every    string              `json:"every,omitempty"`
	For      string              `json:"for,omitempty"`
	Count    int                 `json:"count,omitempty"`
	Nodes    []manifestNode      `json:"nodes"`
	Files    []fileEntry         `json:"files"`
	Stops    []stopEntry         `json:"stops"`
	VPNsSeen map[string][]string `json:"vpns_seen,omitempty"`
}

// session is the output side of one run of a mode: the directory
// <out>/<label>, the files written into it and the manifest.
type session struct {
	e       env
	flags   runFlags
	mode    string
	cfg     labConfig
	dir     string
	started time.Time

	mu    sync.Mutex
	runs  int
	files []fileEntry
	stops []stopEntry
	seen  map[string]map[string]bool // node -> configured VPN names found in a reply
	werr  error                      // the first write error
}

func newSession(e env, mode string, f runFlags, cfg labConfig) (*session, error) {
	dir := filepath.Join(f.out, f.label)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create the output directory %q: %w; check that its parent exists and this user can write there", dir, err)
	}
	return &session{
		e: e, flags: f, mode: mode, cfg: cfg, dir: dir, started: e.clock.Now().UTC(),
		seen: map[string]map[string]bool{},
	}, nil
}

// stamp names a file by the time of its exchange, to the millisecond.
func stamp(t time.Time) string { return t.UTC().Format(stampLayout) }

// write stores v as one JSON file named after the exchange and lists it in
// the manifest. A write error is kept and reported when the run ends; the
// other items go on.
func (s *session) write(at time.Time, entry fileEntry, v any) {
	name := fmt.Sprintf("%s_r%d_%s_%s", stamp(at), entry.Run, entry.Node, entry.Kind)
	if entry.Page > 0 {
		name += fmt.Sprintf("_page%d", entry.Page)
	}
	entry.File = name + ".json"
	data, err := json.MarshalIndent(v, "", "  ")
	if err == nil {
		err = os.WriteFile(filepath.Join(s.dir, entry.File), append(data, '\n'), 0o600)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil && s.werr == nil {
		s.werr = fmt.Errorf("write %q: %w; check the free space and the permissions of %q", entry.File, err, s.dir)
	}
	s.files = append(s.files, entry)
}

func (s *session) stop(e stopEntry) {
	s.mu.Lock()
	s.stops = append(s.stops, e)
	s.mu.Unlock()
	s.e.out.printf("%s: node %s run %d page %d stopped: %s\n", s.mode, e.Node, e.Run, e.Page, e.Reason)
}

func (s *session) setRuns(n int) {
	s.mu.Lock()
	s.runs = n
	s.mu.Unlock()
}

// noteVPNs compares the configured VPN names with the text of a reply, for
// the summary only (the names are never sent to a broker).
func (s *session) noteVPNs(node, replyText string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.cfg.VPNs {
		if strings.Contains(replyText, "<name>"+xmlText(v.Name)+"</name>") {
			if s.seen[node] == nil {
				s.seen[node] = map[string]bool{}
			}
			s.seen[node][v.Name] = true
		}
	}
}

// finish writes manifest.json and returns the first write error.
func (s *session) finish() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sort.Slice(s.files, func(i, j int) bool { return s.files[i].File < s.files[j].File })
	m := manifest{
		Tool: "labcapture", Mode: s.mode, Label: s.flags.label,
		Started: s.started.Format(timeLayout), Finished: s.e.clock.Now().UTC().Format(timeLayout),
		Runs: s.runs, Count: s.flags.count, Files: s.files, Stops: s.stops,
	}
	if m.Stops == nil {
		m.Stops = []stopEntry{}
	}
	if s.flags.every > 0 {
		m.Every, m.For = s.flags.every.String(), s.flags.forDur.String()
	}
	for _, n := range s.cfg.Nodes {
		m.Nodes = append(m.Nodes, manifestNode{Name: n.Name, Host: n.Host, Monitor: n.Monitor})
		if names := s.seen[n.Name]; len(names) > 0 {
			if m.VPNsSeen == nil {
				m.VPNsSeen = map[string][]string{}
			}
			for v := range names {
				m.VPNsSeen[n.Name] = append(m.VPNsSeen[n.Name], v)
			}
			sort.Strings(m.VPNsSeen[n.Name])
		}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err == nil {
		err = os.WriteFile(filepath.Join(s.dir, "manifest.json"), append(data, '\n'), 0o600)
	}
	if err != nil && s.werr == nil {
		s.werr = fmt.Errorf("write manifest.json: %w; check the free space and the permissions of %q", err, s.dir)
	}
	for _, n := range s.cfg.Nodes {
		if names := m.VPNsSeen[n.Name]; len(names) > 0 {
			s.e.out.printf("%s: node %s lists the configured VPNs: %s\n", s.mode, n.Name, strings.Join(names, ", "))
		}
	}
	return s.werr
}

// repeat calls fn(run) once, and with every > 0 again at each tick until
// forDur has passed: forDur/every + 1 runs in all, a run being over before
// the next starts. A cancelled ctx ends it early. It returns the runs made.
func repeat(ctx context.Context, e env, every, forDur time.Duration, fn func(run int)) int {
	fn(1)
	if every <= 0 {
		return 1
	}
	total := int(forDur/every) + 1
	tick := e.clock.NewTicker(every)
	defer tick.Stop()
	for run := 2; run <= total; run++ {
		select {
		case <-ctx.Done():
			return run - 1
		case <-tick.C():
			fn(run)
		}
	}
	return total
}

// atNodes runs fn for every node of the lab at the same time and waits.
func atNodes(cfg labConfig, fn func(i int, n nodeConf)) {
	var wg sync.WaitGroup
	for i, n := range cfg.Nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn(i, n)
		}()
	}
	wg.Wait()
}
