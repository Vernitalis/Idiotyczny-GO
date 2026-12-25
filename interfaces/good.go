package interfaces

import "fmt"

// Getter is a small interface defined by the CONSUMER, describing only
// the one capability PrintValue actually needs. Any type with a Get
// method satisfies it implicitly — including MemoryStorage above,
// without either type knowing about the other.
type Getter interface {
	Get(key string) (string, bool)
}

// PrintValue depends on the smallest possible interface. It's trivial
// to test with a minimal fake, and it works with any type that can
// look up a value by key — not just a full Storage implementation.
func PrintValue(g Getter, key string) {
	if v, ok := g.Get(key); ok {
		fmt.Println(v)
	}
}

// NewMemoryGetter returns a concrete *MemoryStorage (a struct), not an
// interface: "accept interfaces, return structs" lets the caller decide
// which narrow interface it needs, while still getting the full
// concrete API if it wants it.
func NewMemoryGetter() *MemoryStorage {
	return NewMemoryStorage()
}
