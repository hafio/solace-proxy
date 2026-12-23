package probe

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

// TestR1P1Only: a P1 request sends the one constant body, no VPN name, over
// HTTP/1.1, and nothing else reaches the node. The first request logs in with
// Basic auth, the later ones carry the session cookie alone, all on one
// connection (design 4.1, 15; R1, E20).
func TestR1P1Only(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec, "vpn one")
	for i := 0; i < 3; i++ {
		res := e.run(nc, model.ProbeRedundancy)
		if res.result != model.ResultOK {
			t.Fatalf("result %v: %v", res.result, res.fail)
		}
	}
	c := node.Counts()
	if c.Redundancy != 3 || c.Total != 3 || c.MessageVPN != 0 || c.Other != 0 || c.NotFound != 0 {
		t.Errorf("counts %+v", c)
	}
	if c.Connections != 1 || c.Logins != 1 {
		t.Errorf("connections %d, logins %d, want one of each", c.Connections, c.Logins)
	}
	for i, r := range node.Requests() {
		if r.Body != bodyRedundancy || r.Path != "/SEMP" || r.Method != "POST" || r.Proto != "HTTP/1.1" {
			t.Errorf("request %+v", r)
		}
		if first := i == 0; r.HasAuth != first || r.SessionOK == first || !r.AuthOK {
			t.Errorf("auth: %+v", r)
		}
		if strings.Contains(r.Body, "vpn one") {
			t.Errorf("a VPN name in a request body: %s", r.Body)
		}
		if got := r.Header.Get("Accept-Encoding"); got != "" {
			t.Errorf("Accept-Encoding %q sent", got)
		}
	}
}

func TestReplyShapesP1(t *testing.T) {
	cases := []struct {
		name    string
		script  func(*fakebroker.Script)
		want    model.ProbeResult
		role    string
		primary string
	}{
		{"primary", func(s *fakebroker.Script) {}, model.ResultOK, "Primary", "Local Active"},
		{"trimmed", func(s *fakebroker.Script) {
			s.Redundancy.Role = "  Primary\n"
			s.Redundancy.PrimaryActivity = "\tLocal Active "
		}, model.ResultOK, "Primary", "Local Active"},
		{"monitor is an answer", func(s *fakebroker.Script) { s.Redundancy = fakebroker.NewRedundancy("Monitor") }, model.ResultOK, "Monitor", ""},
		{"no redundancy element", func(s *fakebroker.Script) { s.Redundancy.Omit = true }, model.ResultParse, "", ""},
		{"no role", func(s *fakebroker.Script) { s.Redundancy.OmitRole = true }, model.ResultParse, "", ""},
		{"empty role", func(s *fakebroker.Script) { s.Redundancy.Role = " " }, model.ResultParse, "", ""},
		{"no own activity", func(s *fakebroker.Script) { s.Redundancy.OmitPrimaryActivity = true }, model.ResultParse, "", ""},
		{"empty own activity", func(s *fakebroker.Script) { s.Redundancy.PrimaryActivity = "" }, model.ResultParse, "", ""},
		{"backup without own activity", func(s *fakebroker.Script) {
			s.Redundancy = fakebroker.NewRedundancy("Backup")
			s.Redundancy.OmitBackupActivity = true
		}, model.ResultParse, "", ""},
		{"no execute-result", func(s *fakebroker.Script) { s.Failure.NoExecuteResult = true }, model.ResultParse, "", ""},
		{"case sensitive role is still an answer", func(s *fakebroker.Script) { s.Redundancy.Role = "primary" }, model.ResultOK, "primary", "Local Active"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			node.Update(tc.script)
			res := e.run(e.client(spec), model.ProbeRedundancy)
			if res.result != tc.want {
				t.Fatalf("result %v (%v), want %v", res.result, res.fail, tc.want)
			}
			if tc.want == model.ResultOK {
				if res.p1.Role != tc.role || res.p1.PrimaryActivity != tc.primary {
					t.Errorf("outcome %+v", res.p1)
				}
			}
		})
	}
}

// TestR17R20MateViewRead: the mate's view fields are read when present and
// their absence is no failure.
func TestR17MateViewFields(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) {
		s.Redundancy.SetActivities("Mate Active", "Local Inactive")
		s.Redundancy.MateRouterName = "a2/primary"
	})
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultOK || res.p1.PrimaryActivity != "Mate Active" ||
		res.p1.BackupActivity != "Local Inactive" || res.p1.MateRouterName != "a2/primary" {
		t.Fatalf("%v %+v", res.fail, res.p1)
	}
	node.Update(func(s *fakebroker.Script) {
		s.Redundancy.OmitBackupActivity = true
		s.Redundancy.MateRouterName = ""
	})
	res = e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultOK || res.p1.BackupActivity != "" || res.p1.MateRouterName != "" {
		t.Fatalf("%v %+v", res.fail, res.p1)
	}
}

// TestR5ActivityOutsideKnownSet: an unknown activity text is an answer and a
// rate-limited WARN with the text cut to 256 bytes and valid UTF-8.
func TestR5ActivityOutsideKnownSet(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	long := strings.Repeat("z", 300)
	node.Update(func(s *fakebroker.Script) { s.Redundancy.PrimaryActivity = long })
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultOK || len(res.p1.PrimaryActivity) != model.BrokerTextMax {
		t.Fatalf("%v %d", res.result, len(res.p1.PrimaryActivity))
	}
	lines := e.logs.lines("level=WARN", "activity text outside the known set")
	if len(lines) != 1 || strings.Contains(lines[0], long) || !utf8.ValidString(lines[0]) {
		t.Errorf("log lines %q", lines)
	}
}

// TestBrokerTextRoleAndDownReason: over-long broker text is cut to 256 bytes
// (design 4.1 step 6); invalid UTF-8 in character data makes encoding/xml
// refuse the document, so the reply is class parse and no raw bytes reach the
// log (the finding on the strict decoder; see the report).
func TestBrokerTextRoleAndInvalidUTF8(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Redundancy.Role = strings.Repeat("r", 300) })
	res := e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultOK || len(res.p1.Role) != 256 {
		t.Fatalf("%v role length %d", res.result, len(res.p1.Role))
	}
	raw := "<rpc-reply><rpc><show><redundancy><active-standby-role>Pri\xffmary</active-standby-role></redundancy></show></rpc>" +
		`<execute-result code="ok"/></rpc-reply>`
	node.Update(func(s *fakebroker.Script) { s.Failure = fakebroker.Failure{RawBody: []byte(raw)} })
	res = e.run(e.client(spec), model.ProbeRedundancy)
	if res.result != model.ResultParse || !strings.Contains(res.fail.msg, "(invalid UTF-8) at line 1") {
		t.Fatalf("invalid UTF-8: %v %v", res.result, res.fail)
	}
	if !utf8.ValidString(res.fail.msg) {
		t.Errorf("failure text is not valid UTF-8: %q", res.fail.msg)
	}
}
