package schemas

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/khulnasoft-lab/misscan/pkg/types"
)

type testInner struct {
	Count int
	Name  string
}

type testOuter struct {
	Inner    testInner
	InnerPtr *testInner
	Items    []string
	Flag     bool
	Ratio    float64
	Meta     types.Metadata
	Anon     struct {
		Value int
	}
}

func TestSanitise(t *testing.T) {
	assert.Equal(t, "a.b.c", sanitise("a/b/c"))
	assert.Equal(t, "a.b.c", sanitise("a.b.c"))
}

func TestRefName(t *testing.T) {
	named := reflect.TypeOf(testInner{})
	parent := reflect.TypeOf(testOuter{})

	assert.Equal(t, "github.com.khulnasoft-lab.misscan.pkg.rego.schemas.testInner",
		refName("ignored", parent, named))

	anon := reflect.TypeOf(struct{ X int }{})
	assert.Equal(t,
		"github.com.khulnasoft-lab.misscan.pkg.rego.schemas.testOuter.Field",
		refName("Field", parent, anon))
}

type testRoot struct {
	Outer testOuter
}

func TestReadPropertySkipsMetadataTypes(t *testing.T) {
	b := newBuilder()
	for _, skip := range []reflect.Type{
		reflect.TypeOf(types.Metadata{}),
		reflect.TypeOf(types.Range{}),
	} {
		prop, err := b.readProperty("x", nil, skip, 0)
		require.NoError(t, err)
		assert.Nil(t, prop)
	}
}

func TestReadPropertyPrimitives(t *testing.T) {
	b := newBuilder()
	cases := []struct {
		typ      reflect.Type
		expected string
	}{
		{reflect.TypeOf(""), "string"},
		{reflect.TypeOf(int(0)), "integer"},
		{reflect.TypeOf(true), "boolean"},
		{reflect.TypeOf(float64(0)), "number"},
		{reflect.TypeOf(float32(0)), "number"},
		{reflect.TypeOf((*int)(nil)), "integer"},
	}
	for _, tc := range cases {
		prop, err := b.readProperty("x", nil, tc.typ, 0)
		require.NoError(t, err)
		require.NotNil(t, prop)
		assert.Equal(t, tc.expected, prop.Type)
	}
}

func TestReadPropertyUnsupported(t *testing.T) {
	b := newBuilder()
	prop, err := b.readProperty("x", nil, reflect.TypeOf(complex64(0)), 0)
	require.NoError(t, err)
	assert.Nil(t, prop)
}

func TestReadSlice(t *testing.T) {
	b := newBuilder()

	prop, err := b.readProperty("items", nil, reflect.TypeOf([]string{}), 0)
	require.NoError(t, err)
	require.NotNil(t, prop)
	assert.Equal(t, "array", prop.Type)
	require.NotNil(t, prop.Items)
	assert.Equal(t, "string", prop.Items.Type)

	prop, err = b.readProperty("items", nil, reflect.TypeOf([]*int{}), 0)
	require.NoError(t, err)
	require.NotNil(t, prop.Items)
	assert.Equal(t, "integer", prop.Items.Type)
}

func TestReadStructFields(t *testing.T) {
	b := newBuilder()
	root := reflect.TypeOf(testRoot{})
	outer := reflect.TypeOf(testOuter{})

	prop, err := b.readProperty("Root", nil, root, 0)
	require.NoError(t, err)
	require.NotNil(t, prop)
	assert.Equal(t, "object", prop.Type)

	// nested struct types are registered as definitions and referenced
	require.NotNil(t, b.schema.Defs)
	var innerDef *Property
	for name, def := range b.schema.Defs {
		if strings.Contains(name, "testInner") {
			innerDef = def
		}
	}
	require.NotNil(t, innerDef, "expected a definition for testInner")
	assert.Equal(t, "integer", innerDef.Properties["count"].Type)
	assert.Equal(t, "string", innerDef.Properties["name"].Type)

	outerDef := b.schema.Defs[refName("Outer", root, outer)]
	require.NotNil(t, outerDef)
	// Metadata-typed fields are skipped entirely
	_, hasMeta := outerDef.Properties["meta"]
	assert.False(t, hasMeta)
	// anonymous struct fields get a generated definition name
	assert.Equal(t, "#/definitions/"+refName("Anon", outer, reflect.TypeOf(struct{ Value int }{})),
		outerDef.Properties["anon"].Ref)
}

