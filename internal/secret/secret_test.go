package secret

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const content = "hunter2-S3CR3T"

type embeds struct {
	Secret
	User string
}

type exported struct {
	User string
	Pass Secret
}

type hidden struct {
	user string
	pass Secret
}

func TestSecretMasksEveryVerb(t *testing.T) {
	s := New(content)
	verbs := []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%10s", "%-20v"}
	for _, verb := range verbs {
		for _, arg := range []any{s, &s} {
			got := fmt.Sprintf(verb, arg)
			if strings.Contains(got, content) {
				t.Errorf("%s of %T leaked the content: %q", verb, arg, got)
			}
			if !strings.Contains(got, "masked") {
				t.Errorf("%s of %T has no mask: %q", verb, arg, got)
			}
		}
	}
	if got := fmt.Sprintf("%v", s); got != Mask {
		t.Errorf("%%v = %q, want %q", got, Mask)
	}
	if got := fmt.Sprintf("%#v", s); got != `"`+Mask+`"` {
		t.Errorf("%%#v = %q, want the quoted mask", got)
	}
	if got := fmt.Sprint(s); got != Mask {
		t.Errorf("Sprint = %q, want %q", got, Mask)
	}
}

func TestSecretMethods(t *testing.T) {
	s := New(content)
	if s.String() != Mask {
		t.Errorf("String = %q", s.String())
	}
	if s.GoString() != `"`+Mask+`"` {
		t.Errorf("GoString = %q", s.GoString())
	}
	lv := s.LogValue()
	if lv.Kind() != slog.KindString || lv.String() != Mask {
		t.Errorf("LogValue = %v, want the mask as a string", lv)
	}
	if s.Reveal() != content {
		t.Errorf("Reveal = %q, want the content", s.Reveal())
	}
	if s.IsZero() {
		t.Error("IsZero of a filled secret")
	}
}

func TestSecretZeroValue(t *testing.T) {
	var s Secret
	if !s.IsZero() || s.Reveal() != "" {
		t.Errorf("zero secret: IsZero %v, Reveal %q", s.IsZero(), s.Reveal())
	}
	if !New("").IsZero() {
		t.Error("New(\"\") is not zero")
	}
	if got := fmt.Sprintf("%+v", s); got != Mask {
		t.Errorf("zero secret prints %q, want the mask", got)
	}
}

func TestSecretInStructs(t *testing.T) {
	// %x of a string field prints the bytes in hex, so that form is searched too.
	contentHex := hex.EncodeToString([]byte(content))
	tests := []struct {
		name string
		val  any
	}{
		{"embedded", embeds{Secret: New(content), User: "admin"}},
		{"embedded pointer", &embeds{Secret: New(content), User: "admin"}},
		{"exported field", exported{User: "admin", Pass: New(content)}},
		{"exported field pointer", &exported{User: "admin", Pass: New(content)}},
		{"unexported field", hidden{user: "admin", pass: New(content)}},
		{"unexported field pointer", &hidden{user: "admin", pass: New(content)}},
		{"slice", []Secret{New(content)}},
		{"map", map[string]Secret{"pass": New(content)}},
	}
	for _, tc := range tests {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d", "%p"} {
			got := fmt.Sprintf(verb, tc.val)
			if strings.Contains(got, content) || strings.Contains(got, contentHex) {
				t.Errorf("%s %s leaked the content: %q", tc.name, verb, got)
			}
		}
	}
	got := fmt.Sprintf("%+v", exported{User: "admin", Pass: New(content)})
	if !strings.Contains(got, "User:admin") || !strings.Contains(got, "Pass:"+Mask) {
		t.Errorf("exported field %%+v = %q, want the user and the mask", got)
	}
	got = fmt.Sprintf("%+v", embeds{Secret: New(content), User: "admin"})
	if !strings.Contains(got, Mask) {
		t.Errorf("embedded %%+v = %q, want the mask", got)
	}
	h := hidden{user: "admin", pass: New(content)}
	if h.user != "admin" || h.pass.IsZero() {
		t.Fatal("fixture is broken")
	}
}

func TestSecretInSlog(t *testing.T) {
	s := New(content)
	handlers := map[string]func(*bytes.Buffer) slog.Handler{
		"text": func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
		"json": func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
	}
	for name, mk := range handlers {
		var buf bytes.Buffer
		logger := slog.New(mk(&buf))
		logger.Info("probe", "pass", s)
		logger.Info("probe", slog.Any("pass", s))
		logger.Info("probe", slog.Any("cfg", exported{User: "admin", Pass: s}))
		logger.Info("probe", slog.Any("cfg", hidden{user: "admin", pass: s}))
		logger.Info("probe", slog.Group("semp", slog.Any("pass", s)))
		out := buf.String()
		if strings.Contains(out, content) {
			t.Errorf("%s handler leaked the content: %s", name, out)
		}
		if !strings.Contains(out, "masked") {
			t.Errorf("%s handler has no mask: %s", name, out)
		}
	}
}

func TestSecretMarshal(t *testing.T) {
	s := New(content)
	b, err := json.Marshal(exported{User: "admin", Pass: s})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if strings.Contains(string(b), content) || !strings.Contains(string(b), `"Pass":"`+Mask+`"`) {
		t.Errorf("json = %s, want the mask", b)
	}
	b, err = json.Marshal(s)
	if err != nil || string(b) != `"`+Mask+`"` {
		t.Errorf("json of a bare secret = %s, %v", b, err)
	}
	b, err = s.MarshalText()
	if err != nil || string(b) != Mask {
		t.Errorf("MarshalText = %q, %v", b, err)
	}
	b, err = s.MarshalJSON()
	if err != nil || string(b) != `"`+Mask+`"` {
		t.Errorf("MarshalJSON = %q, %v", b, err)
	}
}
