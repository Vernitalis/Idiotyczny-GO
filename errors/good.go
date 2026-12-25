package errors

import (
	"encoding/json"
	"fmt"
	"os"
)

// ReadConfig reads and parses a config file the idiomatic way: errors are
// values, returned as the last result, and wrapped with context using
// fmt.Errorf + %w so callers can inspect the chain with errors.Is/errors.As.
func ReadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("reading config %s: %w", path, err)
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, fmt.Errorf("parsing config %s: %w", path, err)
	}

	return c, nil
}

// ErrInvalidPort is a sentinel error so callers can check the failure
// reason with errors.Is instead of parsing a panic message.
var ErrInvalidPort = fmt.Errorf("invalid port")

// ParsePort returns an error instead of panicking for an expected,
// recoverable failure condition (an out-of-range port number).
func ParsePort(port int) (int, error) {
	if port <= 0 || port > 65535 {
		return 0, fmt.Errorf("port %d: %w", port, ErrInvalidPort)
	}
	return port, nil
}
