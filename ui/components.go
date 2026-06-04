package ui

import "strings"

// ListViewport tracks cursor movement and the visible range for a scrolling list.
type ListViewport struct {
	Cursor     int
	Total      int
	MaxVisible int
	MinVisible int
}

func NewListViewport(total, maxVisible, minVisible int) ListViewport {
	v := ListViewport{Total: total, MaxVisible: maxVisible, MinVisible: minVisible}
	v.Clamp()
	return v
}

func (v *ListViewport) SetTotal(total int) {
	v.Total = total
	v.Clamp()
}

func (v *ListViewport) Move(delta int) {
	v.Cursor += delta
	v.Clamp()
}

func (v *ListViewport) Page(deltaPages int) {
	step := v.MaxVisible
	if step < 1 {
		step = v.MinVisible
	}
	if step < 1 {
		step = 1
	}
	v.Move(deltaPages * step)
}

func (v *ListViewport) Clamp() {
	if v.Total <= 0 {
		v.Cursor = 0
		return
	}
	if v.Cursor < 0 {
		v.Cursor = 0
	}
	if v.Cursor >= v.Total {
		v.Cursor = v.Total - 1
	}
}

func (v ListViewport) Range() Range {
	return CenteredRange(v.Cursor, v.Total, v.MaxVisible, v.MinVisible)
}

// Tabs tracks an active item in a fixed label list.
type Tabs struct {
	Labels []string
	Active int
}

func NewTabs(labels ...string) Tabs {
	t := Tabs{Labels: append([]string(nil), labels...)}
	t.Clamp()
	return t
}

func (t *Tabs) Clamp() {
	if len(t.Labels) == 0 {
		t.Active = 0
		return
	}
	if t.Active < 0 {
		t.Active = 0
	}
	if t.Active >= len(t.Labels) {
		t.Active = len(t.Labels) - 1
	}
}

func (t *Tabs) Next() {
	if len(t.Labels) == 0 {
		t.Active = 0
		return
	}
	t.Active = (t.Active + 1) % len(t.Labels)
}

func (t *Tabs) Prev() {
	if len(t.Labels) == 0 {
		t.Active = 0
		return
	}
	t.Active = (t.Active + len(t.Labels) - 1) % len(t.Labels)
}

func (t Tabs) Render(renderActive, renderInactive func(...string) string) string {
	parts := make([]string, 0, len(t.Labels))
	for i, label := range t.Labels {
		if i == t.Active {
			parts = append(parts, renderActive(label))
		} else {
			parts = append(parts, renderInactive(label))
		}
	}
	return strings.Join(parts, "  ")
}

// KeyHintLines renders grouped keybinding hints, one group per line.
func KeyHintLines(width int, renderKey func(...string) string, groups ...[]Hint) string {
	lines := make([]string, 0, len(groups))
	for _, group := range groups {
		line := KeyHints(width, renderKey, group...)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

// Confirm tracks a yes/no prompt.
type Confirm struct {
	Active bool
	Prompt string
}

func (c *Confirm) Start(prompt string) {
	c.Active = true
	c.Prompt = prompt
}

func (c *Confirm) Cancel() {
	c.Active = false
	c.Prompt = ""
}

func (c *Confirm) HandleKey(key string) (confirmed bool, handled bool) {
	if !c.Active {
		return false, false
	}
	switch key {
	case "y", "Y":
		c.Cancel()
		return true, true
	case "n", "N", "esc", "ctrl+c":
		c.Cancel()
		return false, true
	default:
		return false, false
	}
}

// DraftInput tracks simple modal text-entry state for names and short values.
type DraftInput struct {
	Active bool
	Value  string
}

func (d *DraftInput) Start(value string) {
	d.Active = true
	d.Value = value
}

func (d *DraftInput) Cancel() {
	d.Active = false
	d.Value = ""
}

func (d *DraftInput) HandleKey(key string) (submitted string, submit bool, handled bool) {
	if !d.Active {
		return "", false, false
	}
	switch key {
	case "esc", "ctrl+c":
		d.Cancel()
		return "", false, true
	case "enter":
		value := strings.TrimSpace(d.Value)
		d.Cancel()
		return value, true, true
	case "backspace", "ctrl+h":
		if len(d.Value) > 0 {
			d.Value = d.Value[:len(d.Value)-1]
		}
		return "", false, true
	case "ctrl+u":
		d.Value = ""
		return "", false, true
	default:
		if len(key) == 1 && key >= " " && key != "\x7f" {
			d.Value += key
			return "", false, true
		}
		return "", false, false
	}
}
