package dockerfile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToRego(t *testing.T) {
	df := Dockerfile{Stages: []Stage{
		{
			Name: "build",
			Commands: []Command{
				{Cmd: "RUN", SubCmd: "apt-get", Original: "RUN apt-get update", Stage: 0, StartLine: 1, EndLine: 1},
				{Cmd: "COPY", Original: "COPY . .", JSON: true, Stage: 1},
			},
		},
		{Name: "final"},
	}}

	out := df.ToRego().(map[string]interface{})
	stages, ok := out["Stages"].([]interface{})
	require.True(t, ok)
	require.Len(t, stages, 2)

	stage := stages[0].(map[string]interface{})
	assert.Equal(t, "build", stage["Name"])
	commands, ok := stage["Commands"].([]interface{})
	require.True(t, ok)
	require.Len(t, commands, 2)

	cmd := commands[0].(map[string]interface{})
	assert.Equal(t, "RUN", cmd["Cmd"])
	assert.Equal(t, "apt-get", cmd["SubCmd"])
	assert.Equal(t, "RUN apt-get update", cmd["Original"])
	assert.EqualValues(t, 1, cmd["StartLine"])

	cmd2 := commands[1].(map[string]interface{})
	assert.True(t, cmd2["JSON"].(bool))
	assert.EqualValues(t, 1, cmd2["Stage"])

	final := stages[1].(map[string]interface{})
	assert.Equal(t, "final", final["Name"])
}
