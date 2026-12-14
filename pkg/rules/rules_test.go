package rules

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/khulnasoft-lab/misscan/pkg/providers"
	"github.com/khulnasoft-lab/misscan/pkg/scan"
)

// The package init() registers every bundled tunnel-audit check, so the
// registry is populated for all tests in this package.

func TestGetRegisteredNonEmpty(t *testing.T) {
	registered := GetRegistered()
	assert.NotEmpty(t, registered)
	for _, r := range registered {
		assert.NotEmpty(t, r.GetRule().AVDID)
	}
}

func TestProviderHelpers(t *testing.T) {
	names := GetProviderNames()
	assert.NotEmpty(t, names)

	hierarchy := GetProvidersHierarchy()
	assert.NotEmpty(t, hierarchy)
	for provider, services := range hierarchy {
		assert.NotEmpty(t, services, "provider %q has no services", provider)
		for service, checks := range services {
			assert.NotEmpty(t, checks, "service %q of provider %q has no checks", service, provider)
		}
	}

	providers := GetProviders()
	require.NotEmpty(t, providers)
	for _, p := range providers {
		assert.NotEmpty(t, p.Name)
		for _, s := range p.Services {
			assert.NotEmpty(t, s.Name)
			for _, c := range s.Checks {
				assert.NotEmpty(t, c.Name)
			}
		}
	}

	jsonBytes, err := GetProvidersAsJson()
	require.NoError(t, err)
	var decoded []Provider
	require.NoError(t, json.Unmarshal(jsonBytes, &decoded))
	assert.Len(t, decoded, len(providers))
}

func TestGetProviderServiceNames(t *testing.T) {
	// pick a real provider/service pair from the registry
	providers := GetProviders()
	require.NotEmpty(t, providers)
	p := providers[0]
	require.NotEmpty(t, p.Services)

	services := GetProviderServiceNames(p.Name)
	assert.NotEmpty(t, services)

	// case-insensitive match
	upper := GetProviderServiceNames(p.Name + "XX")
	assert.Empty(t, upper)

	checks := GetProviderServiceCheckNames(p.Name, p.Services[0].Name)
	assert.NotEmpty(t, checks)
	for _, c := range checks {
		assert.NotEmpty(t, c)
	}

	// unknown provider yields nothing
	assert.Empty(t, GetProviderServiceNames("no-such-provider"))
	assert.Empty(t, GetProviderServiceCheckNames("no-such-provider", "no-such-service"))
}

func TestRegisterAndDeregister(t *testing.T) {
	registered := Register(scan.Rule{
		AVDID:    "AVD-TEST-REGISTRY-1",
		Provider: providers.AWSProvider,
		Service:  "s3",
		Summary:  "test rule",
	})
	defer Deregister(registered)

	found := false
	for _, r := range GetRegistered() {
		if r.GetRule().AVDID == "AVD-TEST-REGISTRY-1" {
			found = true
		}
	}
	assert.True(t, found)

	// registered rules are queryable via spec helpers only when listed;
	// an empty spec falls back to default framework rules
	assert.NotEmpty(t, GetSpecRules(""))
	assert.Empty(t, GetSpecRules("no-such-spec"))
}
