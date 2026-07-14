package main

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"github.com/balalida/tree-todo/storage"
	"github.com/balalida/tree-todo/tree"
	"os"
	"path/filepath"
	"strings"
)

var selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("62")).Foreground(lipgloss.Color("230"))
var muted = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

type model struct {
	tree                 *tree.Tree
	path                 string
	cursor               int
	input                textinput.Model
	mode, target, status string
	undo, redo           []*tree.Tree
}

func main() {
	p, e := storage.Path()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if len(os.Args) == 3 && (os.Args[1] == "import" || os.Args[1] == "export") {
		if e := transfer(p, os.Args[1], os.Args[2]); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: tree-todo [import|export FILE]")
		os.Exit(2)
	}
	t, e := storage.Load(p)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	in := textinput.New()
	in.Prompt = "> "
	m := model{tree: t, path: p, input: in}
	if _, e = tea.NewProgram(m).Run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}

func transfer(dataPath, action, file string) error {
	if action == "export" {
		t, err := storage.Load(dataPath)
		if err != nil {
			return err
		}
		if filepath.Ext(file) == ".md" {
			return os.WriteFile(file, []byte(storage.ExportMarkdown(t)), 0644)
		}
		b, err := storage.ExportJSON(t)
		if err != nil {
			return err
		}
		return os.WriteFile(file, append(b, '\n'), 0644)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var t *tree.Tree
	if filepath.Ext(file) == ".md" {
		t, err = storage.ImportMarkdown(string(b))
	} else {
		t, err = storage.ImportJSON(b)
	}
	if err != nil {
		return err
	}
	return storage.Save(dataPath, t)
}
func (m model) Init() tea.Cmd { return nil }
func (m *model) current() *tree.Task {
	v := m.tree.Visible()
	if len(v) == 0 {
		return nil
	}
	if m.cursor >= len(v) {
		m.cursor = len(v) - 1
	}
	return v[m.cursor].Task
}
func (m *model) save() {
	if e := storage.Save(m.path, m.tree); e != nil {
		m.status = e.Error()
	} else {
		m.status = "saved"
	}
}
func (m *model) mutate(f func() error) {
	before := m.tree.Clone()
	if e := f(); e != nil {
		m.status = e.Error()
		return
	}
	m.undo = append(m.undo, before)
	m.redo = nil
	m.save()
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode != "" {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		if k, ok := msg.(tea.KeyPressMsg); ok {
			switch k.String() {
			case "esc":
				m.mode = ""
				return m, nil
			case "enter":
				title := strings.TrimSpace(m.input.Value())
				if title != "" {
					m.applyInput(title)
				}
				m.mode = ""
				return m, nil
			}
		}
		return m, cmd
	}
	if k, ok := msg.(tea.KeyPressMsg); ok {
		key := k.String()
		v := m.tree.Visible()
		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			if m.cursor < len(v)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "g":
			m.cursor = 0
		case "G":
			if len(v) > 0 {
				m.cursor = len(v) - 1
			}
		case "a":
			m.start("root")
		case "c":
			if m.current() != nil {
				m.start("child")
			}
		case "s":
			if m.current() != nil {
				m.start("sibling")
			}
		case "e":
			if x := m.current(); x != nil {
				m.startEdit(x)
			}
		case "d":
			if x := m.current(); x != nil {
				m.mutate(func() error { return m.tree.Delete(x.ID) })
				if m.cursor >= len(m.tree.Visible()) {
					m.cursor = max(0, len(m.tree.Visible())-1)
				}
			}
		case "space", "x":
			if x := m.current(); x != nil {
				m.mutate(func() error { return m.tree.Toggle(x.ID) })
			}
		case "enter", "l", "h":
			if x := m.current(); x != nil && len(x.Children) > 0 {
				m.mutate(func() error { return m.tree.ToggleExpanded(x.ID) })
			}
		case "J":
			if x := m.current(); x != nil {
				m.mutate(func() error { return m.tree.Move(x.ID, 1) })
			}
		case "K":
			if x := m.current(); x != nil {
				m.mutate(func() error { return m.tree.Move(x.ID, -1) })
			}
		case ">":
			if x := m.current(); x != nil {
				m.mutate(func() error { return m.tree.Indent(x.ID) })
			}
		case "<":
			if x := m.current(); x != nil {
				m.mutate(func() error { return m.tree.Unindent(x.ID) })
			}
		case "u":
			if n := len(m.undo); n > 0 {
				m.redo = append(m.redo, m.tree.Clone())
				m.tree = m.undo[n-1]
				m.undo = m.undo[:n-1]
				m.save()
			}
		case "ctrl+r":
			if n := len(m.redo); n > 0 {
				m.undo = append(m.undo, m.tree.Clone())
				m.tree = m.redo[n-1]
				m.redo = m.redo[:n-1]
				m.save()
			}
		case "E":
			m.status = "export: use tree-todo export <file>"
		}
	}
	return m, nil
}
func (m *model) start(mode string) { m.mode = mode; m.input.SetValue(""); m.input.Focus() }
func (m *model) startEdit(x *tree.Task) {
	m.mode = "edit"
	m.target = x.ID
	m.input.SetValue(x.Title)
	m.input.Focus()
}
func (m *model) applyInput(title string) {
	mode, target := m.mode, m.target
	m.mutate(func() error {
		switch mode {
		case "root":
			m.tree.AddRoot(title)
		case "child":
			_, e := m.tree.AddChild(m.current().ID, title)
			return e
		case "sibling":
			_, e := m.tree.AddSibling(m.current().ID, title)
			return e
		case "edit":
			return m.tree.Edit(target, title)
		}
		return nil
	})
}
func (m model) View() tea.View {
	var b strings.Builder
	b.WriteString("tree-todo  ")
	b.WriteString(muted.Render("a root · c child · s sibling · e edit · x toggle · d delete · </> indent · J/K move · u/ctrl-r undo/redo · q quit"))
	b.WriteString("\n\n")
	v := m.tree.Visible()
	if len(v) == 0 {
		b.WriteString(muted.Render("No tasks yet — press a to add one."))
	}
	for i, n := range v {
		mark := "[ ]"
		switch n.State {
		case tree.Partial:
			mark = "[-]"
		case tree.Complete:
			mark = "[x]"
		}
		fold := " "
		if len(n.Task.Children) > 0 {
			if n.Task.Expanded {
				fold = "▾"
			} else {
				fold = "▸"
			}
		}
		line := fmt.Sprintf("%s%s %s %s", strings.Repeat("  ", n.Depth), fold, mark, n.Task.Title)
		if i == m.cursor {
			line = selectedStyle.Render(line)
		}
		b.WriteString(line + "\n")
	}
	if m.mode != "" {
		b.WriteString("\n" + m.input.View())
	}
	if m.status != "" {
		b.WriteString("\n" + muted.Render(m.status))
	}
	return tea.NewView(b.String())
}