func TestReadStructDeduplicatesDefs(t *testing.T) {
	b := newBuilder()
	typ := reflect.TypeOf(testInner{})
	parent := reflect.TypeOf(testOuter{})

	first, err := b.readProperty("A", parent, typ, 0)
	require.NoError(t, err)
	second, err := b.readProperty("B", parent, typ, 0)
	require.NoError(t, err)

	require.NotNil(t, first)
	require.NotNil(t, second)
	assert.Equal(t, first.Ref, second.Ref)
	assert.Len(t, b.schema.Defs, 1)
}

func TestReadStructConverter(t *testing.T) {
	b := newBuilder()

	// types.BoolValue implements convert.Converter, so its schema is derived
	// from ToRego() output rather than struct fields
	prop, err := b.readProperty("flag", nil, reflect.TypeOf(types.BoolValue{}), 0)
	require.NoError(t, err)
	require.NotNil(t, prop)
	assert.Equal(t, "object", prop.Type)
	assert.Equal(t, "boolean", prop.Properties["value"].Type)
	assert.Equal(t, "string", prop.Properties["filepath"].Type)
}

func TestReadRego(t *testing.T) {
	b := newBuilder()

	t.Run("map[string]interface{}", func(t *testing.T) {
		def := &Property{Properties: map[string]Property{}}
		err := b.readRego(def, "x", reflect.TypeOf(map[string]interface{}{}),
			reflect.TypeOf(0), map[string]interface{}{"count": 3, "name": "n"}, 0)
		require.NoError(t, err)
		assert.Equal(t, "object", def.Type)
		assert.Equal(t, "integer", def.Properties["count"].Type)
		assert.Equal(t, "string", def.Properties["name"].Type)
	})

	t.Run("map[string]string", func(t *testing.T) {
		def := &Property{Properties: map[string]Property{}}
		err := b.readRego(def, "x", reflect.TypeOf(map[string]string{}),
			reflect.TypeOf(""), map[string]string{"key": "val"}, 0)
		require.NoError(t, err)
		assert.Equal(t, "object", def.Type)
		assert.Equal(t, "string", def.Properties["key"].Type)
	})

	t.Run("scalar", func(t *testing.T) {
		def := &Property{}
		err := b.readRego(def, "x", nil, reflect.TypeOf(true), true, 0)
		require.NoError(t, err)
		assert.Equal(t, "boolean", def.Type)
	})
}

func TestBuild(t *testing.T) {
	schema, err := Build()
	require.NoError(t, err)
	require.NotNil(t, schema)
	assert.Equal(t, "object", schema.Type)
	require.NotNil(t, schema.Properties)

	// every provider on state.State should appear as a top-level property
	for _, field := range []string{"aws", "azure", "google", "kubernetes", "github"} {
		assert.Contains(t, schema.Properties, field)
	}
}

func TestSchemaMap(t *testing.T) {
	assert.Equal(t, Cloud, SchemaMap[types.SourceMisscan])
	assert.Equal(t, Cloud, SchemaMap[types.SourceCloud])
	assert.Equal(t, Kubernetes, SchemaMap[types.SourceKubernetes])
	assert.Equal(t, Kubernetes, SchemaMap[types.SourceRbac])
	assert.Equal(t, Dockerfile, SchemaMap[types.SourceDockerfile])
	assert.Equal(t, Anything, SchemaMap[types.SourceTOML])
	assert.Equal(t, Anything, SchemaMap[types.SourceYAML])
	assert.Equal(t, Anything, SchemaMap[types.SourceJSON])
	assert.Equal(t, Schema("{}"), Anything)
}
