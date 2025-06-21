package mapper

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractSymbols(t *testing.T) {
	goCode := `
package main

import "fmt"

func hello(name string) {
	fmt.Println("Hello, " + name)
}

type Greeter struct {
	Greeting string
}
`
	symbols, err := ExtractSymbols(".go", []byte(goCode))
	assert.NoError(t, err)
	assert.NotNil(t, symbols)

	assert.Len(t, symbols, 2)

	// Note: The order is not guaranteed, so we check for presence of symbols.
	expectedSymbols := map[string]string{
		"hello":   "function",
		"Greeter": "type",
	}

	for _, s := range symbols {
		expectedType, ok := expectedSymbols[s.Name]
		assert.True(t, ok, "Unexpected symbol found: %s", s.Name)
		assert.Equal(t, expectedType, s.Type)
		delete(expectedSymbols, s.Name)
	}

	assert.Empty(t, expectedSymbols, "Not all expected symbols were found")
} 