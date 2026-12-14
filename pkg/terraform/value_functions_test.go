package terraform

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zclconf/go-cty/cty"
)

func TestEvaluate(t *testing.T) {
	// scalar equality
	assert.True(t, evaluate("foo", "foo"))
	assert.False(t, evaluate("foo", "bar"))

	// function map form (both map types)
	criteria := map[string]interface{}{"action": "isAny", "value": []interface{}{"a", "b"}}
	assert.True(t, evaluate(criteria, "a"))
	assert.False(t, evaluate(criteria, "z"))

	legacy := map[interface{}]interface{}{"action": "isNone", "value": []string{"x"}}
	assert.True(t, evaluate(legacy, "y"))
	assert.False(t, evaluate(legacy, "x"))

	// map without action key -> false
	assert.False(t, evaluate(map[string]interface{}{"other": 1}, "x"))
}

func TestExecuteFunction(t *testing.T) {
	assert.True(t, executeFunction("isAny", []interface{}{"a"}, "a"))
	assert.False(t, executeFunction("unknownFunc", []interface{}{"a"}, "a"))
}

func TestIsAny(t *testing.T) {
	assert.True(t, isAny([]interface{}{"a", "b"}, "b"))
	assert.False(t, isAny([]interface{}{"a", "b"}, "c"))
	assert.True(t, isAny([]string{"x", "y"}, "y"))
	assert.False(t, isAny([]string{"x"}, "z"))
	assert.False(t, isAny("not-a-slice", "a"))
	assert.False(t, isAny(nil, "a"))
}

func TestIsNone(t *testing.T) {
	assert.True(t, isNone([]interface{}{"a"}, "b"))
	assert.False(t, isNone([]interface{}{"a"}, "a"))
}

func TestRegexMatches(t *testing.T) {
	assert.True(t, regexMatches("^prod-.*", "prod-web"))
	assert.False(t, regexMatches("^prod-.*", "dev-web"))
	assert.False(t, regexMatches("[invalid", "anything")) // bad pattern
	assert.False(t, regexMatches(42, "42"))               // unsupported criteria type

	// cty string value works too
	assert.True(t, regexMatches(cty.StringVal("^ok$"), "ok"))
}
