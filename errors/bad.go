// Package errors demonstrates idiomatic vs non-idiomatic error handling in Go.
//
// Source: Effective Go (https://go.dev/doc/effective_go#errors)
// Source: Go Code Review Comments — Handle Errors
// (https://go.dev/wiki/CodeReviewComments#handle-errors)
package errors

import (
	"encoding/json"
	"os"
)

// Config holds application configuration.
type Config struct {
	Name string `json:"name"`
	Port int    `json:"port"`
}

// ReadConfigBad reads and parses a config file the NON-idiomatic way:
// it swallows errors with "_" and has no way to signal failure to the
// caller. If the file is missing or malformed, the caller silently gets
// a zero-value Config and has no idea anything went wrong.
func ReadConfigBad(path string) Config {
	data, _ := os.ReadFile(path)

	var c Config
	_ = json.Unmarshal(data, &c)

	return c
}

// ParsePortBad "handles" an invalid port by panicking — using panic for
// normal, expected error conditions instead of returning an error value.
// See: https://go.dev/doc/effective_go#errors ("Don't panic")
func ParsePortBad(port int) int {
	if port <= 0 || port > 65535 {
		panic("invalid port")
	}
	return port
}
