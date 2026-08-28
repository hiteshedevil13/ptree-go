package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadStatus(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "status")
	data := "Name:\tnode\nPid:\t42\nPPid:\t7\n"
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	proc, err := readStatus(path)
	if err != nil {
		t.Fatal(err)
	}
	if proc.PID != 42 || proc.PPID != 7 || proc.Name != "node" {
		t.Fatalf("unexpected process: %+v", proc)
	}
}

func TestReadProcesses(t *testing.T) {
	root := t.TempDir()
	writeStatus := func(pid, ppid int, name string) {
		dir := filepath.Join(root, fmt.Sprintf("%d", pid))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		data := fmt.Sprintf("Name:\t%s\nPid:\t%d\nPPid:\t%d\n", name, pid, ppid)
		if err := os.WriteFile(filepath.Join(dir, "status"), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeStatus(10, 0, "init")
	writeStatus(11, 10, "node")
	procs, err := readProcesses(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(procs) != 2 {
		t.Fatalf("got %d processes", len(procs))
	}
	if procs[0].PID != 10 || procs[1].PID != 11 {
		t.Fatalf("unexpected order: %+v", procs)
	}
}

func TestBuildForest(t *testing.T) {
	procs := []*Process{
		{PID: 1, Name: "init"},
		{PID: 2, PPID: 1, Name: "node"},
		{PID: 3, PPID: 2, Name: "worker"},
	}
	roots := buildForest(procs)
	if len(roots) != 1 {
		t.Fatalf("got %d roots", len(roots))
	}
	root := roots[0]
	if len(root.Children) != 1 || root.Children[0].Name != "node" {
		t.Fatalf("unexpected child: %+v", root.Children)
	}
	if len(root.Children[0].Children) != 1 || root.Children[0].Children[0].Name != "worker" {
		t.Fatalf("unexpected grandchild: %+v", root.Children[0].Children)
	}
}

func TestFilterForest(t *testing.T) {
	tree := []*Process{
		{PID: 1, Name: "init", Children: []*Process{
			{PID: 2, Name: "node", Children: []*Process{
				{PID: 3, Name: "worker"},
			}},
		}},
		{PID: 4, Name: "sleep"},
	}
	filtered := filterForest(tree, "node", 2)
	if len(filtered) != 1 || filtered[0].Name != "init" {
		t.Fatalf("unexpected roots: %+v", filtered)
	}
	node := filtered[0].Children[0]
	if node.Name != "node" {
		t.Fatalf("unexpected match: %+v", node)
	}
	if len(node.Children) != 1 || node.Children[0].Name != "worker" {
		t.Fatalf("unexpected subtree: %+v", node.Children)
	}
}

func TestFilterForestDepth(t *testing.T) {
	tree := []*Process{
		{PID: 1, Name: "init", Children: []*Process{{PID: 2, Name: "node"}}},
	}
	filtered := filterForest(tree, "init", 0)
	if len(filtered) != 1 || len(filtered[0].Children) != 0 {
		t.Fatalf("unexpected depth result: %+v", filtered)
	}
}

func TestRenderForest(t *testing.T) {
	tree := []*Process{
		{PID: 1, Name: "init", Children: []*Process{{PID: 2, Name: "node"}}},
	}
	var buf bytes.Buffer
	renderForest(&buf, tree)
	got := buf.String()
	for _, want := range []string{"init (1)", "`- node (2)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %q", want, got)
		}
	}
}
