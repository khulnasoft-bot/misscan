package terraform

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zclconf/go-cty/cty"
)

// attrFor parses `resource "test" "a" { <name> = <expr> }` and returns the attribute.
func attrFor(t *testing.T, name, expr string) *Attribute {
	t.Helper()
	blocks := parseBlocks(t, `resource "test" "a" { `+name+` = `+expr+` }`)
	require.Len(t, blocks, 1)
	attr := blocks[0].GetAttribute(name)
	require.NotNil(t, attr, "attribute %q not found", name)
	return attr
}

func TestAttributeBasics(t *testing.T) {
	a := attrFor(t, "s", `"hello"`)
	assert.Equal(t, "s", a.Name())
	assert.True(t, a.IsNotNil())
	assert.False(t, a.IsNil())
	assert.NotNil(t, a.GetMetadata())
	assert.True(t, a.IsLiteral())
	assert.True(t, a.IsResolvable())
	assert.False(t, a.IsNotResolvable())
	assert.Equal(t, "hello", a.Value().AsString())
}

func TestAttributeNilReceiver(t *testing.T) {
	var a *Attribute
	assert.True(t, a.IsNil())
	assert.False(t, a.IsNotNil())
	assert.Equal(t, "", a.Name())
	assert.False(t, a.IsResolvable())
	assert.True(t, a.IsNotResolvable())
	assert.False(t, a.IsString())
	assert.False(t, a.IsNumber())
	assert.False(t, a.IsBool())
	assert.False(t, a.IsIterable())
	assert.False(t, a.IsMapOrObject())
	assert.False(t, a.IsLiteral())
	assert.False(t, a.Contains("x"))
	assert.False(t, a.Equals("x"))
	assert.False(t, a.IsTrue())
	assert.False(t, a.IsFalse())
	assert.False(t, a.IsEmpty())
	assert.False(t, a.IsDataBlockReference())
	assert.False(t, a.IsResourceBlockReference("aws_s3_bucket"))
	assert.False(t, a.HasIntersect("x"))
	assert.Nil(t, a.AsStringValues())
	assert.Empty(t, a.AsStringValueSliceOrEmpty())
	assert.Nil(t, a.AllReferences())
	require.NoError(t, a.Each(func(k, v cty.Value) {}))
}

func TestAttributeTypeChecks(t *testing.T) {
	tests := []struct {
		name string
		expr string
		fn   func(*Attribute) bool
	}{
		{"string", `"x"`, func(a *Attribute) bool { return a.IsString() }},
		{"number", `42`, func(a *Attribute) bool { return a.IsNumber() }},
		{"numeric string", `"42"`, func(a *Attribute) bool { return a.IsNumber() }},
		{"bool", `true`, func(a *Attribute) bool { return a.IsBool() }},
		{"bool string", `"true"`, func(a *Attribute) bool { return a.IsBool() }},
		{"list", `["a"]`, func(a *Attribute) bool { return a.IsIterable() }},
		{"tuple", `["a", 1]`, func(a *Attribute) bool { return a.IsIterable() }},
		{"object", `{ a = "1" }`, func(a *Attribute) bool { return a.IsMapOrObject() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, tt.fn(attrFor(t, "v", tt.expr)))
		})
	}

	// non-matching types
	assert.False(t, attrFor(t, "v", `42`).IsString())
	assert.False(t, attrFor(t, "v", `"abc"`).IsNumber())
	assert.False(t, attrFor(t, "v", `"abc"`).IsBool())
	assert.False(t, attrFor(t, "v", `"x"`).IsIterable())
	assert.False(t, attrFor(t, "v", `["a"]`).IsMapOrObject())
	assert.False(t, attrFor(t, "v", `var.undefined`).IsResolvable())
}

func TestAttributeStringPredicates(t *testing.T) {
	a := attrFor(t, "s", `"Hello World"`)

	assert.True(t, a.Equals("Hello World"))
	assert.True(t, a.Equals("hello world")) // string equality is case-insensitive
	assert.False(t, a.NotEqual("hello world"))
	assert.True(t, a.NotEqual("other"))
	assert.True(t, a.StartsWith("Hello"))
	assert.False(t, a.StartsWith("World"))
	assert.True(t, a.EndsWith("World"))
	assert.False(t, a.EndsWith("Hello"))
	assert.True(t, a.RegexMatches(*regexp.MustCompile(`^Hello`)))
	assert.False(t, a.RegexMatches(*regexp.MustCompile(`^World`)))
}

