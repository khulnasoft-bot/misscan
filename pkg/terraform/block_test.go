package terraform

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// parseFirstBlock parses src and returns the first top-level block.
func parseFirstBlock(t *testing.T, src string) *Block {
	t.Helper()
	f, diags := hclsyntax.ParseConfig([]byte(src), "test.tf", hcl.Pos{Line: 1, Column: 1})
	require.False(t, diags.HasErrors(), diags.Error())
	body, ok := f.Body.(*hclsyntax.Body)
	require.True(t, ok)
	require.NotEmpty(t, body.Blocks)
	return NewBlock(body.Blocks[0].AsHCLBlock(), nil, nil, nil, "", nil)
}

func TestBlockAccessors(t *testing.T) {
	b := parseFirstBlock(t, `resource "aws_s3_bucket" "mybucket" { bucket = "mybucket" }`)

	assert.NotEmpty(t, b.ID())
	assert.Equal(t, "resource", b.Type())
	assert.Equal(t, []string{"aws_s3_bucket", "mybucket"}, b.Labels())
	assert.Equal(t, "aws_s3_bucket", b.TypeLabel())
	assert.Equal(t, "mybucket", b.NameLabel())
	assert.Equal(t, "aws_s3_bucket.mybucket", b.Label())
	assert.Equal(t, "aws_s3_bucket.mybucket", b.LocalName())
	assert.Equal(t, "aws_s3_bucket.mybucket", b.FullName())
	assert.Equal(t, "aws_s3_bucket.mybucket", b.ModuleName())
	assert.Contains(t, b.UniqueName(), "aws_s3_bucket.mybucket")
	assert.False(t, b.InModule())
	assert.True(t, b.IsResourceType("aws_s3_bucket"))
	assert.False(t, b.IsResourceType("aws_instance"))
	assert.NotNil(t, b.GetMetadata())
	assert.Nil(t, b.GetRawValue())
	assert.NotNil(t, b.Context())
	assert.True(t, b.IsNotNil())
	assert.False(t, b.IsNil())
}

func TestBlockNilReceiver(t *testing.T) {
	var b *Block
	assert.True(t, b.IsNil())
	assert.False(t, b.IsNotNil())
	assert.True(t, b.MissingChild("anything"))
	assert.True(t, b.MissingNestedChild("a.b"))
	assert.False(t, b.InModule())
	assert.Nil(t, b.GetBlock("x"))
	assert.Nil(t, b.AllBlocks())
	assert.Nil(t, b.GetBlocks("x"))
	assert.Nil(t, b.GetAttribute("x"))
	assert.Nil(t, b.GetAttributes())
	assert.False(t, b.HasChild("x"))
	assert.True(t, b.IsEmpty()) // nil AllBlocks + nil GetAttributes count as empty
}

func TestBlockChildren(t *testing.T) {
	b := parseFirstBlock(t, `
resource "aws_s3_bucket" "b" {
  versioning { enabled = true }
  versioning { enabled = false }
  logging { }
  bucket = "b"
}
`)

	// GetBlock returns the first match
	first := b.GetBlock("versioning")
	require.NotNil(t, first)
	assert.Equal(t, "versioning", first.Type())

	// GetBlocks returns all matches
	assert.Len(t, b.GetBlocks("versioning"), 2)
	assert.Len(t, b.GetBlocks("logging"), 1)
	assert.Empty(t, b.GetBlocks("missing"))

	assert.Len(t, b.AllBlocks(), 3)
	assert.Equal(t, first, b.GetFirstMatchingBlock("missing", "versioning"))
	assert.Nil(t, b.GetFirstMatchingBlock("missing"))
}

func TestBlockAttributes(t *testing.T) {
	b := parseFirstBlock(t, "resource \"aws_s3_bucket\" \"b\" {\n  bucket = \"b\"\n  acl = \"private\"\n}")

	assert.Len(t, b.GetAttributes(), 2)
	attrs := b.Attributes()
	assert.Len(t, attrs, 2)
	assert.Equal(t, "b", attrs["bucket"].Value().AsString())
	assert.Equal(t, "private", attrs["acl"].Value().AsString())
}

