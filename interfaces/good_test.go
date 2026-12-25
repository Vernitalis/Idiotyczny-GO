package interfaces

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

// fakeGetter satisfies the small Getter interface with a single field —
// no need to implement Set, Delete, Keys, Flush or Backup just to test
// PrintValue.
type fakeGetter struct {
	values map[string]string
}

func (f fakeGetter) Get(key string) (string, bool) {
	v, ok := f.values[key]
	return v, ok
}

func TestPrintValue_Found(t *testing.T) {
	g := fakeGetter{values: map[string]string{"name": "svc"}}

	out := captureStdout(t, func() {
		PrintValue(g, "name")
	})

	if out != "svc\n" {
		t.Fatalf("got %q, want %q", out, "svc\n")
	}
}

func TestPrintValue_NotFound(t *testing.T) {
	g := fakeGetter{values: map[string]string{}}

	out := captureStdout(t, func() {
		PrintValue(g, "missing")
	})

	if out != "" {
		t.Fatalf("got %q, want empty output", out)
	}
}

func TestMemoryStorage_SatisfiesGetter(t *testing.T) {
	var _ Getter = NewMemoryGetter() // compile-time check

	m := NewMemoryGetter()
	m.Set("key", "value")

	got, ok := m.Get("key")
	if !ok || got != "value" {
		t.Fatalf("got (%q, %v), want (%q, true)", got, ok, "value")
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("read: %v", err)
	}
	return fmt.Sprint(buf.String())
}
