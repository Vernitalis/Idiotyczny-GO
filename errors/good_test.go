package errors

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadConfig_OK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"name":"svc","port":8080}`), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	c, err := ReadConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Name != "svc" || c.Port != 8080 {
		t.Fatalf("got %+v, want {svc 8080}", c)
	}
}

func TestReadConfig_MissingFile(t *testing.T) {
	_, err := ReadConfig("/no/such/file.json")
	if err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
}

func TestReadConfig_BadJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`not json`), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := ReadConfig(path)
	if err == nil {
		t.Fatal("expected an error for invalid JSON, got nil")
	}
}

func TestParsePort_Valid(t *testing.T) {
	got, err := ParsePort(8080)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 8080 {
		t.Fatalf("got %d, want 8080", got)
	}
}

func TestParsePort_Invalid(t *testing.T) {
	_, err := ParsePort(-1)
	if !errors.Is(err, ErrInvalidPort) {
		t.Fatalf("got %v, want wrapped ErrInvalidPort", err)
	}
}
