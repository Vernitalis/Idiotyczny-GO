package zerovalue

import "testing"

func TestCounter_ZeroValueUsable(t *testing.T) {
	var c Counter // no constructor needed

	c.Inc("a")
	c.Inc("a")
	c.Inc("b")

	if got := c.Get("a"); got != 2 {
		t.Errorf("Get(a) = %d, want 2", got)
	}
	if got := c.Get("b"); got != 1 {
		t.Errorf("Get(b) = %d, want 1", got)
	}
	if got := c.Get("missing"); got != 0 {
		t.Errorf("Get(missing) = %d, want 0", got)
	}
}

func TestCounterBad_PanicsOnZeroValue(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected a panic when using CounterBad's zero value, got none")
		}
	}()

	var c CounterBad // NOT constructed via NewCounterBad
	c.Inc("a")       // should panic: assignment to entry in nil map
}

func TestNewCounterBad_WorksWhenConstructed(t *testing.T) {
	c := NewCounterBad()
	c.Inc("a")
	if c.counts["a"] != 1 {
		t.Errorf("counts[a] = %d, want 1", c.counts["a"])
	}
}