func TestAttributeContains(t *testing.T) {
	str := attrFor(t, "s", `"hello world"`)
	assert.True(t, str.Contains("world"))
	assert.True(t, str.Contains("WORLD", IgnoreCase))
	assert.False(t, str.Contains("WORLD"))
	assert.True(t, str.NotContains("xyz"))

	list := attrFor(t, "l", `["alpha", "beta"]`)
	assert.True(t, list.Contains("alpha"))
	assert.True(t, list.Contains("ALPHA", IgnoreCase))
	assert.False(t, list.Contains("gamma"))

	obj := attrFor(t, "o", `{ env = "prod", team = "sec" }`)
	assert.True(t, obj.Contains("env"))
	assert.False(t, obj.Contains("missing"))
	assert.True(t, obj.Contains(map[string]interface{}{"env": "prod"}))
	assert.False(t, obj.Contains(map[string]interface{}{"env": "dev"}))
	// map value checks support the {action, value} function form
	assert.True(t, obj.Contains(map[string]interface{}{
		"env": map[string]interface{}{"action": "isAny", "value": []interface{}{"prod", "dev"}},
	}))
	assert.True(t, obj.Contains(map[interface{}]interface{}{"team": "sec"}))
}

func TestAttributeOnlyContains(t *testing.T) {
	list := attrFor(t, "l", `["a", "b"]`)
	assert.True(t, list.OnlyContains([]interface{}{"a", "b"}))
	assert.True(t, list.OnlyContains([]interface{}{"b", "a"}))
	assert.False(t, list.OnlyContains([]interface{}{"a"}))
	assert.False(t, list.OnlyContains("a"))
	assert.False(t, attrFor(t, "s", `"a"`).OnlyContains([]interface{}{"a"}))
}

func TestAttributeIsAnyNone(t *testing.T) {
	s := attrFor(t, "s", `"prod"`)
	assert.True(t, s.IsAny("prod", "dev"))
	assert.False(t, s.IsAny("dev"))
	assert.True(t, s.IsNotAny("dev"))
	assert.False(t, s.IsNone("prod", "dev"))
	assert.True(t, s.IsNone("dev", "staging"))

	n := attrFor(t, "n", `3`)
	assert.True(t, n.IsAny(1, 3, 5))
	assert.False(t, n.IsAny(1, 2))
	assert.True(t, n.IsNone(1, 2))
}

func TestAttributeBoolChecks(t *testing.T) {
	assert.True(t, attrFor(t, "b", `true`).IsTrue())
	assert.False(t, attrFor(t, "b", `false`).IsTrue())
	assert.True(t, attrFor(t, "b", `false`).IsFalse())
	assert.False(t, attrFor(t, "b", `true`).IsFalse())
	assert.True(t, attrFor(t, "b", `"true"`).IsTrue())
	assert.True(t, attrFor(t, "b", `"FALSE"`).IsFalse())
	assert.True(t, attrFor(t, "b", `1`).IsTrue())
	assert.True(t, attrFor(t, "b", `0`).IsFalse())
	assert.False(t, attrFor(t, "b", `"yes"`).IsTrue())
}

func TestAttributeNumericComparisons(t *testing.T) {
	n := attrFor(t, "n", `10`)
	assert.True(t, n.LessThan(11))
	assert.True(t, n.LessThanOrEqualTo(10))
	assert.True(t, n.GreaterThan(9))
	assert.True(t, n.GreaterThanOrEqualTo(10))
	assert.False(t, n.LessThan(10))
	assert.False(t, n.GreaterThan(10))
	assert.Equal(t, 10.0, n.AsNumber())
	// non-numeric strings parse to 0 rather than panicking
	assert.Equal(t, 0.0, attrFor(t, "s", `"abc"`).AsNumber())
	// non-string/non-number types panic
	assert.Panics(t, func() { attrFor(t, "b", `true`).AsNumber() })

	// numeric strings are also treated as numbers
	ns := attrFor(t, "n", `"10"`)
	assert.Equal(t, 10.0, ns.AsNumber())
	assert.True(t, ns.IsNumber())
}

func TestAttributeIsEmpty(t *testing.T) {
	assert.True(t, attrFor(t, "s", `""`).IsEmpty())
	assert.False(t, attrFor(t, "s", `"x"`).IsEmpty())
	assert.True(t, attrFor(t, "l", `[]`).IsEmpty())
	assert.False(t, attrFor(t, "l", `["a"]`).IsEmpty())
	assert.True(t, attrFor(t, "o", `{}`).IsEmpty())
	assert.False(t, attrFor(t, "o", `{ a = "1" }`).IsEmpty())
	assert.False(t, attrFor(t, "n", `5`).IsEmpty()) // numbers are never empty
	assert.True(t, attrFor(t, "s", `"x"`).IsNotEmpty())
}

