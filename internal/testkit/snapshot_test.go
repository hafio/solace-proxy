package testkit

import (
	"sync"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestSnapshotHolder(t *testing.T) {
	ids := []model.RouteID{{Listener: "l", Route: "r"}}
	first := model.NewInitialSnapshot(ids)
	h := NewSnapshotHolder(first)
	if h.Snapshot() != first {
		t.Fatal("Snapshot() must return the snapshot the holder was made with")
	}

	second := model.NewSnapshot(model.SnapshotData{Round: model.Round{Number: 2}})
	h.Set(second)
	if h.Snapshot() != second {
		t.Error("Snapshot() must return the snapshot last set")
	}

	var src model.SnapshotSource = h
	if src.Snapshot().Round().Number != 2 {
		t.Error("the holder must serve as a model.SnapshotSource")
	}
}

func TestSnapshotHolderNeverReturnsNil(t *testing.T) {
	if got := NewSnapshotHolder(nil).Snapshot(); got == nil || got.RouteCount() != 0 {
		t.Errorf("a holder made with nil serves %v, want an empty initial snapshot", got)
	}
	h := NewSnapshotHolder(model.NewInitialSnapshot([]model.RouteID{{Listener: "l", Route: "r"}}))
	h.Set(nil)
	if got := h.Snapshot(); got == nil || got.RouteCount() != 0 {
		t.Errorf("Set(nil) leaves %v, want an empty initial snapshot", got)
	}
}

func TestSnapshotHolderConcurrentUse(t *testing.T) {
	h := NewSnapshotHolder(nil)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				h.Set(model.NewInitialSnapshot(nil))
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = h.Snapshot().WarmingUp()
			}
		}()
	}
	wg.Wait()
}
