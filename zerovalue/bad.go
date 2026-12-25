// Package zerovalue demonstrates designing types so their zero value is
// already useful, instead of forcing every caller through a constructor.
//
// Source: Effective Go — "Allocation with new"
// (https://go.dev/doc/effective_go#allocation_new)
// Source: A Tour of Go — Zero values
// (https://go.dev/tour/basics/12)
package zerovalue

import "fmt"

// CounterBad requires construction through NewCounterBad before use:
// its zero value (an uninitialized, nil map) panics on first use
// instead of behaving sensibly.
type CounterBad struct {
	counts map[string]int
}

// NewCounterBad is the only safe way to obtain a usable CounterBad.
// Forgetting to call it is a trap: var c CounterBad; c.Inc("x") panics.
func NewCounterBad() *CounterBad {
	return &CounterBad{counts: make(map[string]int)}
}

func (c *CounterBad) Inc(key string) {
	c.counts[key]++ // panics with "assignment to entry in nil map" if
	// CounterBad was created with var/new instead of NewCounterBad.
}

func (c *CounterBad) String() string {
	return fmt.Sprintf("%v", c.counts)
}
