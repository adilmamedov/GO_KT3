package main

import (
	"fmt"
)

type KeyValueStore interface {
	Set(key string, value string) error
	Get(key string) (string, error)
	Delete(key string) error
}

type InMemoryStore struct {
	data map[string]string
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data: make(map[string]string),
	}
}

func (s *InMemoryStore) Set(key string, value string) error {
	s.data[key] = value
	return nil
}

func (s *InMemoryStore) Get(key string) (string, error) {
	value, exists := s.data[key]
	if !exists {
		return "", fmt.Errorf("ключ не найден: %s", key)
	}
	return value, nil
}

func (s *InMemoryStore) Delete(key string) error {
	_, exists := s.data[key]
	if !exists {
		return fmt.Errorf("ключ не найден: %s", key)
	}
	delete(s.data, key)
	return nil
}

func main() {
	store := NewInMemoryStore()

	var kvStore KeyValueStore = store

	kvStore.Set("name", "Alice")
	kvStore.Set("age", "30")

	name, _ := kvStore.Get("name")
	age, _ := kvStore.Get("age")
	fmt.Printf("Имя: %s, Возраст: %s\n", name, age)

	kvStore.Delete("name")

	_, err := kvStore.Get("name")
	if err != nil {
		fmt.Println("Ошибка:", err)
	}
}
