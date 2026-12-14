package github

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestRepositoryIsArchived(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	assert.True(t, Repository{Archived: misscanTypes.Bool(true, meta)}.IsArchived())
	assert.False(t, Repository{Archived: misscanTypes.Bool(false, meta)}.IsArchived())
	assert.False(t, Repository{}.IsArchived())
}

func TestBranchProtectionRequiresSignedCommits(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	assert.True(t, BranchProtection{RequireSignedCommits: misscanTypes.Bool(true, meta)}.RequiresSignedCommits())
	assert.False(t, BranchProtection{RequireSignedCommits: misscanTypes.Bool(false, meta)}.RequiresSignedCommits())
	assert.False(t, BranchProtection{}.RequiresSignedCommits())
}
