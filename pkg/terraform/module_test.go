package terraform

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseBlocksWide(t *testing.T, src string) Blocks {
	t.Helper()
	f, diags := hclsyntax.ParseConfig([]byte(src), "test.tf", hcl.Pos{Line: 1, Column: 1})
	require.False(t, diags.HasErrors(), diags.Error())
	content, diags := f.Body.Content(&hcl.BodySchema{
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "resource", LabelNames: []string{"type", "name"}},
			{Type: "data", LabelNames: []string{"type", "name"}},
			{Type: "module", LabelNames: []string{"name"}},
			{Type: "provider", LabelNames: []string{"name"}},
		},
	})
	require.False(t, diags.HasErrors(), diags.Error())
	var blocks Blocks
	for _, hb := range content.Blocks {
		blocks = append(blocks, NewBlock(hb, nil, nil, nil, "", nil))
	}
	return blocks
}

const moduleHCL = `
resource "aws_s3_bucket" "a" { bucket = "a" }
resource "aws_s3_bucket" "b" { bucket = "b" }
data "aws_iam_policy_document" "doc" { }
module "child" { source = "./child" }
provider "aws" {
  region = "us-east-1"
}
provider "aws" {
  alias  = "west"
  region = "us-west-2"
}
`

func TestModuleBasics(t *testing.T) {
	blocks := parseBlocksWide(t, moduleHCL)
	mod := NewModule("/root", "module.child", blocks, nil, true)

	assert.Equal(t, "/root", mod.RootPath())
	assert.Equal(t, blocks, mod.GetBlocks())
	assert.Nil(t, mod.Ignores())

	// blockMap is keyed by type label (second label for resources)
	assert.Len(t, mod.GetBlocksByTypeLabel("aws_s3_bucket"), 2)
	assert.Len(t, mod.GetBlocksByTypeLabel("aws_iam_policy_document"), 1)
	assert.Empty(t, mod.GetBlocksByTypeLabel("nonexistent"))

	parent := NewModule("/", "", nil, nil, false)
	mod.SetParent(parent)
}

func TestModuleGetResourcesByType(t *testing.T) {
	mod := NewModule("/", "", parseBlocksWide(t, moduleHCL), nil, false)

	assert.Len(t, mod.GetResourcesByType("aws_s3_bucket"), 2)
	assert.Empty(t, mod.GetResourcesByType("aws_instance"))
	assert.Len(t, mod.GetResourcesByType("aws_s3_bucket", "aws_instance"), 2)

	// data blocks
	assert.Len(t, mod.GetDatasByType("aws_iam_policy_document"), 1)
	assert.Empty(t, mod.GetDatasByType("aws_s3_bucket"))

	// module blocks
	modules := mod.getModuleBlocks()
	assert.Len(t, modules, 1)
	assert.Equal(t, "module.child", modules[0].LocalName())
}

func TestModuleGetResourcesByIDs(t *testing.T) {
	mod := NewModule("/", "", parseBlocksWide(t, moduleHCL), nil, false)

	blocks := mod.GetResourcesByIDs(mod.GetBlocks()[0].ID(), "bogus-id")
	assert.Len(t, blocks, 1)
	assert.Empty(t, mod.GetResourcesByIDs("bogus-id"))
}

func TestModuleGetBlockByID(t *testing.T) {
	mod := NewModule("/", "", parseBlocksWide(t, moduleHCL), nil, false)

	id := mod.GetBlocks()[0].ID()
	found, err := mod.GetBlockByID(id)
	require.NoError(t, err)
	assert.Equal(t, id, found.ID())

	_, err = mod.GetBlockByID("does-not-exist")
	assert.Error(t, err)
}

func TestModuleGetProviderBlocks(t *testing.T) {
	mod := NewModule("/", "", parseBlocksWide(t, moduleHCL), nil, false)

	// no alias => only the provider block without an alias attribute
	noAlias := mod.GetProviderBlocksByProvider("aws", "")
	assert.Len(t, noAlias, 1)
	assert.True(t, noAlias[0].MissingChild("alias"))

	// alias "west" resolves via the alias attribute ("aws.west" prefix stripped)
	withAlias := mod.GetProviderBlocksByProvider("aws", "aws.west")
	assert.Len(t, withAlias, 1)

	assert.Empty(t, mod.GetProviderBlocksByProvider("aws", "aws.east"))
	assert.Empty(t, mod.GetProviderBlocksByProvider("azurerm", ""))
}

func TestModuleGetsModulesBySource(t *testing.T) {
	mod := NewModule("/", "", parseBlocksWide(t, moduleHCL), nil, false)

	found, err := mod.GetsModulesBySource("./child")
	require.NoError(t, err)
	assert.Len(t, found, 1)

	found, err = mod.GetsModulesBySource("./other")
	require.NoError(t, err)
	assert.Empty(t, found)
}

