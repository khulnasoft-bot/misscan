package ecs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestCreateDefinitionsFromString(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	defs, err := CreateDefinitionsFromString(meta, `[
		{
			"name": "app",
			"image": "nginx:latest",
			"cpu": 256,
			"memory": 512,
			"essential": true,
			"privileged": false,
			"portMappings": [{"containerPort": 80, "hostPort": 8080}],
			"environment": [{"name": "ENV", "value": "prod"}]
		},
		{"name": "sidecar", "image": "busybox"}
	]`)
	require.NoError(t, err)
	require.Len(t, defs, 2)

	d := defs[0]
	assert.Equal(t, "app", d.Name.Value())
	assert.Equal(t, "nginx:latest", d.Image.Value())
	assert.EqualValues(t, 256, d.CPU.Value())
	assert.EqualValues(t, 512, d.Memory.Value())
	assert.True(t, d.Essential.IsTrue())
	assert.False(t, d.Privileged.IsTrue())
	require.Len(t, d.PortMappings, 1)
	assert.EqualValues(t, 80, d.PortMappings[0].ContainerPort.Value())
	assert.EqualValues(t, 8080, d.PortMappings[0].HostPort.Value())
	require.Len(t, d.Environment, 1)
	assert.Equal(t, "ENV", d.Environment[0].Name)
	assert.Equal(t, "prod", d.Environment[0].Value)

	assert.Equal(t, "sidecar", defs[1].Name.Value())

	// invalid JSON errors
	_, err = CreateDefinitionsFromString(meta, "not json")
	assert.Error(t, err)

	// valid JSON but wrong shape errors too
	_, err = CreateDefinitionsFromString(meta, `{"name": "object not array"}`)
	assert.Error(t, err)
}
