package tree

import "testing"

func TestCompletionPropagation(t *testing.T) {
	x := New()
	p := x.AddRoot("p")
	a, _ := x.AddChild(p.ID, "a")
	b, _ := x.AddChild(p.ID, "b")
	if x.State(p.ID) != Incomplete {
		t.Fatal("initial")
	}
	x.Toggle(a.ID)
	if x.State(p.ID) != Partial {
		t.Fatal("partial")
	}
	x.Toggle(b.ID)
	if x.State(p.ID) != Complete {
		t.Fatal("complete")
	}
}
func TestMutationsAndVisible(t *testing.T) {
	x := New()
	a := x.AddRoot("a")
	b := x.AddRoot("b")
	c, _ := x.AddSibling(a.ID, "c")
	if x.Move(c.ID, 1) != nil || x.Roots[1] != b {
		t.Fatal("move")
	}
	if x.Indent(b.ID) != nil || x.parent(b.ID) != a {
		t.Fatal("indent")
	}
	if x.Unindent(b.ID) != nil || x.parent(b.ID) != nil {
		t.Fatal("unindent")
	}
	x.AddChild(a.ID, "hidden")
	x.ToggleExpanded(a.ID)
	if len(x.Visible()) != 3 {
		t.Fatal("visible")
	}
	if x.Delete(c.ID) != nil || x.Find(c.ID) != nil {
		t.Fatal("delete")
	}
}
