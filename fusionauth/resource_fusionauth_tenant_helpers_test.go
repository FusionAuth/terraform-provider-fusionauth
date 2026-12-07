package fusionauth

import (
	"testing"

	"github.com/FusionAuth/go-client/pkg/fusionauth"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func Test_buildResourceDataFromTenant_writeOnlySecrets(t *testing.T) {
	tests := []struct {
		name          string
		raw           map[string]interface{}
		wantPassword  string
		wantSecretKey string
	}{
		{
			name:          "plain secrets",
			raw:           map[string]interface{}{},
			wantPassword:  "password",
			wantSecretKey: "secret",
		},
		{
			// The secrets are managed through the write-only arguments, so they must stay out of state.
			name: "write-only secrets",
			raw: map[string]interface{}{
				"email_password_wo_version":     1,
				"captcha_secret_key_wo_version": 1,
			},
			wantPassword:  "",
			wantSecretKey: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, newTenant().Schema, tt.raw)
			tenant := fusionauth.Tenant{
				EmailConfiguration:   fusionauth.EmailConfiguration{Password: "password"},
				CaptchaConfiguration: fusionauth.TenantCaptchaConfiguration{SecretKey: "secret"},
			}
			if diags := buildResourceDataFromTenant(tenant, data); diags.HasError() {
				t.Fatalf("buildResourceDataFromTenant() = %v", diags)
			}
			if got := data.Get("email_configuration.0.password").(string); got != tt.wantPassword {
				t.Fatalf("email_configuration.0.password = %q, want %q", got, tt.wantPassword)
			}
			if got := data.Get("captcha_configuration.0.secret_key").(string); got != tt.wantSecretKey {
				t.Fatalf("captcha_configuration.0.secret_key = %q, want %q", got, tt.wantSecretKey)
			}
		})
	}
}
