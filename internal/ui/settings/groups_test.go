package settings

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestEveryRowIsInOneGroup(t *testing.T) {
	seen := map[int]int{}
	for _, g := range groups {
		for _, field := range g.fields {
			seen[field]++
		}
	}
	for field := range FieldCount {
		if seen[field] != 1 {
			t.Errorf("field %d is in %d groups", field, seen[field])
		}
	}
}

func TestGroupsFoldByKeyAndStepByTab(t *testing.T) {
	s := openState(testContext())
	if !s.isFolded(2) || s.isFolded(0) {
		t.Fatal("the less-used groups do not start folded")
	}
	s.Field = headingField(0)
	s.Key(key("tab"), testContext())
	if s.Field != headingField(1) {
		t.Fatalf("tab left the cursor on %d", s.Field)
	}
	s.Key(key("shift+tab"), testContext())
	if s.Field != headingField(0) {
		t.Fatalf("shift+tab left the cursor on %d", s.Field)
	}
	s.Key(key("enter"), testContext())
	if !s.isFolded(0) {
		t.Fatal("enter on a heading did not fold it")
	}
	s.Key(key("enter"), testContext())
	if s.isFolded(0) {
		t.Fatal("enter on a heading did not unfold it")
	}
	s.Field = FieldTheme
	s.Key(key(" "), testContext())
	if !s.isFolded(0) || s.Field != headingField(0) {
		t.Fatal("space on a row did not fold its group onto the heading")
	}
}

func TestGroupHeadingClickFolds(t *testing.T) {
	s := openState(testContext())
	ctx := viewContext()
	ctx.Height = 60
	s.View(ctx)
	s.Click(0, 0, testContext())
	if !s.isFolded(0) {
		t.Fatal("a click on a heading did not fold it")
	}
}

func TestCardFitsFortyRowsWithLessUsedGroupsFolded(t *testing.T) {
	s := openState(testContext())
	ctx := viewContext()
	ctx.Envs = []Env{{Name: "work"}}
	body := ansi.Strip(s.View(ctx).Body)
	if n := len(strings.Split(body, "\n")); n > 40-6 {
		t.Fatalf("the card paints %d lines", n)
	}
	if slices.Contains(s.order(), FieldDocs) {
		t.Fatal("the help group starts open")
	}
}
