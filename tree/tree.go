// Package tree owns the todo hierarchy and its mutations.
package tree

import (
	"errors"
	"fmt"
)

// Task is a node in a todo tree. Completed is meaningful only for leaves.
type Task struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Completed bool    `json:"completed,omitempty"`
	Expanded  bool    `json:"expanded"`
	Children  []*Task `json:"children,omitempty"`
}

type Tree struct {
	Roots  []*Task `json:"roots"`
	NextID int     `json:"next_id"`
}
type State int

const (
	Incomplete State = iota
	Partial
	Complete
)

func New() *Tree             { return &Tree{NextID: 1} }
func (t *Tree) Clone() *Tree { n := *t; n.Roots = cloneTasks(t.Roots); return &n }
func cloneTasks(in []*Task) []*Task {
	out := make([]*Task, len(in))
	for i, x := range in {
		y := *x
		y.Children = cloneTasks(x.Children)
		out[i] = &y
	}
	return out
}
func (t *Tree) newTask(title string) *Task {
	x := &Task{ID: fmt.Sprintf("t%d", t.NextID), Title: title, Expanded: true}
	t.NextID++
	return x
}
func (t *Tree) AddRoot(title string) *Task {
	x := t.newTask(title)
	t.Roots = append(t.Roots, x)
	return x
}
func (t *Tree) AddChild(parentID, title string) (*Task, error) {
	p := t.Find(parentID)
	if p == nil {
		return nil, errors.New("task not found")
	}
	p.Expanded = true
	x := t.newTask(title)
	p.Children = append(p.Children, x)
	return x, nil
}
func (t *Tree) AddSibling(id, title string) (*Task, error) {
	list, i := t.container(id)
	if i < 0 {
		return nil, errors.New("task not found")
	}
	x := t.newTask(title)
	*list = append(*list, nil)
	copy((*list)[i+2:], (*list)[i+1:])
	(*list)[i+1] = x
	return x, nil
}
func (t *Tree) Find(id string) *Task {
	var walk func([]*Task) *Task
	walk = func(xs []*Task) *Task {
		for _, x := range xs {
			if x.ID == id {
				return x
			}
			if y := walk(x.Children); y != nil {
				return y
			}
		}
		return nil
	}
	return walk(t.Roots)
}
func (t *Tree) container(id string) (*[]*Task, int) {
	var walk func(*[]*Task) (*[]*Task, int)
	walk = func(xs *[]*Task) (*[]*Task, int) {
		for i, x := range *xs {
			if x.ID == id {
				return xs, i
			}
			if y, j := walk(&x.Children); j >= 0 {
				return y, j
			}
		}
		return nil, -1
	}
	return walk(&t.Roots)
}
func (t *Tree) parent(id string) *Task {
	var walk func([]*Task) *Task
	walk = func(xs []*Task) *Task {
		for _, x := range xs {
			for _, c := range x.Children {
				if c.ID == id {
					return x
				}
			}
			if p := walk(x.Children); p != nil {
				return p
			}
		}
		return nil
	}
	return walk(t.Roots)
}
func (t *Tree) State(id string) State {
	x := t.Find(id)
	if x == nil {
		return Incomplete
	}
	return taskState(x)
}
func taskState(x *Task) State {
	if len(x.Children) == 0 {
		if x.Completed {
			return Complete
		}
		return Incomplete
	}
	n := 0
	for _, c := range x.Children {
		if taskState(c) == Complete {
			n++
		}
	}
	if n == 0 {
		return Incomplete
	}
	if n == len(x.Children) {
		return Complete
	}
	return Partial
}
func (t *Tree) Toggle(id string) error {
	x := t.Find(id)
	if x == nil {
		return errors.New("task not found")
	}
	if len(x.Children) > 0 {
		return errors.New("only leaf tasks can be completed")
	}
	x.Completed = !x.Completed
	return nil
}
func (t *Tree) Edit(id, title string) error {
	x := t.Find(id)
	if x == nil {
		return errors.New("task not found")
	}
	x.Title = title
	return nil
}
func (t *Tree) Delete(id string) error {
	xs, i := t.container(id)
	if i < 0 {
		return errors.New("task not found")
	}
	*xs = append((*xs)[:i], (*xs)[i+1:]...)
	return nil
}
func (t *Tree) Move(id string, delta int) error {
	xs, i := t.container(id)
	j := i + delta
	if i < 0 || j < 0 || j >= len(*xs) {
		return errors.New("cannot move task")
	}
	(*xs)[i], (*xs)[j] = (*xs)[j], (*xs)[i]
	return nil
}
func (t *Tree) Indent(id string) error {
	xs, i := t.container(id)
	if i <= 0 {
		return errors.New("no previous sibling")
	}
	p := (*xs)[i-1]
	x := (*xs)[i]
	*xs = append((*xs)[:i], (*xs)[i+1:]...)
	p.Children = append(p.Children, x)
	p.Expanded = true
	return nil
}
func (t *Tree) Unindent(id string) error {
	p := t.parent(id)
	if p == nil {
		return errors.New("task is already a root")
	}
	grand, pi := t.container(p.ID)
	child, i := t.container(id)
	x := (*child)[i]
	*child = append((*child)[:i], (*child)[i+1:]...)
	*grand = append(*grand, nil)
	copy((*grand)[pi+2:], (*grand)[pi+1:])
	(*grand)[pi+1] = x
	return nil
}
func (t *Tree) ToggleExpanded(id string) error {
	x := t.Find(id)
	if x == nil {
		return errors.New("task not found")
	}
	if len(x.Children) > 0 {
		x.Expanded = !x.Expanded
	}
	return nil
}

type Visible struct {
	Task  *Task
	Depth int
	State State
}

func (t *Tree) Visible() []Visible {
	var out []Visible
	var walk func([]*Task, int)
	walk = func(xs []*Task, d int) {
		for _, x := range xs {
			out = append(out, Visible{x, d, taskState(x)})
			if x.Expanded {
				walk(x.Children, d+1)
			}
		}
	}
	walk(t.Roots, 0)
	return out
}
