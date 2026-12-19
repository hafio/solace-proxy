package model

import "testing"

func TestBuildInfoShort(t *testing.T) {
	b := BuildInfo{Version: "v1.2.3", Commit: "abc1234"}
	if got, want := b.Short(), "v1.2.3"; got != want {
		t.Fatalf("Short() = %q, want %q", got, want)
	}
}

func TestBuildInfoLong(t *testing.T) {
	b := BuildInfo{Version: "v1.2.3", Commit: "abc1234"}
	if got, want := b.Long(), "version v1.2.3\ncommit abc1234"; got != want {
		t.Fatalf("Long() = %q, want %q", got, want)
	}
}

func TestBuildInfoZeroValue(t *testing.T) {
	var b BuildInfo
	if got := b.Short(); got != "" {
		t.Fatalf("zero Short() = %q, want empty", got)
	}
	if got, want := b.Long(), "version \ncommit "; got != want {
		t.Fatalf("zero Long() = %q, want %q", got, want)
	}
}
