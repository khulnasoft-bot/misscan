package debug

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogger(t *testing.T) {
	var buf bytes.Buffer

	// nil writer must not panic
	var nilLogger = New(nil, "a")
	nilLogger.Log("hello %s", "world")

	// NOTE: a typed-nil writer (e.g. (*bytes.Buffer)(nil)) slips past the
	// writer == nil check and panics on Write - latent bug, not covered here

	l := New(&buf, "pkg", "sub")
	l.Log("hello %s", "world")

	out := buf.String()
	assert.Contains(t, out, "pkg.sub")
	assert.Contains(t, out, "hello world")
	assert.True(t, strings.HasSuffix(out, "\n"))

	// Extend appends to the prefix chain
	buf.Reset()
	extended := l.Extend("deep")
	extended.Log("nested")
	assert.Contains(t, buf.String(), "pkg.sub.deep")

	// empty prefix joins cleanly
	buf.Reset()
	empty := New(&buf)
	empty.Log("bare")
	assert.Contains(t, buf.String(), "bare")
}

func TestLogSystemInfo(t *testing.T) {
	// nil writer is a no-op
	LogSystemInfo(nil, "1.0.0")

	var buf bytes.Buffer
	LogSystemInfo(&buf, "1.2.3")

	out := buf.String()
	assert.Contains(t, out, "system.info")
	assert.Contains(t, out, "VERSION   1.2.3")
	assert.Contains(t, out, "OS        ")
	assert.Contains(t, out, "ARCH      ")
	assert.Contains(t, out, "GOVERSION ")
	assert.Contains(t, out, "APP       ")
}
