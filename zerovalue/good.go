package zerovalue

import "fmt"

// Counter's zero value is ready to use immediately — "var c Counter" is
// enough, exactly like sync.Mutex or bytes.Buffer in the standard
// library. The map is created lazily, on first use, inside Inc.
type Counter struct {
	counts map[string]int
}

func (c *Counter) Inc(key string) {
	if c.counts == nil {
		c.counts = make(map[string]int)
	}
	c.counts[key]++
}

func (c *Counter) Get(key string) int {
	return c.counts[key] // reading a nil map is always safe in Go,
	// returning the zero value (0) — no special-casing needed.
}

func (c *Counter) String() string {
	return fmt.Sprintf("%v", c.counts)
}
