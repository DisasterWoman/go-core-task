package main

import (
	"testing"
)

func TestGetType(t *testing.T) {
	if getType(42) != "int" {
		t.Errorf("Expected type 'int', got '%s'", getType(42))
	}
}

func TestConvertToString(t *testing.T) {
	if convertToString(42) != "42" {
		t.Errorf("Expected '42', got '%s'", convertToString(42))
	}
}

func TestCombineToString(t *testing.T) {
	result := combineToString(42, "hello")
	expected := "42 hello"
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestStringToRunes(t *testing.T) {
	runes := stringToRunes("test")
	if len(runes) != 4 {
		t.Errorf("Expected 4 runes, got %d", len(runes))
	}
}

func TestHashWithSalt(t *testing.T) {
	runes := []rune("test")
	hash := hashWithSalt(runes, "salt")
	
	if len(hash) != 64 { 
		t.Errorf("Expected hash length 64, got %d", len(hash))
	}
	
	hash2 := hashWithSalt(runes, "salt")
	if hash != hash2 {
		t.Error("Same input should produce same hash")
	}
}

func TestCombineToString_Empty(t *testing.T) {
	result := combineToString()
	if result != "" {
		t.Errorf("Expected empty string, got '%s'", result)
	}
}

func TestCombineToString_Single(t *testing.T) {
	result := combineToString(42)
	if result != "42" {
		t.Errorf("Expected '42', got '%s'", result)
	}
}