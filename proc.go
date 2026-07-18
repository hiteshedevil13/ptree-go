package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Process struct {
	PID      int        `json:"pid"`
	PPID     int        `json:"ppid"`
	Name     string     `json:"name"`
	Children []*Process `json:"children,omitempty"`
}

func readProcesses(root string) ([]*Process, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	procs := make([]*Process, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(entry.Name()); err != nil {
			continue
		}
		path := filepath.Join(root, entry.Name(), "status")
		proc, err := readStatus(path)
		if err != nil {
			continue
		}
		procs = append(procs, proc)
	}
	if len(procs) == 0 {
		return nil, fmt.Errorf("no process status files under %s", root)
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

func readStatus(path string) (*Process, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	proc := &Process{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "Name":
			proc.Name = strings.TrimSpace(value)
		case "Pid":
			proc.PID, _ = strconv.Atoi(strings.TrimSpace(value))
		case "PPid":
			proc.PPID, _ = strconv.Atoi(strings.TrimSpace(value))
		}
	}
	if proc.PID <= 0 || proc.Name == "" {
		return nil, fmt.Errorf("incomplete status file %s", path)
	}
	return proc, nil
}

func buildForest(procs []*Process) []*Process {
	byPID := make(map[int]*Process, len(procs))
	for _, proc := range procs {
		proc.Children = nil
		byPID[proc.PID] = proc
	}
	roots := make([]*Process, 0)
	for _, proc := range procs {
		parent, ok := byPID[proc.PPID]
		if ok && parent != proc {
			parent.Children = append(parent.Children, proc)
			continue
		}
		roots = append(roots, proc)
	}
	sortProcesses(roots)
	return roots
}

func sortProcesses(procs []*Process) {
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	for _, proc := range procs {
		sortProcesses(proc.Children)
	}
}

func filterForest(procs []*Process, needle string, depth int) []*Process {
	if depth < 0 {
		return nil
	}
	filtered := make([]*Process, 0)
	for _, proc := range procs {
		match := needle == "" || strings.Contains(strings.ToLower(proc.Name), needle)
		if match {
			clone := *proc
			clone.Children = clipForest(proc.Children, depth-1)
			filtered = append(filtered, &clone)
			continue
		}
		children := filterForest(proc.Children, needle, depth-1)
		if len(children) == 0 {
			continue
		}
		clone := *proc
		clone.Children = children
		filtered = append(filtered, &clone)
	}
	return filtered
}

func clipForest(procs []*Process, depth int) []*Process {
	if depth < 0 {
		return nil
	}
	clipped := make([]*Process, 0, len(procs))
	for _, proc := range procs {
		clone := *proc
		clone.Children = clipForest(proc.Children, depth-1)
		clipped = append(clipped, &clone)
	}
	return clipped
}

func renderForest(w io.Writer, procs []*Process) {
	for i, proc := range procs {
		renderProcess(w, proc, "", i == len(procs)-1)
	}
}

func renderProcess(w io.Writer, proc *Process, prefix string, last bool) {
	connector := "|- "
	childPrefix := prefix + "|  "
	if last {
		connector = "`- "
		childPrefix = prefix + "   "
	}
	fmt.Fprintf(w, "%s%s%s (%d)\n", prefix, connector, proc.Name, proc.PID)
	for i, child := range proc.Children {
		renderProcess(w, child, childPrefix, i == len(proc.Children)-1)
	}
}
