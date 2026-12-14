package terraform

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func ignoreFixture(t *testing.T) (*Block, Modules, misscanTypes.Metadata) {
	t.Helper()
	block := parseFirstBlock(t, `resource "aws_s3_bucket" "b" {
  bucket  = "b"
  port    = 8080
  enabled = true
}`)
	meta := block.GetMetadata()
	modules := Modules{NewModule("/", "", Blocks{block}, nil, false)}
	return block, modules, meta
}

func TestIgnoreCovering(t *testing.T) {
	_, modules, meta := ignoreFixture(t)
	rng := meta.Range()

	// ignore range starts one line before the block (typical tfsec ignore comment)
	ignore := Ignore{
		Range:  misscanTypes.NewRange(rng.GetFilename(), rng.GetStartLine()-1, rng.GetStartLine()-1, "", nil),
		RuleID: "*",
	}
	assert.True(t, ignore.Covering(modules, meta, "default", "ANY-RULE"))

	// same start line also matches
	ignore.Range = misscanTypes.NewRange(rng.GetFilename(), rng.GetStartLine(), rng.GetStartLine(), "", nil)
	assert.True(t, ignore.Covering(modules, meta, "default", "ANY-RULE"))

	// wrong filename does not cover
	ignore.Range = misscanTypes.NewRange("other.tf", rng.GetStartLine()-1, rng.GetStartLine()-1, "", nil)
	assert.False(t, ignore.Covering(modules, meta, "default", "ANY-RULE"))

	// unrelated line does not cover
	ignore.Range = misscanTypes.NewRange(rng.GetFilename(), 999, 999, "", nil)
	assert.False(t, ignore.Covering(modules, meta, "default", "ANY-RULE"))
}

func TestIgnoreCoveringExpiryAndWorkspace(t *testing.T) {
	_, modules, meta := ignoreFixture(t)
	rng := meta.Range()

	past := time.Now().Add(-time.Hour)
	ignore := Ignore{
		Range:  misscanTypes.NewRange(rng.GetFilename(), rng.GetStartLine()-1, rng.GetStartLine()-1, "", nil),
		RuleID: "*",
		Expiry: &past,
	}
	assert.False(t, ignore.Covering(modules, meta, "default", "X"))

	future := time.Now().Add(time.Hour)
	ignore.Expiry = &future
	assert.True(t, ignore.Covering(modules, meta, "default", "X"))

	// workspace mismatch
	ignore.Workspace = "prod"
	assert.False(t, ignore.Covering(modules, meta, "dev", "X"))
	assert.True(t, ignore.Covering(modules, meta, "prod", "X"))
}

func TestIgnoreCoveringRuleID(t *testing.T) {
	_, modules, meta := ignoreFixture(t)
	rng := meta.Range()

	ignore := Ignore{
		Range:  misscanTypes.NewRange(rng.GetFilename(), rng.GetStartLine()-1, rng.GetStartLine()-1, "", nil),
		RuleID: "AVD-SPECIFIC",
	}
	assert.True(t, ignore.Covering(modules, meta, "default", "AVD-SPECIFIC"))
	assert.False(t, ignore.Covering(modules, meta, "default", "AVD-OTHER"))
	// no ids requested => id match is vacuously true
	assert.True(t, ignore.Covering(modules, meta, "default"))
}

func TestIgnoresCoveringSlice(t *testing.T) {
	_, modules, meta := ignoreFixture(t)
	rng := meta.Range()

	wrong := Ignore{
		Range:  misscanTypes.NewRange("other.tf", rng.GetStartLine()-1, rng.GetStartLine()-1, "", nil),
		RuleID: "*",
	}
	right := Ignore{
		Range:  misscanTypes.NewRange(rng.GetFilename(), rng.GetStartLine()-1, rng.GetStartLine()-1, "", nil),
		RuleID: "*",
	}

	ignores := Ignores{wrong, right}
	found := ignores.Covering(modules, meta, "default", "X")
	require.NotNil(t, found)
	assert.Equal(t, rng.GetFilename(), found.Range.GetFilename())

	assert.Nil(t, Ignores{wrong}.Covering(modules, meta, "default", "X"))
	assert.Nil(t, Ignores{}.Covering(modules, meta, "default", "X"))
}

func TestIgnoreMatchParams(t *testing.T) {
	_, modules, meta := ignoreFixture(t)

	ignore := Ignore{RuleID: "*"}

	// no params => match
	assert.True(t, ignore.MatchParams(modules, &meta))

	// string param
	ignore.Params = map[string]string{"bucket": "b"}
	assert.True(t, ignore.MatchParams(modules, &meta))
	ignore.Params = map[string]string{"bucket": "other"}
	assert.False(t, ignore.MatchParams(modules, &meta))

	// number param (int form)
	ignore.Params = map[string]string{"port": "8080"}
	assert.True(t, ignore.MatchParams(modules, &meta))
	ignore.Params = map[string]string{"port": "9090"}
	assert.False(t, ignore.MatchParams(modules, &meta))

	// bool param
	ignore.Params = map[string]string{"enabled": "true"}
	assert.True(t, ignore.MatchParams(modules, &meta))
	ignore.Params = map[string]string{"enabled": "false"}
	assert.False(t, ignore.MatchParams(modules, &meta))

	// missing attribute => no match
	ignore.Params = map[string]string{"nonexistent": "x"}
	assert.False(t, ignore.MatchParams(modules, &meta))

	// metadata that resolves to no block => vacuous match
	orphan := misscanTypes.NewMetadata(misscanTypes.NewRange("x.tf", 1, 1, "", nil), "no.such.ref")
	ignore.Params = map[string]string{"bucket": "b"}
	assert.True(t, ignore.MatchParams(modules, &orphan))
}
