package main

import (
	"reflect"
	"testing"
)

func TestAdd(t *testing.T) {
	m := NewStringIntMap()
	m.Add("test", 42)

	if !m.Exists("test") {
		t.Error("Expected key 'test' to be added to the map")
	}

	value, exists := m.Get("test")
	if !exists || value != 42 {
		t.Errorf("Expected value 42 for key 'test', got: %d", value)
	}
}

func TestRemove(t *testing.T) {
	m := NewStringIntMap()
	m.Add("test", 42)
	m.Remove("test")

	if m.Exists("test") {
		t.Error("Expected key 'test' to be removed from the map")
	}
}

func TestCopy(t *testing.T) {
	m := NewStringIntMap()
	m.Add("one", 1)
	m.Add("two", 2)

	copied := m.Copy()

	expected := map[string]int{"one": 1, "two": 2}
	if !reflect.DeepEqual(copied, expected) {
		t.Errorf("Map copy does not match the original. Expected %v, got %v", expected, copied)
	}

	copied["one"] = 100
	value, _ := m.Get("one")
	if value != 1 {
		t.Error("Changes in the copy should not affect the original map")
	}
}

func TestExists(t *testing.T) {
	m := NewStringIntMap()
	m.Add("test", 42)

	if !m.Exists("test") {
		t.Error("Expected key 'test' to exist in the map")
	}

	if m.Exists("nonexistent") {
		t.Error("Expected key 'nonexistent' to not exist in the map")
	}
}

func TestGet(t *testing.T) {
	m := NewStringIntMap()
	m.Add("test", 42)

	value, exists := m.Get("test")
	if !exists || value != 42 {
		t.Errorf("Expected value 42 for key 'test', got: %d", value)
	}

	value, exists = m.Get("nonexistent")
	if exists {
		t.Error("Expected key 'nonexistent' to not exist in the map")
	}
	if value != 0 {
		t.Errorf("Expected zero value for non-existing key, got: %d", value)
	}
}

func TestEmptyMap(t *testing.T) {
	m := NewStringIntMap()

	if m.Exists("any") {
		t.Error("Empty map should not contain any keys")
	}

	if len(m.Copy()) != 0 {
		t.Error("Copy of empty map should be empty")
	}
}

func TestOverwriteValue(t *testing.T) {
	m := NewStringIntMap()
	m.Add("key", 1)
	m.Add("key", 2) 

	value, exists := m.Get("key")
	if !exists || value != 2 {
		t.Errorf("Expected value 2 after overwrite, got: %d", value)
	}
}