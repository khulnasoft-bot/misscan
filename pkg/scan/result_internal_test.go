package scan

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRawToString(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{"nil", nil, ""},
		{"int", 42, "42"},
		{"negative int", -7, "-7"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"float", 1.5, "1.500000"},
		{"string", "hello", `"hello"`},
		{"string with quote", `a"b`, `"a\"b"`},
		{"empty string slice", []string{}, "[]"},
		{"string slice", []string{"a", "b"}, `["a", "b"]`},
		{"int slice", []int{1, 2}, "[1, 2]"},
		{"float slice", []float64{1.5}, "[1.500000]"},
		{"bool slice", []bool{true, false}, "[true, false]"},
		{"unsupported type", struct{}{}, "?"},
		{"map", map[string]int{"a": 1}, "?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, rawToString(tt.input))
		})
	}
}
