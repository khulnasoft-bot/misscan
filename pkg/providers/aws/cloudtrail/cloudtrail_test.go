package cloudtrail

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestMultiRegionTrails(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	c := CloudTrail{Trails: []Trail{
		{Name: misscanTypes.String("multi", meta), IsMultiRegion: misscanTypes.Bool(true, meta)},
		{Name: misscanTypes.String("single", meta), IsMultiRegion: misscanTypes.Bool(false, meta)},
		{Name: misscanTypes.String("multi2", meta), IsMultiRegion: misscanTypes.Bool(true, meta)},
	}}

	multi := c.MultiRegionTrails()
	assert.Len(t, multi, 2)
	assert.Equal(t, "multi", multi[0].Name.Value())
	assert.Equal(t, "multi2", multi[1].Name.Value())

	assert.Empty(t, CloudTrail{}.MultiRegionTrails())
}
