package severity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/khulnasoft-lab/misscan/pkg/severity"
)

func TestStringToSeverity(t *testing.T) {
	tests := []struct {
		input    string
		expected severity.Severity
	}{
		{"CRITICAL", severity.Critical},
		{"critical", severity.Critical},
		{"High", severity.High},
		{"MEDIUM", severity.Medium},
		{"low", severity.Low},
		{"ERROR", severity.High},
		{"error", severity.High},
		{"WARNING", severity.Medium},
		{"INFO", severity.Low},
		{"", severity.None},
		{"unknown", severity.None},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, severity.StringToSeverity(tt.input))
		})
	}
}

func TestIsValid(t *testing.T) {
	for _, s := range severity.ValidSeverity {
		sev := s
		assert.True(t, sev.IsValid(), "%s should be valid", s)
	}

	invalid := severity.None
	assert.False(t, invalid.IsValid())

	bogus := severity.Severity("BOGUS")
	assert.False(t, bogus.IsValid())
}

func TestValid(t *testing.T) {
	var s severity.Severity
	assert.Equal(t, severity.ValidSeverity, s.Valid())
}
