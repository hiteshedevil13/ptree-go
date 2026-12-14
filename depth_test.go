package main

import "testing"

func TestFilterForestDepthZero(t *testing.T) {
	tree := []*Process{
		{PID: 1, Name: "init", Children: []*Process{{PID: 2, Name: "node"}}},
	}
	filtered := filterForest(tree, "init", 0)
	if len(filtered) != 1 {
		t.Fatalf("got %d roots", len(filtered))
	}
	if filtered[0].Name != "init" {
		t.Fatalf("unexpected root %q", filtered[0].Name)
	}
	if len(filtered[0].Children) != 0 {
		t.Fatalf("got %d children", len(filtered[0].Children))
	}
}