func TestBlockNestedAttribute(t *testing.T) {
	b := parseFirstBlock(t, `
resource "aws_s3_bucket" "b" {
  versioning { enabled = true }
  bucket = "b"
}
`)

	attr, parent := b.GetNestedAttribute("versioning.enabled")
	require.NotNil(t, attr)
	assert.True(t, attr.IsTrue())
	assert.Equal(t, "versioning", parent.Type())

	attr, parent = b.GetNestedAttribute("bucket")
	require.NotNil(t, attr)
	assert.Equal(t, b, parent)

	// missing intermediate block returns nil attr + the deepest resolved block
	attr, parent = b.GetNestedAttribute("missing.enabled")
	assert.Nil(t, attr)
	assert.Equal(t, b, parent)

	// missing attribute on existing block
	attr, _ = b.GetNestedAttribute("versioning.missing")
	assert.Nil(t, attr)
}

func TestBlockChildChecks(t *testing.T) {
	b := parseFirstBlock(t, "resource \"aws_s3_bucket\" \"b\" {\n  bucket = \"b\"\n  versioning { }\n}")

	assert.True(t, b.HasChild("bucket"))     // attribute
	assert.True(t, b.HasChild("versioning")) // block
	assert.False(t, b.HasChild("missing"))
	assert.False(t, b.MissingChild("bucket"))
	assert.True(t, b.MissingChild("missing"))

	assert.False(t, b.MissingNestedChild("versioning"))
	assert.True(t, b.MissingNestedChild("missing.child"))
	assert.False(t, b.MissingNestedChild("bucket"))
}

func TestBlockIsEmpty(t *testing.T) {
	assert.True(t, parseFirstBlock(t, `resource "aws_s3_bucket" "b" { }`).IsEmpty())
	assert.False(t, parseFirstBlock(t, `resource "aws_s3_bucket" "b" { bucket = "b" }`).IsEmpty())
	assert.False(t, parseFirstBlock(t, "resource \"aws_s3_bucket\" \"b\" {\n  versioning { }\n}").IsEmpty())
}

func TestBlockValues(t *testing.T) {
	b := parseFirstBlock(t, `resource "aws_s3_bucket" "mybucket" { bucket = "mybucket" }`)
	values := b.Values()

	// attributes are exposed by name
	assert.Equal(t, "mybucket", values.GetAttr("bucket").AsString())
	// presets: id always present, arn for aws_ resources
	assert.True(t, values.GetAttr("id").IsKnown())
	assert.True(t, values.GetAttr("arn").IsKnown())
	// s3 bucket post-processing aliases bucket to id/arn
	assert.Equal(t, "arn:aws:s3:::mybucket", values.GetAttr("arn").AsString())
}

func TestBlockModuleNames(t *testing.T) {
	// module blocks get module-prefixed names
	mod := parseFirstBlock(t, `module "vpc" { source = "./vpc" }`)
	assert.Equal(t, "module.vpc", mod.LocalName())
	assert.Equal(t, "vpc", mod.ModuleName()) // "module." prefix is stripped
	assert.Contains(t, mod.UniqueName(), "module.vpc")
}

func TestBlockInjectBlock(t *testing.T) {
	parent := parseFirstBlock(t, `resource "aws_s3_bucket" "b" { bucket = "b" }`)
	child := parseFirstBlock(t, `versioning { enabled = true }`)

	parent.InjectBlock(child, "injected")

	injected := parent.GetBlock("injected")
	require.NotNil(t, injected)
	assert.Equal(t, "injected", injected.Type())
	assert.Empty(t, injected.Labels())
	assert.True(t, injected.GetAttribute("enabled").IsTrue())
}

func TestMapNestedAttribute(t *testing.T) {
	b := parseFirstBlock(t, `
resource "aws_s3_bucket" "b" {
  versioning { enabled = true }
}
`)
	result := MapNestedAttribute(b, "versioning.enabled", func(attr *Attribute, parent *Block) bool {
		return attr.IsTrue()
	})
	assert.True(t, result)
}
