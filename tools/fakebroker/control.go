package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

// maxControlBody bounds the JSON a control request may carry.
const maxControlBody = 4 << 10

// controlRequest is the body of `POST /control`. Every field but node is
// optional; unknown fields are refused. activity is the activity of the
// node's own-role virtual router (the backup one for role Backup, else the
// primary one) and mate_activity that of the other router.
//
//	{"node":"a1","role":"Backup","activity":"Local Active",
//	 "vpn":{"name":"vpn1","local_status":"Standby"},"failure":"none"}
type controlRequest struct {
	Node         string      `json:"node"`
	Role         *string     `json:"role"`
	Activity     *string     `json:"activity"`
	MateActivity *string     `json:"mate_activity"`
	VPN          *controlVPN `json:"vpn"`
	Failure      *string     `json:"failure"`
}

// controlVPN adds or changes one VPN entry, or removes it.
type controlVPN struct {
	Name        string  `json:"name"`
	LocalStatus *string `json:"local_status"`
	Remove      bool    `json:"remove"`
}

// failureModes is the fixed list of failure words and what each scripts.
func failureModes() (words []string, byWord map[string]fakebroker.Failure) {
	byWord = map[string]fakebroker.Failure{
		"none":          {},
		"http-500":      {HTTPStatus: http.StatusInternalServerError},
		"http-503":      {HTTPStatus: http.StatusServiceUnavailable},
		"redirect":      {HTTPStatus: http.StatusFound, Location: "https://redirect.example.internal/SEMP"},
		"execute-error": {ExecuteCode: "fail", Reason: "scripted failure"},
		"hang":          {Hang: true},
		"delay-2500ms":  {Delay: 2500 * time.Millisecond},
		"delay-4s":      {Delay: 4 * time.Second},
		"malformed":     {Malformed: true},
	}
	words = []string{"none", "http-500", "http-503", "redirect", "execute-error", "hang",
		"delay-2500ms", "delay-4s", "malformed"}
	return words, byWord
}

func texts[T ~string](all []T) []string {
	out := make([]string, len(all))
	for i, a := range all {
		out[i] = string(a)
	}
	return out
}

// controller is the handler of the control endpoint.
type controller struct {
	nodes map[string]*fakebroker.Node
	port  string // the control port, as text, for the Host check
}

func newController(nodes map[string]*fakebroker.Node, port string) *controller {
	return &controller{nodes: nodes, port: port}
}

// hostOK reports whether a Host header names this endpoint the way a local
// client does: a loopback IP literal or localhost, with the control port. A
// web page on the developer machine, or DNS rebinding, sends another name
// (design 10).
func (c *controller) hostOK(host string) bool {
	h, p, err := net.SplitHostPort(host)
	if err != nil || p != c.port {
		return false
	}
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(h)
	return err == nil && ip.IsLoopback()
}

func (c *controller) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !c.hostOK(r.Host) {
		reply(w, http.StatusForbidden, "the Host header must be a loopback IP address or localhost with the control port")
		return
	}
	if r.URL.Path != "/control" {
		reply(w, http.StatusNotFound, "no such path: the only endpoint is POST /control")
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		reply(w, http.StatusMethodNotAllowed, "use POST")
		return
	}
	// A cross-site form or fetch cannot send application/json without a
	// preflight, which this endpoint never answers.
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		reply(w, http.StatusUnsupportedMediaType, "send the body with Content-Type: application/json")
		return
	}
	body := http.MaxBytesReader(w, r.Body, maxControlBody)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	var req controlRequest
	if err := dec.Decode(&req); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			reply(w, http.StatusRequestEntityTooLarge, "request body is larger than 4096 bytes")
			return
		}
		reply(w, http.StatusBadRequest, "the body is not a valid control request: "+err.Error())
		return
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		reply(w, http.StatusBadRequest, "the body holds more than one JSON value")
		return
	}
	node, change, status, err := c.plan(req)
	if err != nil {
		reply(w, status, err.Error())
		return
	}
	node.Update(change)
	reply(w, http.StatusOK, "")
}

