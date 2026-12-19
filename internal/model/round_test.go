package model

import "testing"

func TestRoundResultNode(t *testing.T) {
	a1 := NodeID{Site: "site-a", Name: "a1"}
	a2 := NodeID{Site: "site-a", Name: "a2"}
	r := RoundResult{
		Number: 7,
		Tick:   t0(),
		Nodes: []NodeResult{
			{Node: a1, P1: P1Outcome{Result: ResultOK, Role: "Primary"}},
			{Node: a2, P1: P1Outcome{Result: ResultTimeout}},
		},
	}
	got, ok := r.Node(a2)
	if !ok || got.P1.Result != ResultTimeout {
		t.Errorf("Node(a2) = %+v, %v", got, ok)
	}
	if _, ok := r.Node(NodeID{Site: "site-b", Name: "b1"}); ok {
		t.Error("Node must report false for a node the round holds no result for")
	}
	if _, ok := (RoundResult{Synthetic: true}).Node(a1); ok {
		t.Error("a synthetic round holds no node results")
	}
}
