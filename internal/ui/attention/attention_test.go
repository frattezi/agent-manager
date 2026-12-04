package attention

import "testing"

func TestReading(t *testing.T) {
	cases := []struct {
		list List
		want string
	}{
		{nil, "nothing needs you"},
		{List{{Key: "s", Aside: true}}, "nothing needs you"},
		{List{{Key: "a"}, {Key: "b"}}, "2 waiting"},
		{List{{Key: "a", State: Failed}}, "1 failed"},
		{List{{Key: "a"}, {Key: "b", State: Failed}, {Key: "c", State: Failed}}, "1 waiting · 2 failed"},
	}
	for _, c := range cases {
		if got := c.list.Reading(); got != c.want {
			t.Errorf("Reading(%v) = %q, want %q", c.list, got, c.want)
		}
	}
}

func TestNextVisitsInOrderAndWraps(t *testing.T) {
	list := List{{Key: "c"}, {Key: "a"}, {Key: "z", Aside: true}}
	order := []string{"a", "b", "c", "z"}
	got := ""
	var visited []string
	for range 3 {
		next, ok := list.Next(order, got)
		if !ok {
			t.Fatal("no next")
		}
		visited = append(visited, next)
		got = next
	}
	if want := []string{"a", "c", "a"}; visited[0] != want[0] || visited[1] != want[1] || visited[2] != want[2] {
		t.Fatalf("visited %v, want %v", visited, want)
	}
	if next, _ := list.Next(order, "b"); next != "c" {
		t.Fatalf("from a row that needs nothing: %q", next)
	}
	if _, ok := (List{{Key: "q"}}).Next(order, ""); ok {
		t.Fatal("an Item outside the rows was visited")
	}
}

func TestReadingForNarrowKeepsNumbers(t *testing.T) {
	cases := []struct {
		list List
		want string
	}{
		{nil, "0"},
		{List{{Key: "a"}, {Key: "b"}}, "2"},
		{List{{Key: "a", State: Failed}}, "1"},
		{List{{Key: "a"}, {Key: "b", State: Failed}, {Key: "c", State: Failed}}, "1 · 2"},
	}
	for _, c := range cases {
		if got := c.list.ReadingFor(true); got != c.want {
			t.Errorf("ReadingFor(true) of %v = %q, want %q", c.list, got, c.want)
		}
	}
}
