package storage

import (
	"github.com/balalida/tree-todo/tree"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	x := tree.New()
	x.AddRoot("one")
	if e := Save(p, x); e != nil {
		t.Fatal(e)
	}
	y, e := Load(p)
	if e != nil || len(y.Roots) != 1 || y.Roots[0].Title != "one" {
		t.Fatal(e)
	}
}
func TestMarkdownRoundTrip(t *testing.T) {
	x := tree.New()
	p := x.AddRoot("parent")
	c, _ := x.AddChild(p.ID, "child")
	x.Toggle(c.ID)
	md := ExportMarkdown(x)
	y, e := ImportMarkdown(md)
	if e != nil || len(y.Roots) != 1 || len(y.Roots[0].Children) != 1 || y.State(y.Roots[0].ID) != tree.Complete {
		t.Fatalf("%v %s", e, md)
	}
	if !strings.Contains(md, "- [x] child") {
		t.Fatal(md)
	}
	_, e = os.Stat(".")
	if e != nil {
		t.Fatal(e)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	x := tree.New()
	x.AddRoot("one")
	b, err := ExportJSON(x)
	if err != nil {
		t.Fatal(err)
	}
	y, err := ImportJSON(b)
	if err != nil || len(y.Roots) != 1 || y.Roots[0].Title != "one" {
		t.Fatalf("%v", err)
	}
}
