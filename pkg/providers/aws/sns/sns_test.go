package sns

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestNewTopic(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	arn := "arn:aws:sns:us-east-1:123456789012:my-topic"

	topic := NewTopic(arn, meta)

	assert.Equal(t, meta, topic.Metadata)
	assert.Equal(t, arn, topic.ARN.Value())
	// encryption defaults to empty KMS key
	assert.True(t, topic.Encryption.KMSKeyID.IsEmpty())
}
