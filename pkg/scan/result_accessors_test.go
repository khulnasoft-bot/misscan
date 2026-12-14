package scan

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/khulnasoft-lab/misscan/pkg/severity"
	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

// fakeSource implements MetadataProvider

type fakeSource struct {
	metadata misscanTypes.Metadata
	raw      interface{}
}

func (f fakeSource) GetMetadata() misscanTypes.Metadata { return f.metadata }
func (f fakeSource) GetRawValue() interface{}           { return f.raw }

// structSource exercises the reflection-based metadata lookup

type structSource struct {
	Metadata misscanTypes.Metadata
}

func testMetadata() misscanTypes.Metadata {
	return misscanTypes.NewMetadata(
		misscanTypes.NewRange("main.tf", 2, 4, "", nil), "aws.s3.bucket.b")
}

func TestResultAccessorsAndOverrides(t *testing.T) {
	r := Result{
		description:   "desc",
		annotation:    "note",
		status:        StatusFailed,
		regoNamespace: "ns",
		regoRule:      "rule_x",
		warning:       true,
		traces:        []string{"t1"},
	}

	assert.Equal(t, "ns", r.RegoNamespace())
	assert.Equal(t, "rule_x", r.RegoRule())
	assert.Equal(t, "desc", r.Description())
	assert.Equal(t, "note", r.Annotation())
	assert.Equal(t, StatusFailed, r.Status())
	assert.True(t, r.IsWarning())
	assert.Equal(t, []string{"t1"}, r.Traces())

	r.OverrideDescription("new desc")
	r.OverrideAnnotation("new note")
	r.OverrideStatus(StatusIgnored)
	assert.Equal(t, "new desc", r.Description())
	assert.Equal(t, "new note", r.Annotation())
	assert.Equal(t, StatusIgnored, r.Status())

	meta := testMetadata()
	r.OverrideMetadata(meta)
	assert.Equal(t, meta, r.Metadata())
	assert.Equal(t, meta.Range(), r.Range())

	r.OverrideSeverity(severity.Low)
	assert.Equal(t, severity.Low, r.Severity())
}

func TestResultSeverityFallback(t *testing.T) {
	r := Result{}
	r.SetRule(Rule{Severity: severity.Medium})
	assert.Equal(t, severity.Medium, r.Severity())
}

func TestResultsAddVariants(t *testing.T) {
	meta := testMetadata()
	src := fakeSource{metadata: meta, raw: "raw-value"}

	var results Results
	results.Add("a failure", src)
	results.AddRego("rego fail", "ns", "warn_check", []string{"tr"}, src)
	results.AddPassed(src, "all good")
	results.AddPassedRego("ns", "pass_check", nil, src)
	results.AddIgnored(src, "ignored")

	require.Len(t, results, 5)

	// Add -> default (failed) status, metadata + fsPath populated
	assert.Equal(t, StatusFailed, results[0].Status())
	assert.Equal(t, meta, results[0].Metadata())
	assert.Equal(t, "main.tf", results[0].fsPath)

	// AddRego warning detection + fields
	assert.Equal(t, "ns", results[1].RegoNamespace())
	assert.Equal(t, "warn_check", results[1].RegoRule())
	assert.True(t, results[1].IsWarning())
	assert.Equal(t, []string{"tr"}, results[1].Traces())

	assert.Equal(t, StatusPassed, results[2].Status())
	assert.Equal(t, "all good", results[2].Description())
	assert.Equal(t, StatusPassed, results[3].Status())
	assert.False(t, results[3].IsWarning())
	assert.Equal(t, StatusIgnored, results[4].Status())
}

func TestResultsAddNonProviderSource(t *testing.T) {
	meta := misscanTypes.NewExplicitMetadata(
		misscanTypes.NewRange("x.tf", 1, 1, "", nil), "ref")

	var results Results
	// struct with Metadata field -> reflection path; explicit metadata -> annotation
	results.Add("via struct", structSource{Metadata: meta})
	require.Len(t, results, 1)
	assert.Equal(t, meta, results[0].Metadata())
}

func TestResultsStatusFilters(t *testing.T) {
	meta := testMetadata()
	src := fakeSource{metadata: meta}

	var results Results
	results.Add("f", src)
	results.AddPassed(src)
	results.AddIgnored(src)

	assert.Len(t, results.GetFailed(), 1)
	assert.Len(t, results.GetPassed(), 1)
	assert.Len(t, results.GetIgnored(), 1)

	// nil receiver safe
	var nilResults *Results
	assert.Empty(t, nilResults.GetPassed())
}

func TestResultsSetRule(t *testing.T) {
	var results Results
	results.Add("a", fakeSource{metadata: testMetadata()})
	results.Add("b", fakeSource{metadata: testMetadata()})

	results.SetRule(Rule{AVDID: "AVD-X"})
	for _, r := range results {
		assert.Equal(t, "AVD-X", r.Rule().AVDID)
	}
}

