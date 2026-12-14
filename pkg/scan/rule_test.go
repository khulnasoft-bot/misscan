package scan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/khulnasoft-lab/misscan/pkg/providers"
	"github.com/khulnasoft-lab/misscan/pkg/severity"
	"github.com/khulnasoft-lab/misscan/pkg/state"
)

func testRule() Rule {
	return Rule{
		AVDID:     "AVD-AWS-0001",
		Aliases:   []string{"AVD-old-1", "legacy-id"},
		ShortCode: "s3-bucket-encryption",
		Provider:  providers.AWSProvider,
		Service:   "s3",
		Severity:  severity.High,
	}
}

func TestRuleHasID(t *testing.T) {
	r := testRule()
	assert.True(t, r.HasID("AVD-AWS-0001"))  // AVDID
	assert.True(t, r.HasID(r.LongID()))      // long ID
	assert.True(t, r.HasID("AVD-old-1"))     // alias
	assert.True(t, r.HasID("legacy-id"))     // alias
	assert.False(t, r.HasID("AVD-AWS-9999")) // unknown
}

func TestRuleLongID(t *testing.T) {
	r := testRule()
	assert.Equal(t, "aws-s3-s3-bucket-encryption", r.LongID())
}

func TestRuleDisplayNames(t *testing.T) {
	r := testRule()
	assert.Equal(t, "S3", r.ServiceDisplayName())
	assert.Equal(t, "S3 Bucket Encryption", r.ShortCodeDisplayName())
}

func TestRuleCanCheck(t *testing.T) {
	r := testRule()
	assert.False(t, r.CanCheck())

	r.Check = func(s *state.State) Results { return nil }
	assert.True(t, r.CanCheck())
}

func TestRuleEvaluate(t *testing.T) {
	r := testRule()

	// no check function -> nil results
	assert.Nil(t, r.Evaluate(nil))

	// check results get the rule attached
	r.Check = func(s *state.State) Results {
		return Results{{}}
	}
	results := r.Evaluate(nil)
	require.Len(t, results, 1)
	assert.Equal(t, r.AVDID, results[0].Rule().AVDID)
}

func TestNicify(t *testing.T) {
	// NOTE: cases.Title runs after acronym/special replacement and
	// lowercases the substituted capitals, so "DynamoDB" renders as
	// "Dynamodb". These expectations document current behaviour.
	cases := map[string]string{
		"s3":             "S3",
		"ec2-instance":   "Ec2 Instance",
		"elb-ssl-policy": "Elb Ssl Policy",
		"dynamodb-table": "Dynamodb Table",
		"mysql-db":       "Mysql Db",
		"vpc-flow-log":   "Vpc Flow Log",
		"":               "",
	}
	for in, want := range cases {
		r := Rule{Service: in}
		assert.Equal(t, want, r.ServiceDisplayName(), "input %q", in)
	}
}
