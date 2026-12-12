package wasmer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTrap(t *testing.T) {
	engine := NewEngine()
	store := NewStore(engine)
	message := "Hello"
	trap := NewTrap(store, message)

	assert.NotNil(t, trap)
	assert.Equal(t, message, trap.Message())
	assert.Nil(t, trap.Origin())
	assert.NotNil(t, trap.Trace())
	assert.Len(t, trap.Trace().frames, 0)
}

func TestV8TrapPrefix(t *testing.T) {
	for in, want := range map[string]string{
		"wasm-c-api trap: Uncaught RuntimeError: unreachable": "unreachable",
		"wasm-c-api trap: Uncaught Error: oops":               "oops",
		"wasm-c-api trap: divide by zero":                     "divide by zero",
		"unreachable":                                          "unreachable",
	} {
		assert.Equal(t, want, v8TrapPrefix.ReplaceAllString(in, ""))
	}
}