// plan validates the whole request before anything changes, and returns the
// node and the change to apply to its script.
func (c *controller) plan(req controlRequest) (*fakebroker.Node, func(*fakebroker.Script), int, error) {
	if err := validate.Name("node", req.Node); err != nil {
		return nil, nil, http.StatusBadRequest, err
	}
	node, ok := c.nodes[req.Node]
	if !ok {
		return nil, nil, http.StatusNotFound, errors.New("unknown node " + strconv.Quote(req.Node))
	}
	if req.Role == nil && req.Activity == nil && req.MateActivity == nil && req.VPN == nil && req.Failure == nil {
		return nil, nil, http.StatusBadRequest, errors.New("nothing to change: give role, activity, mate_activity, vpn or failure")
	}
	if req.Activity != nil || req.MateActivity != nil {
		role := node.Script().Redundancy.Role
		if req.Role != nil {
			role = *req.Role
		}
		if role != "Primary" && role != "Backup" {
			return nil, nil, http.StatusBadRequest, errors.New("activity and mate_activity need a node whose role is " +
				"Primary or Backup, and the role of node " + strconv.Quote(req.Node) + " would be " + strconv.Quote(role) +
				": set role first, in the same request or an earlier one")
		}
	}
	var steps []func(*fakebroker.Script)
	check := func(field string, v *string, allowed []string, apply func(*fakebroker.Script, string)) error {
		if v == nil {
			return nil
		}
		if err := validate.Enum(field, *v, allowed...); err != nil {
			return err
		}
		val := *v
		steps = append(steps, func(s *fakebroker.Script) { apply(s, val) })
		return nil
	}
	if err := check("role", req.Role, roles(), func(s *fakebroker.Script, v string) {
		keep := s.Redundancy.MateRouterName
		s.Redundancy = fakebroker.NewRedundancy(v)
		s.Redundancy.MateRouterName = keep
	}); err != nil {
		return nil, nil, http.StatusBadRequest, err
	}
	acts := texts(model.AllActivities())
	if err := check("activity", req.Activity, acts, func(s *fakebroker.Script, v string) {
		_, other := ownOther(s.Redundancy)
		s.Redundancy.SetActivities(v, other)
	}); err != nil {
		return nil, nil, http.StatusBadRequest, err
	}
	if err := check("mate_activity", req.MateActivity, acts, func(s *fakebroker.Script, v string) {
		own, _ := ownOther(s.Redundancy)
		s.Redundancy.SetActivities(own, v)
	}); err != nil {
		return nil, nil, http.StatusBadRequest, err
	}
	failWords, failModes := failureModes()
	if err := check("failure", req.Failure, failWords, func(s *fakebroker.Script, v string) {
		s.Failure = failModes[v]
	}); err != nil {
		return nil, nil, http.StatusBadRequest, err
	}
	if req.VPN != nil {
		step, err := planVPN(*req.VPN)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}
		steps = append(steps, step)
	}
	return node, func(s *fakebroker.Script) {
		for _, st := range steps {
			st(s)
		}
	}, http.StatusOK, nil
}

func planVPN(v controlVPN) (func(*fakebroker.Script), error) {
	if err := validate.VPNName("vpn.name", v.Name); err != nil {
		return nil, err
	}
	if v.Remove && v.LocalStatus != nil {
		return nil, errors.New("vpn: remove and local_status do not go together")
	}
	status := string(model.LocalStatusUp)
	if v.LocalStatus != nil {
		if err := validate.Enum("vpn.local_status", *v.LocalStatus, texts(model.AllLocalStatuses())...); err != nil {
			return nil, err
		}
		status = *v.LocalStatus
	}
	name, remove, given := v.Name, v.Remove, v.LocalStatus != nil
	return func(s *fakebroker.Script) {
		for i, e := range s.VPNs {
			if e.Name != name {
				continue
			}
			switch {
			case remove:
				s.VPNs = append(s.VPNs[:i], s.VPNs[i+1:]...)
			case given:
				s.VPNs[i].LocalStatus = status
			}
			return
		}
		if !remove {
			s.VPNs = append(s.VPNs, fakebroker.NewVPN(name, model.LocalStatus(status)))
		}
	}, nil
}

// ownOther returns the activity of the own-role router and of the other one.
func ownOther(r fakebroker.Redundancy) (own, other string) {
	if r.Role == "Backup" {
		return r.BackupActivity, r.PrimaryActivity
	}
	return r.PrimaryActivity, r.BackupActivity
}

// reply writes {"ok":true} or {"error":"..."}.
func reply(w http.ResponseWriter, status int, errText string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if errText == "" {
		_, _ = io.WriteString(w, `{"ok":true}`+"\n")
		return
	}
	b, _ := json.Marshal(map[string]string{"error": errText})
	_, _ = w.Write(append(b, '\n'))
}
