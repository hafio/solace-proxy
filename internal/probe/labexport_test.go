package probe

import (
	"strings"
	"testing"
)

func TestLabExportConstants(t *testing.T) {
	if RequestRedundancy != bodyRedundancy || RequestMessageVPN != bodyMessageVPN ||
		RequestPath != semPath || MaxPages != maxPages {
		t.Fatal("the exported names must equal the prober's own constants")
	}
}

func TestCheckMoreCookie(t *testing.T) {
	good := `<rpc semp-version="x"><show><message-vpn><vpn-name>*</vpn-name><count></count></message-vpn></show></rpc>`
	next, err := CheckMoreCookie(good)
	if err != nil {
		t.Fatalf("good cookie refused: %v", err)
	}
	if !strings.Contains(next, "<message-vpn>") {
		t.Errorf("re-encoded cookie = %q", next)
	}
	bad := `<rpc><show><redundancy/></show></rpc>`
	if next, err = CheckMoreCookie(bad); err == nil || next != "" {
		t.Fatalf("a cookie that is not a show message-vpn request was accepted: %q, %v", next, err)
	}
	if !strings.Contains(err.Error(), "parse") {
		t.Errorf("error = %v, want class parse", err)
	}
}
