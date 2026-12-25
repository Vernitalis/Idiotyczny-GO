// Package interfaces demonstrates "accept interfaces, return structs"
// and the preference for small, consumer-defined interfaces.
//
// Source: Effective Go (https://go.dev/doc/effective_go#interfaces)
// Source: Go Proverbs, Rob Pike — "The bigger the interface, the weaker
// the abstraction." (https://go-proverbs.github.io/)
package interfaces

import "fmt"

// Storage is a FAT interface defined by the PRODUCER, bundling together
// everything the underlying implementation happens to support — even
// though most callers only ever need to read data back out.
type Storage interface {
	Get(key string) (string, bool)
	Set(key, value string)
	Delete(key string)
	Keys() []string
	Flush() error
	Backup(path string) error
}

// MemoryStorage is one concrete implementation of the fat interface.
type MemoryStorage struct {
	data map[string]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{data: make(map[string]string)}
}

func (m *MemoryStorage) Get(key string) (string, bool) { v, ok := m.data[key]; return v, ok }
func (m *MemoryStorage) Set(key, value string)         { m.data[key] = value }
func (m *MemoryStorage) Delete(key string)             { delete(m.data, key) }
func (m *MemoryStorage) Keys() []string {
	keys := make([]string, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	return keys
}
func (m *MemoryStorage) Flush() error             { return nil }
func (m *MemoryStorage) Backup(path string) error { return nil }

// PrintValueBad only needs to READ a single value, yet it is forced to
// depend on the entire fat Storage interface — including Delete, Flush
// and Backup it will never call. This makes it hard to test (every fake
// needs all six methods) and hard to reuse with anything that only
// supports reading.
func PrintValueBad(s Storage, key string) {
	if v, ok := s.Get(key); ok {
		fmt.Println(v)
	}
}
