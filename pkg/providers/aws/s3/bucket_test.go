package s3

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestBucketHasPublicExposureACL(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	cases := []struct {
		name     string
		acl      string
		pab      *PublicAccessBlock
		expected bool
	}{
		{name: "private acl", acl: "private", expected: false},
		{name: "authenticated-read is public", acl: "authenticated-read", expected: true},
		{name: "website acl is public", acl: "website", expected: true},
		{
			name: "public acl blocked by managed public access block",
			acl:  "public-read",
			pab: &PublicAccessBlock{
				Metadata:         meta,
				IgnorePublicACLs: misscanTypes.Bool(true, meta),
				BlockPublicACLs:  misscanTypes.Bool(true, meta),
			},
			expected: false,
		},
		{
			name: "public acl with unmanaged access block still exposed",
			acl:  "public-read",
			pab: &PublicAccessBlock{
				Metadata:         misscanTypes.NewUnmanagedMetadata(),
				IgnorePublicACLs: misscanTypes.Bool(true, meta),
				BlockPublicACLs:  misscanTypes.Bool(true, meta),
			},
			expected: true,
		},
		{
			// exposure is only reported when BOTH flags are false-valued;
			// either flag being true counts as blocking the public ACL
			name: "public acl with partially enabled access block is not exposed",
			acl:  "public-read-write",
			pab: &PublicAccessBlock{
				Metadata:         meta,
				IgnorePublicACLs: misscanTypes.Bool(false, meta),
				BlockPublicACLs:  misscanTypes.Bool(true, meta),
			},
			expected: false,
		},
		{
			name: "public acl with managed but ineffective access block still exposed",
			acl:  "public-read-write",
			pab: &PublicAccessBlock{
				Metadata:         meta,
				IgnorePublicACLs: misscanTypes.Bool(false, meta),
				BlockPublicACLs:  misscanTypes.Bool(false, meta),
			},
			expected: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := &Bucket{
				ACL:               misscanTypes.String(tc.acl, meta),
				PublicAccessBlock: tc.pab,
			}
			assert.Equal(t, tc.expected, b.HasPublicExposureACL())
		})
	}
}

func TestNewPublicAccessBlock(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	pab := NewPublicAccessBlock(meta)

	assert.Equal(t, meta, pab.Metadata)
	// all flags default to false
	assert.True(t, pab.BlockPublicACLs.IsFalse())
	assert.True(t, pab.BlockPublicPolicy.IsFalse())
	assert.True(t, pab.IgnorePublicACLs.IsFalse())
	assert.True(t, pab.RestrictPublicBuckets.IsFalse())
}
