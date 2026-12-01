package tea

import (
	"reflect"
	"sync"
)

// Focusable represents a UI component that can receive and lose keyboard focus.
type Focusable interface {
	Focus()
	Blur()
	Focused() bool
}

// FocusManager coordinates keyboard focus traversal across an ordered list of Focusable items.
type FocusManager struct {
	mu    sync.RWMutex
	items []Focusable
	index int
}

// NewFocusManager creates a FocusManager initialized with optional Focusable items.
// If one or more non-nil items are provided, the first item is focused by default.
func NewFocusManager(items ...Focusable) *FocusManager {
	fm := &FocusManager{
		index: -1,
	}
	if len(items) > 0 {
		fm.SetItems(items...)
	}
	return fm
}

// Register appends one or more Focusable items to the manager.
// Nil items are ignored. If no item is currently focused, the first registered item receives focus.
func (fm *FocusManager) Register(items ...Focusable) {
	if fm == nil || len(items) == 0 {
		return
	}

	var toFocus Focusable
	var toBlur []Focusable

	fm.mu.Lock()
	for _, item := range items {
		if item == nil {
			continue
		}
		fm.items = append(fm.items, item)
		if fm.index == -1 {
			fm.index = len(fm.items) - 1
			toFocus = item
		} else {
			toBlur = append(toBlur, item)
		}
	}
	fm.mu.Unlock()

	for _, item := range toBlur {
		item.Blur()
	}
	if toFocus != nil {
		toFocus.Focus()
	}
}

// SetItems replaces the managed list of Focusable items while preserving focus
// on the currently focused item if it remains in the new list.
func (fm *FocusManager) SetItems(items ...Focusable) {
	if fm == nil {
		return
	}

	filtered := make([]Focusable, 0, len(items))
	for _, item := range items {
		if item != nil {
			filtered = append(filtered, item)
		}
	}

	fm.mu.Lock()
	var prevFocused Focusable
	if fm.index >= 0 && fm.index < len(fm.items) {
		prevFocused = fm.items[fm.index]
	}

	fm.items = filtered
	newIndex := -1
	if len(filtered) > 0 {
		newIndex = 0
		if prevFocused != nil {
			for i, item := range filtered {
				if sameFocusable(item, prevFocused) {
					newIndex = i
					break
				}
			}
		}
	}
	fm.index = newIndex

	var toFocus Focusable
	if newIndex >= 0 {
		toFocus = filtered[newIndex]
	}
	fm.mu.Unlock()

	if prevFocused != nil && (toFocus == nil || !sameFocusable(prevFocused, toFocus)) {
		prevFocused.Blur()
	}
	for i, item := range filtered {
		if i != newIndex {
			item.Blur()
		}
	}
	if toFocus != nil {
		toFocus.Focus()
	}
}

// Next advances focus to the next item, wrapping around to the first item.
func (fm *FocusManager) Next() Focusable {
	if fm == nil {
		return nil
	}

	fm.mu.Lock()
	n := len(fm.items)
	if n == 0 {
		fm.index = -1
		fm.mu.Unlock()
		return nil
	}
	var prev Focusable
	if fm.index >= 0 && fm.index < n {
		prev = fm.items[fm.index]
	}
	fm.index = (fm.index + 1) % n
	next := fm.items[fm.index]
	fm.mu.Unlock()

	if prev != nil && !sameFocusable(prev, next) {
		prev.Blur()
	}
	next.Focus()
	return next
}

// Prev moves focus to the previous item, wrapping around to the last item.
func (fm *FocusManager) Prev() Focusable {
	if fm == nil {
		return nil
	}

	fm.mu.Lock()
	n := len(fm.items)
	if n == 0 {
		fm.index = -1
		fm.mu.Unlock()
		return nil
	}
	var prev Focusable
	if fm.index >= 0 && fm.index < n {
		prev = fm.items[fm.index]
	}
	if fm.index <= 0 {
		fm.index = n - 1
	} else {
		fm.index--
	}
	target := fm.items[fm.index]
	fm.mu.Unlock()

	if prev != nil && !sameFocusable(prev, target) {
		prev.Blur()
	}
	target.Focus()
	return target
}

// FocusIndex moves focus directly to the item at index.
// Returns false if index is out of bounds.
func (fm *FocusManager) FocusIndex(index int) bool {
	if fm == nil {
		return false
	}

	fm.mu.Lock()
	if index < 0 || index >= len(fm.items) {
		fm.mu.Unlock()
		return false
	}
	var prev Focusable
	if fm.index >= 0 && fm.index < len(fm.items) && fm.index != index {
		prev = fm.items[fm.index]
	}
	fm.index = index
	target := fm.items[index]
	fm.mu.Unlock()

	if prev != nil && !sameFocusable(prev, target) {
		prev.Blur()
	}
	target.Focus()
	return true
}

// Focused returns the currently focused item, or nil if no item is focused.
func (fm *FocusManager) Focused() Focusable {
	if fm == nil {
		return nil
	}

	fm.mu.RLock()
	defer fm.mu.RUnlock()
	if fm.index < 0 || fm.index >= len(fm.items) {
		return nil
	}
	return fm.items[fm.index]
}

// Index returns the index of the currently focused item, or -1 if none.
func (fm *FocusManager) Index() int {
	if fm == nil {
		return -1
	}

	fm.mu.RLock()
	defer fm.mu.RUnlock()
	if fm.index < 0 || fm.index >= len(fm.items) {
		return -1
	}
	return fm.index
}

// Len returns the number of registered Focusable items.
func (fm *FocusManager) Len() int {
	if fm == nil {
		return 0
	}

	fm.mu.RLock()
	defer fm.mu.RUnlock()
	return len(fm.items)
}

func sameFocusable(a, b Focusable) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ta := reflect.TypeOf(a)
	tb := reflect.TypeOf(b)
	if ta != tb || !ta.Comparable() {
		return false
	}
	return a == b
}
