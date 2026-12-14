package cloudwatch

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestGetLogGroupByArn(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	w := CloudWatch{LogGroups: []LogGroup{
		{Arn: misscanTypes.String("arn:aws:logs:us-east-1:1:log-group:a", meta)},
		{Arn: misscanTypes.String("arn:aws:logs:us-east-1:1:log-group:b", meta)},
	}}

	found := w.GetLogGroupByArn("arn:aws:logs:us-east-1:1:log-group:b")
	assert.NotNil(t, found)
	assert.Equal(t, "arn:aws:logs:us-east-1:1:log-group:b", found.Arn.Value())

	assert.Nil(t, w.GetLogGroupByArn("arn:aws:logs:us-east-1:1:log-group:missing"))
}

func TestGetAlarmByMetricName(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()
	w := CloudWatch{Alarms: []Alarm{
		{MetricName: misscanTypes.String("CPUUtilization", meta)},
		{MetricName: misscanTypes.String("NetworkIn", meta)},
	}}

	found := w.GetAlarmByMetricName("NetworkIn")
	assert.NotNil(t, found)
	assert.Equal(t, "NetworkIn", found.MetricName.Value())

	assert.Nil(t, w.GetAlarmByMetricName("DiskReadOps"))
}
