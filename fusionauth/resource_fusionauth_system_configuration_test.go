package fusionauth

import (
	"testing"

	fa "github.com/FusionAuth/go-client/pkg/fusionauth"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestBuildSystemConfigurationRequest_OmitsTrustPolicyWhenUnset(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceSystemConfiguration().Schema, map[string]interface{}{})
	data.SetId("syscfg")

	req := buildSystemConfigurationRequest(data)

	if got := req.SystemConfiguration.TrustedProxyConfiguration.TrustPolicy; got != "" {
		t.Fatalf("trust policy = %q, want empty so the server default applies", got)
	}
}

func TestBuildSystemConfigurationRequest_UsesConfiguredTrustPolicy(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceSystemConfiguration().Schema, map[string]interface{}{
		"trusted_proxy_configuration": []interface{}{
			map[string]interface{}{
				"trust_policy": "All",
			},
		},
	})
	data.SetId("syscfg")

	req := buildSystemConfigurationRequest(data)

	if got, want := req.SystemConfiguration.TrustedProxyConfiguration.TrustPolicy, fa.SystemTrustedProxyConfigurationPolicy_All; got != want {
		t.Fatalf("trust policy = %q, want %q", got, want)
	}
}

func TestBuildSystemConfigurationRequest_KeepsServerTrustPolicyWhenUnset(t *testing.T) {
	data := schema.TestResourceDataRaw(t, resourceSystemConfiguration().Schema, map[string]interface{}{})
	data.SetId("syscfg")
	sc := fa.SystemConfiguration{
		TrustedProxyConfiguration: fa.SystemTrustedProxyConfiguration{
			TrustPolicy: fa.SystemTrustedProxyConfigurationPolicy_OnlyConfigured,
		},
	}
	if diags := buildResourceFromSystemConfiguration(sc, data); diags.HasError() {
		t.Fatalf("buildResourceFromSystemConfiguration returned errors: %v", diags)
	}

	req := buildSystemConfigurationRequest(data)

	if got, want := req.SystemConfiguration.TrustedProxyConfiguration.TrustPolicy, fa.SystemTrustedProxyConfigurationPolicy_OnlyConfigured; got != want {
		t.Fatalf("trust policy = %q, want %q", got, want)
	}
}

func TestGetDefaultSystemConfigurationRequest_OmitsTrustPolicy(t *testing.T) {
	if got := getDefaultSystemConfigurationRequest().SystemConfiguration.TrustedProxyConfiguration.TrustPolicy; got != "" {
		t.Fatalf("trust policy = %q, want empty so a reset applies the server default", got)
	}
}
