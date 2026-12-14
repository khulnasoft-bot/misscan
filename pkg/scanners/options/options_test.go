package options

import (
	"bytes"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/khulnasoft-lab/misscan/pkg/framework"
)

type mockScanner struct {
	debugWriter       io.Writer
	traceWriter       io.Writer
	perResultTracing  bool
	policyDirs        []string
	dataDirs          []string
	policyNamespaces  []string
	skipRequiredCheck bool
	policyReaders     []io.Reader
	policyFS          fs.FS
	dataFS            fs.FS
	useEmbeddedPol    bool
	frameworks        []framework.Framework
	spec              string
	regoOnly          bool
	regoErrorLimit    int
	useEmbeddedLibs   bool
}

func (m *mockScanner) SetDebugWriter(w io.Writer)            { m.debugWriter = w }
func (m *mockScanner) SetTraceWriter(w io.Writer)            { m.traceWriter = w }
func (m *mockScanner) SetPerResultTracingEnabled(b bool)     { m.perResultTracing = b }
func (m *mockScanner) SetPolicyDirs(p ...string)             { m.policyDirs = p }
func (m *mockScanner) SetDataDirs(p ...string)               { m.dataDirs = p }
func (m *mockScanner) SetPolicyNamespaces(n ...string)       { m.policyNamespaces = n }
func (m *mockScanner) SetSkipRequiredCheck(b bool)           { m.skipRequiredCheck = b }
func (m *mockScanner) SetPolicyReaders(r []io.Reader)        { m.policyReaders = r }
func (m *mockScanner) SetPolicyFilesystem(f fs.FS)           { m.policyFS = f }
func (m *mockScanner) SetDataFilesystem(f fs.FS)             { m.dataFS = f }
func (m *mockScanner) SetUseEmbeddedPolicies(b bool)         { m.useEmbeddedPol = b }
func (m *mockScanner) SetFrameworks(f []framework.Framework) { m.frameworks = f }
func (m *mockScanner) SetSpec(s string)                      { m.spec = s }
func (m *mockScanner) SetRegoOnly(b bool)                    { m.regoOnly = b }
func (m *mockScanner) SetRegoErrorLimit(i int)               { m.regoErrorLimit = i }
func (m *mockScanner) SetUseEmbeddedLibraries(b bool)        { m.useEmbeddedLibs = b }

type mockParser struct {
	debugWriter       io.Writer
	skipRequiredCheck bool
}

func (m *mockParser) SetDebugWriter(w io.Writer)  { m.debugWriter = w }
func (m *mockParser) SetSkipRequiredCheck(b bool) { m.skipRequiredCheck = b }

func TestScannerOptions(t *testing.T) {
	s := &mockScanner{}
	var debugBuf, traceBuf bytes.Buffer
	reader := bytes.NewBufferString("policy")
	policyFS := fstest.MapFS{"policy.rego": {Data: []byte("package test")}}
	dataFS := fstest.MapFS{"data.json": {Data: []byte("{}")}}

	opts := []ScannerOption{
		ScannerWithFrameworks(framework.Default, framework.CIS_AWS_1_2),
		ScannerWithSpec("aws-cis-1.2"),
		ScannerWithPolicyReader(reader),
		ScannerWithDebug(&debugBuf),
		ScannerWithEmbeddedPolicies(true),
		ScannerWithEmbeddedLibraries(false),
		ScannerWithTrace(&traceBuf),
		ScannerWithPerResultTracing(true),
		ScannerWithPolicyDirs("/policies", "/more"),
		ScannerWithDataDirs("/data"),
		ScannerWithPolicyNamespaces("user", "builtin"),
		ScannerWithSkipRequiredCheck(true),
		ScannerWithPolicyFilesystem(policyFS),
		ScannerWithDataFilesystem(dataFS),
		ScannerWithRegoOnly(true),
		ScannerWithRegoErrorLimits(42),
	}
	for _, opt := range opts {
		opt(s)
	}

	assert.Equal(t, []framework.Framework{framework.Default, framework.CIS_AWS_1_2}, s.frameworks)
	assert.Equal(t, "aws-cis-1.2", s.spec)
	require.Len(t, s.policyReaders, 1)
	assert.Same(t, &debugBuf, s.debugWriter)
	assert.True(t, s.useEmbeddedPol)
	assert.False(t, s.useEmbeddedLibs)
	assert.Same(t, &traceBuf, s.traceWriter)
	assert.True(t, s.perResultTracing)
	assert.Equal(t, []string{"/policies", "/more"}, s.policyDirs)
	assert.Equal(t, []string{"/data"}, s.dataDirs)
	assert.Equal(t, []string{"user", "builtin"}, s.policyNamespaces)
	assert.True(t, s.skipRequiredCheck)
	assert.Equal(t, policyFS, s.policyFS)
	assert.Equal(t, dataFS, s.dataFS)
	assert.True(t, s.regoOnly)
	assert.Equal(t, 42, s.regoErrorLimit)
}

func TestParserOptions(t *testing.T) {
	p := &mockParser{}
	var buf bytes.Buffer

	ParserWithSkipRequiredCheck(true)(p)
	ParserWithDebug(&buf)(p)

	assert.True(t, p.skipRequiredCheck)
	assert.Same(t, &buf, p.debugWriter)
}
