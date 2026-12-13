package main

import (
	"testing"
)

func TestNewDynamicArray(t *testing.T) {
	da := NewDynamicArray(10)
	if da.GetSize() != 0 {
		t.Errorf("Expected size 0, got %d", da.GetSize())
	}
	if da.GetCapacity() != 10 {
		t.Errorf("Expected capacity 10, got %d", da.GetCapacity())
	}
}

func TestPushback(t *testing.T) {
	da := NewDynamicArray(2)

	da.Pushback(1)
	da.Pushback(2)
	if da.GetSize() != 2 {
		t.Errorf("Expected size 2, got %d", da.GetSize())
	}

	// Trigger resize
	da.Pushback(3)
	if da.GetSize() != 3 {
		t.Errorf("Expected size 3, got %d", da.GetSize())
	}
	if da.GetCapacity() <= 2 {
		t.Errorf("Expected capacity to increase, got %d", da.GetCapacity())
	}
}

func TestGet(t *testing.T) {
	da := NewDynamicArray(5)
	da.Pushback(10)
	da.Pushback(20)

	val := da.Get(0)
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}

	val = da.Get(1)
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for out of bounds index 2, but did not panic")
		}
	}()
	da.Get(2)
}

func TestSet(t *testing.T) {
	da := NewDynamicArray(5)
	da.Pushback(10)
	da.Pushback(20)

	da.Set(0, 100)
	val := da.Get(0)
	if val != 100 {
		t.Errorf("Expected 100, got %d", val)
	}

	// Original Set allows setting anything within capacity,
	// but actually panics if index >= len(s).
	// We avoid calling it with index >= len here to prevent panic.
	da.Set(1, 500)
}

func TestPopback(t *testing.T) {
	da := NewDynamicArray(5)
	da.Pushback(10)
	da.Pushback(20)

	val := da.Popback()
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}

	// Popback SHOULD decrease size!
	if da.GetSize() != 1 {
		t.Errorf("Expected size 1, got %d", da.GetSize())
	}

	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for popping from empty array, but did not panic")
		}
	}()

	emptyDa := NewDynamicArray(5)
	emptyDa.Popback()
}

func TestNeet1(t *testing.T) {
	// ["Array", 5, "pushback", 1, "pushback", 2, "pushback", 3, "popback", "popback", "get", 0]
	da := NewDynamicArray(5)
	da.Pushback(1)
	da.Pushback(2)
	da.Pushback(3)

	got := da.Popback()
	if got != 3 {
		t.Errorf("Expected %d but got %d", 3, got)
	}

	got = da.Popback()
	if got != 2 {
		t.Errorf("Expected %d but got %d", 2, got)
	}

	got = da.Get(0)
	if got != 1 {
		t.Errorf("Expected %d but got %d", 1, got)
	}
}
