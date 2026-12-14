package types

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValueConstructors(t *testing.T) {
	t.Run("String variants", func(t *testing.T) {
		assert.True(t, StringDefault("a", fakeMetadata).GetMetadata().IsDefault())
		assert.True(t, StringExplicit("a", fakeMetadata).GetMetadata().IsExplicit())
		assert.False(t, StringUnresolvable(fakeMetadata).GetMetadata().IsResolvable())
		assert.Equal(t, "a", String("a", fakeMetadata).Value())
	})

	t.Run("Int variants", func(t *testing.T) {
		assert.True(t, IntDefault(1, fakeMetadata).GetMetadata().IsDefault())
		assert.True(t, IntExplicit(1, fakeMetadata).GetMetadata().IsExplicit())
		assert.False(t, IntUnresolvable(fakeMetadata).GetMetadata().IsResolvable())
		assert.Equal(t, 42, IntFromInt32(42, fakeMetadata).Value())
	})

	t.Run("Bool variants", func(t *testing.T) {
		assert.True(t, BoolDefault(true, fakeMetadata).GetMetadata().IsDefault())
		assert.True(t, BoolExplicit(true, fakeMetadata).GetMetadata().IsExplicit())
		assert.False(t, BoolUnresolvable(fakeMetadata).GetMetadata().IsResolvable())
		assert.False(t, Bool(true, fakeMetadata).IsFalse())
		assert.True(t, Bool(false, fakeMetadata).IsFalse())
	})

	t.Run("Map variants", func(t *testing.T) {
		m := map[string]string{"k": "v"}
		assert.True(t, MapDefault(m, fakeMetadata).GetMetadata().IsDefault())
		assert.True(t, MapExplicit(m, fakeMetadata).GetMetadata().IsExplicit())
	})

	t.Run("Bytes variants", func(t *testing.T) {
		assert.True(t, BytesDefault([]byte("a"), fakeMetadata).GetMetadata().IsDefault())
		assert.True(t, BytesExplicit([]byte("a"), fakeMetadata).GetMetadata().IsExplicit())
		assert.False(t, BytesUnresolvable(fakeMetadata).GetMetadata().IsResolvable())
	})

	t.Run("Time variants", func(t *testing.T) {
		now := time.Now()
		assert.True(t, TimeDefault(now, fakeMetadata).GetMetadata().IsDefault())
		assert.True(t, TimeExplicit(now, fakeMetadata).GetMetadata().IsExplicit())
		assert.False(t, TimeUnresolvable(fakeMetadata).GetMetadata().IsResolvable())
	})
}

func TestStringValuePredicates(t *testing.T) {
	s := String("Hello World", fakeMetadata)

	assert.True(t, s.IsOneOf("Hello World", "other"))
	assert.False(t, s.IsOneOf("nope"))
	assert.True(t, s.EqualTo("Hello World"))
	assert.True(t, s.EqualTo("hello world", IgnoreCase))
	assert.True(t, s.EqualTo("HelloWorld", IgnoreWhitespace))
	assert.True(t, s.EqualTo("helloworld", IgnoreCase, IgnoreWhitespace))
	assert.True(t, s.NotEqualTo("other"))
	assert.False(t, s.NotEqualTo("Hello World"))
	assert.True(t, s.StartsWith("Hello"))
	assert.True(t, s.StartsWith("hello", IgnoreCase))
	assert.True(t, s.EndsWith("World"))
	assert.True(t, s.Contains("lo Wo"))
	assert.False(t, s.Contains("xyz"))

	pal := String("racecar", fakeMetadata)
	assert.True(t, pal.EqualTo("racecar", IsPallindrome))
	assert.False(t, pal.EqualTo("racecarx", IsPallindrome))
}

