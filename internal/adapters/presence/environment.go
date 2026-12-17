// Package presence adapts process environment names to a presence-only port.
package presence

import "os"

// Environment reports whether a named process environment variable is present
// and discards every value at the adapter boundary.
type Environment struct{}

// New constructs the process environment presence adapter.
func New() Environment {
	return Environment{}
}

// Has reports whether name exists in the process environment.
func (Environment) Has(name string) bool {
	_, present := os.LookupEnv(name)
	return present
}
