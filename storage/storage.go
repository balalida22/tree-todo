// Package storage persists todo trees and converts Markdown checklists.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/balalida/tree-todo/tree"
	"os"
	"path/filepath"
	"strings"
)

const Version = 1

type document struct {
	Version int        `json:"version"`
	Tree    *tree.Tree `json:"tree"`
}

func Path() (string, error) {
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" {
		h, e := os.UserHomeDir()
		if e != nil {
			return "", e
		}
		d = filepath.Join(h, ".local", "share")
	}
	return filepath.Join(d, "tree-todo", "todos.json"), nil
}
func Save(path string, t *tree.Tree) error {
	b, e := json.MarshalIndent(document{Version, t}, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	return os.WriteFile(path, append(b, '\n'), 0644)
}
func Load(path string) (*tree.Tree, error) {
	b, e := os.ReadFile(path)
	if errors.Is(e, os.ErrNotExist) {
		return tree.New(), nil
	}
	if e != nil {
		return nil, e
	}
	var d document
	if e = json.Unmarshal(b, &d); e != nil {
		return nil, e
	}
	if d.Version != Version {
		return nil, fmt.Errorf("unsupported file version %d", d.Version)
	}
	if d.Tree == nil {
		return tree.New(), nil
	}
	return d.Tree, nil
}
func ExportMarkdown(t *tree.Tree) string {
	var b strings.Builder
	var walk func([]*tree.Task, int)
	walk = func(xs []*tree.Task, d int) {
		for _, x := range xs {
			s := " "
			if t.State(x.ID) == tree.Complete {
				s = "x"
			}
			fmt.Fprintf(&b, "%s- [%s] %s\n", strings.Repeat("  ", d), s, x.Title)
			walk(x.Children, d+1)
		}
	}
	walk(t.Roots, 0)
	return b.String()
}
func ImportMarkdown(in string) (*tree.Tree, error) {
	t := tree.New()
	var stack []*tree.Task
	for _, line := range strings.Split(in, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		spaces := len(line) - len(strings.TrimLeft(line, " "))
		d := spaces / 2
		s := strings.TrimSpace(line)
		if !strings.HasPrefix(s, "- [") || len(s) < 6 {
			return nil, fmt.Errorf("invalid checklist line: %q", line)
		}
		checked := s[3] == 'x' || s[3] == 'X'
		if s[4] != ']' || s[5] != ' ' {
			return nil, fmt.Errorf("invalid checklist line: %q", line)
		}
		title := s[6:]
		var x *tree.Task
		if d == 0 {
			x = t.AddRoot(title)
		} else {
			if d > len(stack) {
				return nil, fmt.Errorf("invalid indentation: %q", line)
			}
			var e error
			x, e = t.AddChild(stack[d-1].ID, title)
			if e != nil {
				return nil, e
			}
		}
		x.Completed = checked
		if d < len(stack) {
			stack = stack[:d]
		}
		stack = append(stack, x)
	}
	return t, nil
}
func ExportJSON(t *tree.Tree) ([]byte, error) {
	return json.MarshalIndent(document{Version, t}, "", "  ")
}
func ImportJSON(b []byte) (*tree.Tree, error) {
	var d document
	if e := json.Unmarshal(b, &d); e != nil {
		return nil, e
	}
	if d.Version != Version || d.Tree == nil {
		return nil, errors.New("invalid todo JSON")
	}
	return d.Tree, nil
}
