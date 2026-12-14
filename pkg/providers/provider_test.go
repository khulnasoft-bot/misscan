package providers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProviderDisplayName(t *testing.T) {
	cases := map[Provider]string{
		AWSProvider:          "AWS",
		AzureProvider:        "Azure",
		CustomProvider:       "Custom",
		DigitalOceanProvider: "Digital Ocean",
		GeneralProvider:      "General",
		GitHubProvider:       "GitHub",
		GoogleProvider:       "Google",
		KubernetesProvider:   "Kubernetes",
		OracleProvider:       "Oracle",
		OpenStackProvider:    "OpenStack",
		NifcloudProvider:     "Nifcloud",
		CloudStackProvider:   "Cloudstack",
		UnknownProvider:      "",
	}
	for p, want := range cases {
		assert.Equal(t, want, p.DisplayName(), "provider %q", p)
	}
}

func TestProviderConstName(t *testing.T) {
	assert.Equal(t, "DigitalOcean", DigitalOceanProvider.ConstName())
	assert.Equal(t, "AWS", AWSProvider.ConstName())
	assert.Equal(t, "", UnknownProvider.ConstName())
}

func TestRuleProviderToString(t *testing.T) {
	assert.Equal(t, "AWS", RuleProviderToString(AWSProvider))
	assert.Equal(t, "", RuleProviderToString(UnknownProvider))
}