func TestStringValueEmpty(t *testing.T) {
	assert.True(t, String("", fakeMetadata).IsEmpty())
	assert.False(t, String("x", fakeMetadata).IsEmpty())
	assert.True(t, String("x", fakeMetadata).IsNotEmpty())
	assert.False(t, String("", fakeMetadata).IsNotEmpty())

	// unresolvable values never satisfy emptiness checks
	unres := StringUnresolvable(fakeMetadata)
	assert.False(t, unres.IsEmpty())
	assert.False(t, unres.IsNotEmpty())
	assert.False(t, unres.EqualTo(""))
	assert.False(t, unres.IsOneOf(""))
}

func TestUnresolvablePredicates(t *testing.T) {
	assert.False(t, Int(5, fakeMetadata).NotEqualTo(5))
	assert.False(t, IntUnresolvable(fakeMetadata).EqualTo(0))
	assert.False(t, IntUnresolvable(fakeMetadata).LessThan(1))
	assert.False(t, IntUnresolvable(fakeMetadata).GreaterThan(1))
	assert.False(t, IntUnresolvable(fakeMetadata).NotEqualTo(1))

	assert.False(t, Map(map[string]string{"a": "b"}, fakeMetadata).HasKey("missing"))
}

func TestIntValueComparisons(t *testing.T) {
	i := Int(10, fakeMetadata)
	assert.True(t, i.EqualTo(10))
	assert.True(t, i.NotEqualTo(11))
	assert.True(t, i.LessThan(11))
	assert.False(t, i.LessThan(10))
	assert.True(t, i.GreaterThan(9))
	assert.False(t, i.GreaterThan(10))
}

func TestMapValue(t *testing.T) {
	m := Map(map[string]string{"a": "1", "b": "2"}, fakeMetadata)
	assert.Equal(t, 2, m.Len())
	assert.True(t, m.HasKey("a"))
	assert.False(t, m.HasKey("z"))
	assert.Equal(t, map[string]string{"a": "1", "b": "2"}, m.Value())
	assert.Equal(t, map[string]string{"a": "1", "b": "2"}, m.GetRawValue())

	var nilMap MapValue
	assert.Equal(t, 0, nilMap.Len())
	assert.False(t, nilMap.HasKey("a"))
}

func TestBytesValue(t *testing.T) {
	b := Bytes([]byte("abc"), fakeMetadata)
	assert.Equal(t, []byte("abc"), b.Value())
	assert.Equal(t, 3, b.Len())
	assert.Equal(t, []byte("abc"), b.GetRawValue())
}

func TestTimeValue(t *testing.T) {
	now := time.Now()
	later := now.Add(time.Hour)
	earlier := now.Add(-time.Hour)

	tv := Time(now, fakeMetadata)
	assert.True(t, tv.Before(later))
	assert.False(t, tv.Before(earlier))
	assert.True(t, tv.After(earlier))
	assert.False(t, tv.After(later))
	assert.False(t, tv.IsNever())

	assert.True(t, Time(time.Time{}, fakeMetadata).IsNever())
	assert.False(t, TimeUnresolvable(fakeMetadata).IsNever())
	assert.False(t, TimeUnresolvable(fakeMetadata).Before(later))
	assert.False(t, TimeUnresolvable(fakeMetadata).After(earlier))
}

func TestStringValueListAsStrings(t *testing.T) {
	list := StringValueList{String("a", fakeMetadata), String("b", fakeMetadata)}
	assert.Equal(t, []string{"a", "b"}, list.AsStrings())
	assert.Empty(t, StringValueList{}.AsStrings())
}

func TestToRego(t *testing.T) {
	m := NewMetadata(NewRange("main.tf", 1, 2, "", nil), "ref")

	assert.Equal(t, "x", String("x", m).ToRego().(map[string]interface{})["value"])
	assert.Equal(t, 5, Int(5, m).ToRego().(map[string]interface{})["value"])
	assert.Equal(t, true, Bool(true, m).ToRego().(map[string]interface{})["value"])
	assert.Equal(t, "abc", string(Bytes([]byte("abc"), m).ToRego().(map[string]interface{})["value"].(string)))
	assert.Equal(t, map[string]string{"k": "v"}, Map(map[string]string{"k": "v"}, m).ToRego().(map[string]interface{})["value"])

	ts := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	assert.Equal(t, ts.Format(time.RFC3339), Time(ts, m).ToRego().(map[string]interface{})["value"])
}

