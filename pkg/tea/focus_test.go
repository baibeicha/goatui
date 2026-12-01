package tea

import "testing"

type mockFocusable struct {
	id      string
	focused bool
}

func (m *mockFocusable) Focus()        { m.focused = true }
func (m *mockFocusable) Blur()         { m.focused = false }
func (m *mockFocusable) Focused() bool { return m.focused }

func TestFocusManager(t *testing.T) {
	// Empty manager
	fm := NewFocusManager()
	if fm.Focused() != nil {
		t.Fatalf("expected nil Focused() on empty manager, got %v", fm.Focused())
	}
	if fm.Index() != -1 {
		t.Fatalf("expected Index() == -1 on empty manager, got %d", fm.Index())
	}
	if fm.Next() != nil || fm.Prev() != nil {
		t.Fatal("expected Next/Prev to return nil on empty manager")
	}
	if fm.FocusIndex(0) {
		t.Fatal("expected FocusIndex(0) to return false on empty manager")
	}

	a := &mockFocusable{id: "a"}
	b := &mockFocusable{id: "b", focused: true} // pre-focused should be blurred when registered second
	c := &mockFocusable{id: "c"}

	// Register ignores nil and focuses first item
	fm.Register(nil, a, b, nil, c)
	if fm.Len() != 3 {
		t.Fatalf("expected Len() == 3, got %d", fm.Len())
	}
	if fm.Focused() != a || !a.Focused() || b.Focused() || c.Focused() {
		t.Fatalf("expected only a to be focused after Register, got a=%v b=%v c=%v", a.Focused(), b.Focused(), c.Focused())
	}

	// Next wraps around
	if got := fm.Next(); got != b || !b.Focused() || a.Focused() {
		t.Fatalf("expected Next() -> b, got %v", got)
	}
	if got := fm.Next(); got != c || !c.Focused() || b.Focused() {
		t.Fatalf("expected Next() -> c, got %v", got)
	}
	if got := fm.Next(); got != a || !a.Focused() || c.Focused() {
		t.Fatalf("expected Next() wrap -> a, got %v", got)
	}

	// Prev wraps around
	if got := fm.Prev(); got != c || !c.Focused() || a.Focused() {
		t.Fatalf("expected Prev() wrap -> c, got %v", got)
	}
	if got := fm.Prev(); got != b || !b.Focused() || c.Focused() {
		t.Fatalf("expected Prev() -> b, got %v", got)
	}

	// FocusIndex bounds & direct focus
	if fm.FocusIndex(-1) || fm.FocusIndex(3) {
		t.Fatal("expected out-of-bounds FocusIndex to return false")
	}
	if !fm.FocusIndex(2) || fm.Focused() != c || !c.Focused() || b.Focused() {
		t.Fatal("expected FocusIndex(2) to focus c")
	}

	// SetItems preserves focus on c if still present
	d := &mockFocusable{id: "d"}
	fm.SetItems(a, d, c)
	if fm.Index() != 2 || fm.Focused() != c || !c.Focused() || a.Focused() || d.Focused() {
		t.Fatalf("expected SetItems to preserve focus on c at index 2, got idx=%d focused=%v", fm.Index(), fm.Focused())
	}

	// SetItems falls back to first item if previously focused item is removed
	fm.SetItems(a, d)
	if fm.Index() != 0 || fm.Focused() != a || !a.Focused() || c.Focused() || d.Focused() {
		t.Fatalf("expected SetItems to blur removed c and focus a, got idx=%d c=%v a=%v", fm.Index(), c.Focused(), a.Focused())
	}

	// SetItems empty clears focus and blurs previous
	fm.SetItems()
	if fm.Focused() != nil || fm.Index() != -1 || a.Focused() {
		t.Fatalf("expected empty SetItems to clear focus and blur a")
	}

	// NewFocusManager with initial items
	fm2 := NewFocusManager(a, b)
	if fm2.Focused() != a || !a.Focused() || b.Focused() {
		t.Fatal("expected NewFocusManager(a, b) to focus first item a")
	}
}
