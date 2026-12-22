//go:build !linux

package main

import "testing"

func TestBindNoPortDoesNothing(t *testing.T) {
	if err := bindNoPort("tcp", "", nil); err != nil {
		t.Fatal(err)
	}
}