func TestMetadataConstructors(t *testing.T) {
	r := NewRange("f.tf", 1, 2, "", nil)

	assert.False(t, NewUnresolvableMetadata(r, "ref").IsResolvable())
	assert.True(t, NewExplicitMetadata(r, "ref").IsExplicit())
	assert.True(t, NewUnmanagedMetadata().IsUnmanaged())
	assert.True(t, NewUnmanagedMetadata().IsResolvable())
	assert.Equal(t, "ref", NewMetadata(r, "ref").Reference())
	assert.Equal(t, "ref", NewMetadata(r, "ref").String())

	api := NewApiMetadata("aws", "s3", "bucket")
	assert.Equal(t, "/aws/s3/bucket", api.Range().GetFilename())

	remote := NewRemoteMetadata("id123")
	assert.Equal(t, "id123", remote.Reference())
	assert.Equal(t, "remote", remote.Range().GetSourcePrefix())

	test := NewTestMetadata()
	assert.Equal(t, "test.test", test.Range().GetFilename())
}

func TestMetadataParentAndInternal(t *testing.T) {
	parent := NewMetadata(NewRange("parent.tf", 1, 5, "", nil), "parent")
	child := NewMetadata(NewRange("child.tf", 2, 3, "", nil), "child").WithParent(parent)

	require.NotNil(t, child.Parent())
	assert.Equal(t, "parent", child.Root().Reference())
	assert.Equal(t, "child", child.Reference())

	withInternal := child.WithInternal("data")
	assert.Equal(t, "data", withInternal.Internal())

	var m Metadata
	m.SetReference("newref")
	assert.Equal(t, "newref", m.Reference())
	m.SetRange(NewRange("x.tf", 1, 1, "", nil))
	assert.Equal(t, "x.tf", m.Range().GetFilename())

	assert.Nil(t, m.GetRawValue())
	assert.Equal(t, m, m.GetMetadata())
}

func TestRangeHelpers(t *testing.T) {
	r := NewRange("dir/main.tf", 10, 20, "prefix", nil)

	assert.Equal(t, "dir/main.tf", r.GetLocalFilename())
	assert.Equal(t, "prefix/dir/main.tf", r.GetFilename())
	assert.Equal(t, 11, r.LineCount())
	assert.True(t, r.IsMultiLine())
	assert.Equal(t, "prefix/dir/main.tf:10-20", r.String())
	assert.Equal(t, "prefix", r.GetSourcePrefix())

	logical := NewRangeWithLogicalSource("main.tf", 1, 1, "src", nil)
	assert.Equal(t, "src:main.tf", logical.GetFilename())
	assert.False(t, logical.IsMultiLine())
	assert.Equal(t, "src:main.tf:1", logical.String())

	single := NewRange("only.tf", 5, 5, "", nil)
	assert.Equal(t, "only.tf:5", single.String())
	assert.Equal(t, 1, single.LineCount())

	empty := NewRange("e.tf", 0, 0, "", nil)
	assert.Equal(t, "e.tf", empty.String())
	assert.Equal(t, 0, empty.LineCount())

	withKey := NewRangeWithFSKey("k.tf", 1, 1, "", "fskey123", nil)
	assert.Equal(t, "fskey123", withKey.GetFSKey())

	// NewRange derives the key from the filesystem; nil fs yields an empty key
	assert.Empty(t, NewRange("k.tf", 1, 1, "", nil).GetFSKey())
	assert.NotEmpty(t, NewRange("k.tf", 1, 1, "", fstest.MapFS{}).GetFSKey())
}