func TestAttributeStringValues(t *testing.T) {
	list := attrFor(t, "l", `["a", "b"]`)
	values := list.AsStringValues()
	require.Len(t, values, 2)
	assert.Equal(t, "a", values[0].Value())
	assert.Equal(t, "b", values[1].Value())

	solo := attrFor(t, "l", `["solo"]`)
	sv := solo.AsStringValues()
	require.Len(t, sv, 1)
	assert.Equal(t, "solo", sv[0].Value())

	// quoted strings are template expressions and yield a single value
	scalar := attrFor(t, "s", `"solo"`)
	svv := scalar.AsStringValues()
	require.Len(t, svv, 1)
	assert.Equal(t, "solo", svv[0].Value())

	// template expressions with unresolvable parts yield unresolvable values
	tmpl := attrFor(t, "t", `"pre-${var.x}"`)
	tv := tmpl.AsStringValues()
	require.NotEmpty(t, tv)
	assert.False(t, tv[len(tv)-1].GetMetadata().IsResolvable())

	// conditional expressions resolve
	cond := attrFor(t, "c", `true ? ["yes"] : ["no"]`)
	cv := cond.AsStringValues()
	require.Len(t, cv, 1)
	assert.Equal(t, "yes", cv[0].Value())

	// data references are unresolvable
	dataRef := attrFor(t, "d", `data.aws_ami.ubuntu.id`)
	dv := dataRef.AsStringValues()
	require.Len(t, dv, 1)
	assert.False(t, dv[0].GetMetadata().IsResolvable())
}

func TestAttributeOrDefault(t *testing.T) {
	blocks := parseBlocks(t, `resource "test" "a" { }`)
	require.Len(t, blocks, 1)
	parent := blocks[0]

	// nil attribute yields the default value
	var nilAttr *Attribute
	assert.Equal(t, "dflt", nilAttr.AsStringValueOrDefault("dflt", parent).Value())
	assert.True(t, nilAttr.AsStringValueOrDefault("dflt", parent).GetMetadata().IsDefault())
	assert.True(t, nilAttr.AsBoolValueOrDefault(true, parent).Value())
	assert.Equal(t, 7, nilAttr.AsIntValueOrDefault(7, parent).Value())
	assert.Equal(t, []byte("d"), nilAttr.AsBytesValueOrDefault([]byte("d"), parent).Value())

	str := attrFor(t, "s", `"explicit"`)
	sv := str.AsStringValueOrDefault("dflt", parent)
	assert.Equal(t, "explicit", sv.Value())
	assert.True(t, sv.GetMetadata().IsExplicit())

	boolean := attrFor(t, "b", `true`)
	bv := boolean.AsBoolValueOrDefault(false, parent)
	assert.True(t, bv.Value())
	assert.True(t, bv.GetMetadata().IsExplicit())

	num := attrFor(t, "n", `42`)
	iv := num.AsIntValueOrDefault(0, parent)
	assert.Equal(t, 42, iv.Value())
	assert.True(t, iv.GetMetadata().IsExplicit())

	// type mismatch yields unresolvable
	wrongType := attrFor(t, "w", `["a"]`)
	assert.False(t, wrongType.AsStringValueOrDefault("d", parent).GetMetadata().IsResolvable())
	assert.False(t, wrongType.AsIntValueOrDefault(0, parent).GetMetadata().IsResolvable())
}

func TestAttributeMapValue(t *testing.T) {
	obj := attrFor(t, "o", `{ env = "prod", count = "1" }`)

	mv := obj.AsMapValue()
	assert.Equal(t, "prod", mv.Value()["env"])

	key := obj.MapValue("env")
	require.False(t, key.IsNull())
	assert.Equal(t, "prod", key.AsString())
	assert.True(t, obj.MapValue("missing").IsNull())

	// non-map attributes produce an empty MapValue
	str := attrFor(t, "s", `"x"`)
	assert.Equal(t, 0, str.AsMapValue().Len())
}

func TestAttributeGetRawValue(t *testing.T) {
	assert.Equal(t, "hi", attrFor(t, "s", `"hi"`).GetRawValue())
	assert.Equal(t, true, attrFor(t, "b", `true`).GetRawValue())
	assert.Equal(t, 1.5, attrFor(t, "n", `1.5`).GetRawValue())
	assert.Equal(t, []string{"a", "b"}, attrFor(t, "l", `["a", "b"]`).GetRawValue())
	assert.Equal(t, []string{}, attrFor(t, "l", `[]`).GetRawValue())
	assert.Equal(t, []float64{1, 2}, attrFor(t, "l", `[1, 2]`).GetRawValue())
	assert.Nil(t, attrFor(t, "o", `{ a = "1" }`).GetRawValue())
}