func TestResultsSetSourceAndFilesystem(t *testing.T) {
	fsys := fstest.MapFS{"main.tf": {Data: []byte("x")}}

	managed := misscanTypes.NewMetadata(
		misscanTypes.NewRange("main.tf", 1, 1, "", fsys), "ref")
	unmanaged := misscanTypes.NewUnmanagedMetadata()

	var results Results
	results.Add("managed", fakeSource{metadata: managed})
	results.Add("unmanaged", fakeSource{metadata: unmanaged})

	results.SetSourceAndFilesystem("s3://bucket", fsys, false)

	// managed result gets the new source prefix + fs
	rng := results[0].Metadata().Range()
	assert.Equal(t, "s3://bucket", rng.GetSourcePrefix())
	assert.Equal(t, "main.tf", rng.GetLocalFilename())

	// unmanaged result is skipped
	assert.True(t, results[1].Metadata().IsUnmanaged())

	// logical source variant
	var results2 Results
	results2.Add("managed", fakeSource{metadata: managed})
	results2.SetSourceAndFilesystem("mod", fsys, true)
	assert.Equal(t, "mod:main.tf", results2[0].Metadata().Range().GetFilename())
}

func TestResultFlatten(t *testing.T) {
	child := misscanTypes.NewMetadata(
		misscanTypes.NewRange("main.tf", 5, 6, "", nil), "child.ref")
	parent := misscanTypes.NewMetadata(
		misscanTypes.NewRange("main.tf", 1, 10, "", nil), "root.ref")
	child.SetParentPtr(&parent)

	r := Result{
		rule: Rule{
			AVDID: "AVD-1", Summary: "sum", Provider: "aws",
			Service: "s3", Severity: severity.High, Impact: "imp", Resolution: "res",
			Links: []string{"l"},
		},
		description: "d",
		annotation:  "a",
		status:      StatusFailed,
		metadata:    child,
		warning:     true,
	}

	flat := r.Flatten()
	assert.Equal(t, "AVD-1", flat.RuleID)
	assert.Equal(t, "sum", flat.RuleSummary)
	assert.Equal(t, "d", flat.Description)
	assert.Equal(t, "a", flat.RangeAnnotation)
	assert.Equal(t, StatusFailed, flat.Status)
	assert.True(t, flat.Warning)
	assert.Equal(t, "root.ref", flat.Resource) // root parent reference
	assert.Equal(t, "main.tf", flat.Location.Filename)
	assert.Equal(t, 5, flat.Location.StartLine)
	assert.Equal(t, 6, flat.Location.EndLine)
	// occurrences walk the parent chain
	require.Len(t, flat.Occurrences, 1)
	assert.Equal(t, "root.ref", flat.Occurrences[0].Resource)

	// Results.Flatten maps over all
	results := Results{r}
	assert.Len(t, results.Flatten(), 1)
}

func TestResultOccurrences(t *testing.T) {
	leaf := misscanTypes.NewMetadata(
		misscanTypes.NewRange("f.tf", 9, 9, "", nil), "leaf")
	mid := misscanTypes.NewMetadata(
		misscanTypes.NewRange("f.tf", 5, 8, "", nil), "mid")
	root := misscanTypes.NewMetadata(
		misscanTypes.NewRange("f.tf", 1, 10, "", nil), "root")
	leaf.SetParentPtr(&mid)
	mid.SetParentPtr(&root)

	r := Result{metadata: leaf}
	occs := r.Occurrences()
	require.Len(t, occs, 2)
	assert.Equal(t, "mid", occs[0].Resource)
	assert.Equal(t, "root", occs[1].Resource)

	// no parents -> none
	assert.Empty(t, (&Result{}).Occurrences())
}

func TestResultPaths(t *testing.T) {
	r := &Result{}

	// unmanaged metadata -> empty absolute, absolute for relative
	unmanaged := misscanTypes.NewUnmanagedMetadata()
	assert.Equal(t, "", r.AbsolutePath("/root", unmanaged))
	assert.Equal(t, "", r.RelativePathTo("/root", "/out", unmanaged))

	// plain local file joins fsRoot
	meta := misscanTypes.NewMetadata(
		misscanTypes.NewRange("dir/main.tf", 1, 1, "", nil), "ref")
	assert.Equal(t, "/root/dir/main.tf", r.AbsolutePath("/root", meta))
	// fsRoot with trailing colon gets a slash appended; filepath.Join
	// normalises the double slash in the scheme
	assert.Equal(t, "s3:/bucket:/dir/main.tf", r.AbsolutePath("s3://bucket:", meta))

	// non-dot source prefix returns the joined filename
	remote := misscanTypes.NewMetadata(
		misscanTypes.NewRange("main.tf", 1, 1, "s3://bucket", nil), "ref")
	assert.Equal(t, "s3:/bucket/main.tf", r.AbsolutePath("/root", remote))
	assert.Equal(t, "s3:/bucket/main.tf", r.RelativePathTo("/root", "/out", remote))

	// local filename not under fsRoot -> falls back to absolute path
	assert.Equal(t, "/root/dir/main.tf", r.RelativePathTo("/root", "/out", meta))
}
