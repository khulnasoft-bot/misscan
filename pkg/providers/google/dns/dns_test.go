package dns

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestManagedZoneIsPrivate(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	cases := []struct {
		visibility string
		want       bool
	}{
		{"private", true},
		{"PRIVATE", true}, // IgnoreCase option
		{"Private", true},
		{"public", false},
		{"", false},
	}
	for _, tc := range cases {
		z := ManagedZone{Visibility: misscanTypes.String(tc.visibility, meta)}
		assert.Equal(t, tc.want, z.IsPrivate(), "visibility %q", tc.visibility)
	}
}
