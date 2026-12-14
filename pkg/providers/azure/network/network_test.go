package network

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPortRangeIncludes(t *testing.T) {
	r := PortRange{Start: 8000, End: 8080}

	assert.False(t, r.Includes(7999))
	assert.True(t, r.Includes(8000)) // lower bound inclusive
	assert.True(t, r.Includes(8040)) // interior
	assert.True(t, r.Includes(8080)) // upper bound inclusive
	assert.False(t, r.Includes(8081))

	// single-port range
	single := PortRange{Start: 443, End: 443}
	assert.True(t, single.Includes(443))
	assert.False(t, single.Includes(444))
}
