package ui

import "testing"

func TestListViewportMovePageAndRange(t *testing.T) {
	v := NewListViewport(100, 10, 3)
	v.Move(20)
	if v.Cursor != 20 {
		t.Fatalf("cursor = %d, want 20", v.Cursor)
	}
	if got, want := v.Range(), (Range{Start: 15, End: 25}); got != want {
		t.Fatalf("range = %+v, want %+v", got, want)
	}
	v.Page(1)
	if v.Cursor != 30 {
		t.Fatalf("cursor after page = %d, want 30", v.Cursor)
	}
	v.Move(1000)
	if v.Cursor != 99 {
		t.Fatalf("cursor after clamp = %d, want 99", v.Cursor)
	}
	v.SetTotal(0)
	if v.Cursor != 0 {
		t.Fatalf("cursor with empty list = %d, want 0", v.Cursor)
	}
}

func TestTabsCycleAndRender(t *testing.T) {
	tabs := NewTabs("One", "Two", "Three")
	tabs.Next()
	if tabs.Active != 1 {
		t.Fatalf("active = %d, want 1", tabs.Active)
	}
	tabs.Prev()
	if tabs.Active != 0 {
		t.Fatalf("active after prev = %d, want 0", tabs.Active)
	}
	got := tabs.Render(func(s ...string) string { return "[" + s[0] + "]" }, func(s ...string) string { return " " + s[0] + " " })
	want := "[One]   Two    Three "
	if got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
}

func TestKeyHintLines(t *testing.T) {
	got := KeyHintLines(80, func(s ...string) string { return "<" + s[0] + ">" },
		[]Hint{Key("j/k", "move")},
		[]Hint{Key("q", "quit")},
	)
	want := "<j/k> move\n<q> quit"
	if got != want {
		t.Fatalf("KeyHintLines = %q, want %q", got, want)
	}
}

func TestConfirmHandleKey(t *testing.T) {
	var c Confirm
	c.Start("Delete?")
	confirmed, handled := c.HandleKey("y")
	if !handled || !confirmed {
		t.Fatalf("confirm y = confirmed %v handled %v", confirmed, handled)
	}
	if c.Active {
		t.Fatal("confirm should be inactive after yes")
	}

	c.Start("Delete?")
	confirmed, handled = c.HandleKey("esc")
	if !handled || confirmed {
		t.Fatalf("confirm esc = confirmed %v handled %v", confirmed, handled)
	}
}

func TestDraftInputHandleKey(t *testing.T) {
	var d DraftInput
	d.Start("")
	for _, key := range []string{"a", "b", "backspace", "c"} {
		if _, _, handled := d.HandleKey(key); !handled {
			t.Fatalf("key %q not handled", key)
		}
	}
	if d.Value != "ac" {
		t.Fatalf("draft = %q, want ac", d.Value)
	}
	value, submit, handled := d.HandleKey("enter")
	if !handled || !submit || value != "ac" {
		t.Fatalf("enter = value %q submit %v handled %v", value, submit, handled)
	}
	if d.Active {
		t.Fatal("draft should be inactive after enter")
	}
}
