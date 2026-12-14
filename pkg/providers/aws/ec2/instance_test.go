package ec2

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

const openAIKeyUserData = "sk-7arcSBd9CVSr5EeeVsS4T3BlbkDJ3f5ZWIhWZD2ZkUsZfPei"

func TestNewInstanceDefaults(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	i := NewInstance(meta)

	assert.Equal(t, meta, i.Metadata)
	assert.Equal(t, "optional", i.MetadataOptions.HttpTokens.Value())
	assert.Equal(t, "enabled", i.MetadataOptions.HttpEndpoint.Value())
	assert.Empty(t, i.UserData.Value())
	assert.Empty(t, i.SecurityGroups)
	assert.Nil(t, i.RootBlockDevice)
}

func TestInstanceMetadataOptions(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	i := NewInstance(meta)
	i.MetadataOptions.HttpTokens = misscanTypes.String("required", meta)
	assert.True(t, i.RequiresIMDSToken())

	i.MetadataOptions.HttpTokens = misscanTypes.String("optional", meta)
	assert.False(t, i.RequiresIMDSToken())

	i.MetadataOptions.HttpEndpoint = misscanTypes.String("disabled", meta)
	assert.True(t, i.HasHTTPEndpointDisabled())

	i.MetadataOptions.HttpEndpoint = misscanTypes.String("enabled", meta)
	assert.False(t, i.HasHTTPEndpointDisabled())
}

func TestInstanceHasSensitiveInformationInUserData(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	i := NewInstance(meta)
	i.UserData = misscanTypes.String("#!/bin/bash\necho hello", meta)
	assert.False(t, i.HasSensitiveInformationInUserData())

	i.UserData = misscanTypes.String(openAIKeyUserData, meta)
	assert.True(t, i.HasSensitiveInformationInUserData())
}

func TestLaunchConfigurationMetadataOptions(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	lc := &LaunchConfiguration{Metadata: meta}

	lc.MetadataOptions.HttpTokens = misscanTypes.String("required", meta)
	assert.True(t, lc.RequiresIMDSToken())

	lc.MetadataOptions.HttpTokens = misscanTypes.String("optional", meta)
	assert.False(t, lc.RequiresIMDSToken())

	lc.MetadataOptions.HttpEndpoint = misscanTypes.String("disabled", meta)
	assert.True(t, lc.HasHTTPEndpointDisabled())

	lc.MetadataOptions.HttpEndpoint = misscanTypes.String("enabled", meta)
	assert.False(t, lc.HasHTTPEndpointDisabled())
}
