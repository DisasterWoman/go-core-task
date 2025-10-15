package main

import "fmt"

type StringIntMap struct {
	data map[string]int
}

func NewStringIntMap() *StringIntMap {
	return &StringIntMap{
		data: make(map[string]int),
	}
}

func (m *StringIntMap) Add(key string, value int) {
	m.data[key] = value
}

func (m *StringIntMap) Remove(key string) {
	delete(m.data, key)
}

func (m *StringIntMap) Copy() map[string]int {
	copied := make(map[string]int, len(m.data))
	for k, v := range m.data {
		copied[k] = v
	}
	return copied
}

func (m *StringIntMap) Exists(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *StringIntMap) Get(key string) (int, bool) {
	value, exists := m.data[key]
	return value, exists
}

func (m *StringIntMap) String() string {
	return fmt.Sprintf("%v", m.data)
}

func main() {
	m := NewStringIntMap()
	
	m.Add("apple", 5)
	m.Add("banana", 3)
	m.Add("cherry", 8)
	
	fmt.Println("Initial map:", m.String())
	
	if exists := m.Exists("banana"); exists {
		fmt.Println("Key 'banana' exists")
	}
	
	if value, exists := m.Get("apple"); exists {
		fmt.Printf("Value for 'apple': %d\n", value)
	}
	
	copyMap := m.Copy()
	fmt.Println("Copy of the map:", copyMap)
	
	m.Remove("banana")
	fmt.Println("After removing 'banana':", m.String())
	
	if value, exists := m.Get("nonexistent"); !exists {
		fmt.Printf("Key 'nonexistent' not found, value: %d\n", value)
	}
}