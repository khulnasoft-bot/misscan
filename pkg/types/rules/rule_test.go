package rules

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/khulnasoft-lab/misscan/pkg/scan"
)

func TestRegisteredRule(t *testing.T) {
	rule := scan.Rule{AVDID: "AVD-TEST-0001"}
	registered := &RegisteredRule{Rule: rule, Number: 7}

	assert.Equal(t, rule, registered.GetRule())
	assert.Equal(t, 7, registered.Number)

	registered.AddLink("https://example.com/docs")
	assert.Equal(t, []string{"https://example.com/docs"}, registered.Links)

	// subsequent links are prepended
	registered.AddLink("https://example.com/more")
	assert.Equal(t, []string{"https://example.com/more", "https://example.com/docs"}, registered.Links)
}