func TestAttributeNullableValue(t *testing.T) {
	nullAttr := attrFor(t, "n", `null`)
	assert.Equal(t, cty.NilVal, nullAttr.Value())
	assert.True(t, nullAttr.NullableValue().IsNull())

	str := attrFor(t, "s", `"x"`)
	assert.Equal(t, "x", str.NullableValue().AsString())
}

func TestAttributeEach(t *testing.T) {
	list := attrFor(t, "l", `["a", "b"]`)
	var vals []string
	require.NoError(t, list.Each(func(k, v cty.Value) {
		vals = append(vals, v.AsString())
	}))
	assert.Equal(t, []string{"a", "b"}, vals)
}

func TestAttributeReferences(t *testing.T) {
	a := attrFor(t, "r", `aws_s3_bucket.bucket.id`)
	assert.True(t, a.IsResourceBlockReference("aws_s3_bucket"))
	assert.False(t, a.IsResourceBlockReference("aws_instance"))
	assert.False(t, a.IsLiteral())

	refs := a.AllReferences()
	require.NotEmpty(t, refs)
	assert.True(t, a.References(*refs[0]))

	// self reference resolves against the containing block
	blocks := parseBlocks(t, `resource "aws_s3_bucket" "b" { x = aws_s3_bucket.b.arn }`)
	require.Len(t, blocks, 1)
	selfRef := blocks[0].GetAttribute("x")
	assert.True(t, selfRef.ReferencesBlock(blocks[0]))

	dataAttr := attrFor(t, "d", `data.aws_ami.ubuntu.id`)
	assert.True(t, dataAttr.IsDataBlockReference())
	assert.False(t, a.IsDataBlockReference())
}

func TestAttributeDecodeVarType(t *testing.T) {
	a := attrFor(t, "t", `list(string)`)
	typ, defs, err := a.DecodeVarType()
	require.NoError(t, err)
	assert.True(t, typ.IsListType() || typ.IsCollectionType() || typ.IsTupleType())
	_ = defs
}

func TestAttributeAsStringValuesOrDefault(t *testing.T) {
	blocks := parseBlocks(t, `resource "test" "a" {
  present = ["x", "y"]
}`)
	require.Len(t, blocks, 1)
	parent := blocks[0]

	// nil attribute -> caller-supplied defaults marked as defaults
	var nilAttr *Attribute
	defs := nilAttr.AsStringValuesOrDefault(parent, "d1", "d2")
	require.Len(t, defs, 2)
	assert.Equal(t, "d1", defs[0].Value())
	assert.True(t, defs[0].GetMetadata().IsDefault())

	// present attribute -> parsed values
	got := parent.GetAttribute("present").AsStringValuesOrDefault(parent, "d1")
	require.Len(t, got, 2)
	assert.Equal(t, "x", got[0].Value())
}

func TestAttributeExtractListValues(t *testing.T) {
	// traversals in the expression surface their root names
	ref := attrFor(t, "ref", `aws_s3_bucket.b.arn`)
	assert.Equal(t, []string{"aws_s3_bucket"}, ref.extractListValues())

	// literal expressions have no variables
	lit := attrFor(t, "lit", `"static"`)
	assert.Empty(t, lit.extractListValues())
}

func TestAttributeIsEmptyNull(t *testing.T) {
	// `null` literal evaluates to cty null; isNullAttributeEmpty returns
	// false for literal values so IsEmpty reports false here
	nullAttr := attrFor(t, "x", `null`)
	assert.True(t, nullAttr.Value().IsNull())
	assert.False(t, nullAttr.IsEmpty())

	// function calls also count as non-empty
	fn := attrFor(t, "f", `upper("a")`)
	assert.False(t, fn.IsEmpty())

	// non-empty string
	assert.False(t, attrFor(t, "s", `"v"`).IsEmpty())
	assert.True(t, attrFor(t, "s", `"v"`).IsNotEmpty())
}

func TestAttributeEqualsTypes(t *testing.T) {
	// bool attribute
	b := attrFor(t, "en", `true`)
	assert.True(t, b.Equals(true))
	assert.False(t, b.Equals(false))
	assert.False(t, b.Equals("true")) // bool branch compares against bool only

	// number attribute
	n := attrFor(t, "num", `5`)
	assert.True(t, n.Equals(5))
	assert.False(t, n.Equals(6))
	assert.False(t, n.Equals("5")) // non-numeric checkValue fails conversion

	// collection attribute hits the fallthrough -> false
	l := attrFor(t, "l", `["a"]`)
	assert.False(t, l.Equals("a"))

	// NotEqual is the negation
	assert.True(t, attrFor(t, "s", `"a"`).NotEqual("b"))
	assert.False(t, attrFor(t, "s", `"a"`).NotEqual("a"))
}