func TestModuleGetReferencedBlock(t *testing.T) {
	blocks := parseBlocks(t, `
resource "aws_s3_bucket" "target" { bucket = "t" }
resource "aws_instance" "web" {
  ami = "ami-123"
  user_data = aws_s3_bucket.target.arn
}
`)
	mod := NewModule("/", "", blocks, nil, false)

	web := blocks.OfType("resource")[1]
	attr := web.GetAttribute("user_data")
	require.NotNil(t, attr)

	ref, err := mod.GetReferencedBlock(attr, web)
	require.NoError(t, err)
	assert.Equal(t, "aws_s3_bucket.target", ref.LocalName())

	// attribute with no resolvable reference errors
	_, err = mod.GetReferencedBlock(web.GetAttribute("ami"), web)
	assert.Error(t, err)
}

func TestModuleGetReferencingResources(t *testing.T) {
	blocks := parseBlocks(t, `
resource "aws_s3_bucket" "target" { bucket = "t" }
resource "aws_instance" "web" {
  ami = "ami-123"
  user_data = aws_s3_bucket.target.arn
}
resource "aws_instance" "other" { ami = "ami-456" }
`)
	mod := NewModule("/", "", blocks, nil, false)

	target := blocks.OfType("resource")[0]
	refs := mod.GetReferencingResources(target, "aws_instance", "user_data")
	require.Len(t, refs, 1)
	assert.Equal(t, "aws_instance.web", refs[0].LocalName())
}

func TestBlocksOfTypeAndWithID(t *testing.T) {
	blocks := parseBlocksWide(t, moduleHCL)

	assert.Len(t, blocks.OfType("resource"), 2)
	assert.Len(t, blocks.OfType("provider"), 2)
	assert.Empty(t, blocks.OfType("locals"))

	assert.NotNil(t, blocks.WithID(blocks[0].ID()))
	assert.Nil(t, blocks.WithID("nope"))
}

func TestModulesAggregates(t *testing.T) {
	blocks := parseBlocksWide(t, moduleHCL)
	mod := NewModule("/root", "child.path", blocks, nil, true)
	child := NewModule("/root/child", "child.path", blocks, nil, true)
	child.SetParent(mod)
	remote := NewModule("/root/remote", "remote.path", blocks, nil, false)
	remote.SetParent(mod)

	modules := Modules{mod, child, remote}

	// only local modules with a parent contribute child paths
	assert.ElementsMatch(t, []string{"child.path"}, modules.ChildModulesPaths())

	assert.Len(t, modules.GetBlocks(), len(blocks)*3)
	assert.Len(t, modules.GetResourcesByType("aws_s3_bucket"), 6)

	idMap := modules.GetChildResourceIDMapByType("aws_s3_bucket")
	assert.Len(t, idMap, 2) // deduplicated by ID across identical modules

	found, err := modules.GetBlockById(blocks[0].ID())
	require.NoError(t, err)
	assert.NotNil(t, found)

	_, err = modules.GetBlockById("missing")
	assert.Error(t, err)

	assert.Len(t, modules.GetResourceByIDs(blocks[0].ID()), 3)
}

func TestResourceIDResolutions(t *testing.T) {
	r := ResourceIDResolutions{}
	r.Resolve("a")
	r["b"] = true
	r["c"] = false

	assert.ElementsMatch(t, []string{"c"}, r.Orphans())
}

func TestPlanBlock(t *testing.T) {
	// "managed" normalises to "resource"
	rb := NewPlanBlock("managed", "aws_s3_bucket", "b")
	assert.Equal(t, "resource", rb.BlockType)
	assert.Equal(t, "aws_s3_bucket", rb.Type)
	assert.Equal(t, "b", rb.Name)

	assert.False(t, rb.HasAttribute("acl"))
	rb.Attributes["acl"] = "private"
	assert.True(t, rb.HasAttribute("acl"))

	hcl := rb.ToHCL()
	assert.Contains(t, hcl, `resource "aws_s3_bucket" "b"`)
	assert.Contains(t, hcl, `acl = "private"`)

	// nested blocks and complex values
	rb.Blocks["versioning"] = map[string]interface{}{"enabled": true}
	rb.Attributes["tags"] = map[string]interface{}{"env": "prod"}
	rb.Attributes["list"] = []interface{}{"a", "b"}

	hcl = rb.ToHCL()
	assert.Contains(t, hcl, "versioning {")
	assert.Contains(t, hcl, `env = "prod"`)
	assert.Contains(t, hcl, `"a"`)
}
