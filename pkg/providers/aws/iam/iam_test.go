package iam

import (
	"testing"
	"time"

	"github.com/liamg/iamgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestIsWildcardAllowed(t *testing.T) {
	// the allow-list is generated and currently empty, so every action is denied
	allowed, action := IsWildcardAllowed("s3:*", "iam:PassRole")
	assert.False(t, allowed)
	assert.Equal(t, "s3:*", action)

	allowed, action = IsWildcardAllowed()
	assert.True(t, allowed)
	assert.Empty(t, action)
}

func TestUserHasLoggedIn(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	// resolvable, non-zero timestamp => logged in
	u := &User{LastAccess: misscanTypes.Time(time.Now(), meta)}
	assert.True(t, u.HasLoggedIn())

	// zero time value => IsNever => not logged in
	u = &User{}
	assert.False(t, u.HasLoggedIn())

	// unresolvable metadata => not logged in
	u = &User{LastAccess: misscanTypes.TimeUnresolvable(meta)}
	assert.False(t, u.HasLoggedIn())
}

func TestDocumentToRego(t *testing.T) {
	meta := misscanTypes.NewMetadata(
		misscanTypes.NewRange("policy.json", 10, 20, "", nil), "aws.iam.policy.doc")

	doc := Document{Metadata: meta, Parsed: iamgo.Document{}}
	out := doc.ToRego()
	m, ok := out.(map[string]interface{})
	require.True(t, ok)

	assert.Equal(t, "policy.json", m["filepath"])
	assert.Equal(t, 10, m["startline"])
	assert.Equal(t, 20, m["endline"])
	assert.True(t, m["managed"].(bool))
	assert.Contains(t, m, "value")
	assert.Equal(t, "aws.iam.policy.doc", m["resource"])
	assert.NotContains(t, m, "parent")

	// with parent metadata the parent is embedded
	childMeta := meta.WithParent(meta)
	doc.Metadata = childMeta
	out = doc.ToRego().(map[string]interface{})
	assert.Contains(t, out, "parent")
}

func TestDocumentMetadataFromIamGo(t *testing.T) {
	meta := misscanTypes.NewMetadata(
		misscanTypes.NewRange("policy.json", 100, 200, "", nil), "ref")

	// HasRefs short-circuits and returns metadata unchanged
	d := Document{Metadata: meta, HasRefs: true}
	assert.Equal(t, meta, d.MetadataFromIamGo(iamgo.Range{StartLine: 1, EndLine: 2}))

	// offsets are added to the base start line
	d = Document{Metadata: meta}
	result := d.MetadataFromIamGo(iamgo.Range{StartLine: 5, EndLine: 9})
	assert.Equal(t, 105, result.Range().GetStartLine())
	assert.Equal(t, 109, result.Range().GetEndLine())
	assert.NotNil(t, result.Parent())

	// IsOffset treats ranges as absolute (start=0)
	d = Document{Metadata: meta, IsOffset: true}
	result = d.MetadataFromIamGo(iamgo.Range{StartLine: 5, EndLine: 9})
	assert.Equal(t, 5, result.Range().GetStartLine())
	assert.Equal(t, 9, result.Range().GetEndLine())

	// multiple ranges chain parents
	d = Document{Metadata: meta}
	result = d.MetadataFromIamGo(
		iamgo.Range{StartLine: 1, EndLine: 2},
		iamgo.Range{StartLine: 3, EndLine: 4},
	)
	assert.Equal(t, 103, result.Range().GetStartLine())
}
