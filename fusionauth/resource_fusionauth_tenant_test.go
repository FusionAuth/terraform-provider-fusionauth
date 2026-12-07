package fusionauth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/FusionAuth/go-client/pkg/fusionauth"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/FusionAuth/terraform-provider-fusionauth/fusionauth/testdata"
)

func TestAccFusionauthTenant_basic(t *testing.T) {
	resourceName := randString10()
	themeKey := randString10()
	accessTokenKey := randString10()
	idTokenKey := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)

	// TODO(tenant_test): test property mutation across all fields
	startFromEmail, endFromEmail := "noreply@example.com", "no-reply@example.com"
	startMinimumPasswordAgeSeconds, endMinimumPasswordAgeSeconds := 10, 5
	startMinimumPasswordAgeEnabled, endMinimumPasswordAgeEnabled := true, false

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.68.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				// Test resource create
				Config: testAccTenantResourceBasicConfig(
					resourceName,
					themeKey,
					accessTokenKey,
					idTokenKey,
					startFromEmail,
					startMinimumPasswordAgeSeconds,
					startMinimumPasswordAgeEnabled,
					false,
				),
				Check: testTenantAccTestCheckFuncs(
					tfResourcePath,
					resourceName,
					startFromEmail,
					startMinimumPasswordAgeSeconds,
					startMinimumPasswordAgeEnabled,
					false,
				),
			},
			{
				// Test resource update/state mutate
				Config: testAccTenantResourceBasicConfig(
					resourceName,
					themeKey,
					accessTokenKey,
					idTokenKey,
					endFromEmail,
					endMinimumPasswordAgeSeconds,
					endMinimumPasswordAgeEnabled,
					true,
				),
				Check: testTenantAccTestCheckFuncs(
					tfResourcePath,
					resourceName,
					endFromEmail,
					endMinimumPasswordAgeSeconds,
					endMinimumPasswordAgeEnabled,
					true,
				),
			},
			{
				// Test importing resource into state
				ResourceName:            tfResourcePath,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{},
			},
		},
	})
}
func TestAccFusionauthTenant_baseURL(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.68.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceBaseURLConfig(resourceName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "base_url", "https://auth.example.com"),
				),
			},
		},
	})
}

func testAccTenantResourceBaseURLConfig(resourceName string) string {
	return fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name     = "test-acc-baseurl %[1]s"
  base_url = "https://auth.example.com"
}
`, resourceName)
}

func TestAccFusionauthTenant_secretsWriteOnly(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)
	startPassword, endPassword := randString20(), randString20()
	startSecretKey, endSecretKey := randString20(), randString20()
	secrets := []string{startPassword, endPassword, startSecretKey, endSecretKey}

	// Supplied as ephemeral variables, which can only be passed to write-only arguments.
	t.Setenv("TF_VAR_password_start", startPassword)
	t.Setenv("TF_VAR_password_end", endPassword)
	t.Setenv("TF_VAR_secret_key_start", startSecretKey)
	t.Setenv("TF_VAR_secret_key_end", endSecretKey)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				// Test resource create
				Config: testAccTenantResourceSecretsWriteOnlyConfig(resourceName, "start", "password_start", "secret_key_start", 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					testAccCheckFusionauthTenantSecrets(tfResourcePath, startPassword, startSecretKey),
					resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.enabled", "true"),
					resource.TestCheckNoResourceAttr(tfResourcePath, "email_password_wo"),
					resource.TestCheckNoResourceAttr(tfResourcePath, "captcha_secret_key_wo"),
					resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.password", ""),
					resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.secret_key", ""),
					testAccCheckNoStateValue(tfResourcePath, secrets...),
				),
			},
			{
				// Test resource update without a version change resends the secrets
				Config: testAccTenantResourceSecretsWriteOnlyConfig(resourceName, "end", "password_start", "secret_key_start", 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(tfResourcePath, "name", fmt.Sprintf("test-acc-secrets-wo %s end", resourceName)),
					testAccCheckFusionauthTenantSecrets(tfResourcePath, startPassword, startSecretKey),
					testAccCheckNoStateValue(tfResourcePath, secrets...),
				),
			},
			{
				// Test secret rotation
				Config: testAccTenantResourceSecretsWriteOnlyConfig(resourceName, "end", "password_end", "secret_key_end", 2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantSecrets(tfResourcePath, endPassword, endSecretKey),
					resource.TestCheckResourceAttr(tfResourcePath, "email_password_wo_version", "2"),
					resource.TestCheckResourceAttr(tfResourcePath, "captcha_secret_key_wo_version", "2"),
					resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.password", ""),
					resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.secret_key", ""),
					testAccCheckNoStateValue(tfResourcePath, secrets...),
				),
			},
			{
				// Test importing resource into state. Import can't see the write-only arguments, so the
				// secrets are read into state until the next apply.
				ResourceName:      tfResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"captcha_configuration.0.secret_key",
					"captcha_secret_key_wo_version",
					"email_configuration.0.password",
					"email_password_wo_version",
				},
			},
		},
	})
}

func testAccTenantResourceSecretsWriteOnlyConfig(resourceName, name, passwordVar, secretKeyVar string, version int) string {
	return fmt.Sprintf(`
variable "%[3]s" {
  type      = string
  ephemeral = true
}

variable "%[4]s" {
  type      = string
  ephemeral = true
}

resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-secrets-wo %[1]s %[2]s"

  email_configuration {
    host     = "smtp.example.com"
    port     = 587
    username = "smtp-user"
  }
  email_password_wo         = var.%[3]s
  email_password_wo_version = %[5]d

  # Enabled, so the server refuses a create or update that leaves the secret key out.
  captcha_configuration {
    enabled        = true
    captcha_method = "GoogleRecaptchaV3"
    site_key       = "captcha_site_key"
  }
  captcha_secret_key_wo         = var.%[4]s
  captcha_secret_key_wo_version = %[5]d
}
`, resourceName, name, passwordVar, secretKeyVar, version)
}

// TestAccFusionauthTenant_copyWriteOnlySecrets covers a copy, which takes the source tenant's secrets
// unless the write-only ones are set afterwards.
func TestAccFusionauthTenant_copyWriteOnlySecrets(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.copy_%s", resourceName)
	password, secretKey := randString20(), randString20()

	t.Setenv("TF_VAR_password", password)
	t.Setenv("TF_VAR_secret_key", secretKey)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceCopyWriteOnlySecretsConfig(resourceName, "var.password", "var.secret_key"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantSecrets(tfResourcePath, password, secretKey),
					testAccCheckNoStateValue(tfResourcePath, password, secretKey),
				),
			},
		},
	})
}

// TestAccFusionauthTenant_copyEmptyWriteOnlySecrets covers explicitly empty write-only values on a
// copy, which must clear the copied secrets rather than keep them.
func TestAccFusionauthTenant_copyEmptyWriteOnlySecrets(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.copy_%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceCopyWriteOnlySecretsConfig(resourceName, `""`, `""`),
				Check:  testAccCheckFusionauthTenantSecrets(tfResourcePath, "", ""),
			},
		},
	})
}

func testAccTenantResourceCopyWriteOnlySecretsConfig(resourceName, password, secretKey string) string {
	return fmt.Sprintf(`
variable "password" {
  type      = string
  ephemeral = true
  default   = null
}

variable "secret_key" {
  type      = string
  ephemeral = true
  default   = null
}

resource "fusionauth_tenant" "source_%[1]s" {
  name = "test-acc-copy-source %[1]s"

  email_configuration {
    host     = "smtp.example.com"
    port     = 587
    username = "smtp-user"
    password = "source-password"
  }

  captcha_configuration {
    captcha_method = "GoogleRecaptchaV3"
    site_key       = "captcha_site_key"
    secret_key     = "source-secret-key"
  }
}

resource "fusionauth_tenant" "copy_%[1]s" {
  name             = "test-acc-copy %[1]s"
  source_tenant_id = fusionauth_tenant.source_%[1]s.id

  email_configuration {
    host     = "smtp.example.com"
    port     = 587
    username = "smtp-user"
  }
  email_password_wo         = %[2]s
  email_password_wo_version = 1

  captcha_configuration {
    captcha_method = "GoogleRecaptchaV3"
    site_key       = "captcha_site_key"
  }
  captcha_secret_key_wo         = %[3]s
  captcha_secret_key_wo_version = 1
}
`, resourceName, password, secretKey)
}

// TestAccFusionauthTenant_outOfBandSecretsKept covers secrets set outside Terraform with ignore_changes,
// which survive an unrelated update only because Read keeps them in state.
func TestAccFusionauthTenant_outOfBandSecretsKept(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)
	password, secretKey := randString20(), randString20()

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceOutOfBandSecretsConfig(resourceName, "start"),
				Check:  testAccSetFusionauthTenantSecrets(tfResourcePath, password, secretKey),
			},
			{
				// Test an unrelated update keeps the secrets
				Config: testAccTenantResourceOutOfBandSecretsConfig(resourceName, "end"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(tfResourcePath, "name", fmt.Sprintf("test-acc-secrets-oob %s end", resourceName)),
					testAccCheckFusionauthTenantSecrets(tfResourcePath, password, secretKey),
				),
			},
		},
	})
}

func testAccTenantResourceOutOfBandSecretsConfig(resourceName, name string) string {
	return fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-secrets-oob %[1]s %[2]s"

  email_configuration {
    host     = "smtp.example.com"
    port     = 587
    username = "smtp-user"
  }

  captcha_configuration {
    captcha_method = "GoogleRecaptchaV3"
    site_key       = "captcha_site_key"
  }

  lifecycle {
    ignore_changes = [email_configuration[0].password, captcha_configuration[0].secret_key]
  }
}
`, resourceName, name)
}

// testAccSetFusionauthTenantSecrets sets the secrets directly in FusionAuth, as an admin would in the UI.
func testAccSetFusionauthTenantSecrets(resourceName, password, secretKey string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		faClient := fusionauthClient()
		tenant, faErrs, err := faClient.RetrieveTenant(rs.Primary.ID)
		if errs := checkFusionauthErrors(faErrs, err); errs != nil {
			return errs
		}

		tenant.Tenant.EmailConfiguration.Password = password
		tenant.Tenant.CaptchaConfiguration.SecretKey = secretKey
		_, faErrs, err = faClient.UpdateTenant(rs.Primary.ID, fusionauth.TenantRequest{Tenant: tenant.Tenant})

		return checkFusionauthErrors(faErrs, err)
	}
}

// testAccCheckFusionauthTenantSecrets compares the secrets held by FusionAuth, for when they are kept
// out of state.
func testAccCheckFusionauthTenantSecrets(resourceName, wantPassword, wantSecretKey string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		faClient := fusionauthClient()
		tenant, faErrs, err := faClient.RetrieveTenant(rs.Primary.ID)
		if errs := checkFusionauthErrors(faErrs, err); errs != nil {
			return errs
		}

		if got := tenant.Tenant.EmailConfiguration.Password; got != wantPassword {
			return fmt.Errorf("email password = %q, want %q", got, wantPassword)
		}
		if got := tenant.Tenant.CaptchaConfiguration.SecretKey; got != wantSecretKey {
			return fmt.Errorf("captcha secret key = %q, want %q", got, wantSecretKey)
		}

		return nil
	}
}

// TestAccFusionauthTenant_intelligentMFA covers the FusionAuth 1.68.0 Intelligent MFA fields; skips on older servers.
func TestAccFusionauthTenant_intelligentMFA(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.68.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceIntelligentMFAConfig(resourceName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.login_policy", "ChallengeOnHighRisk"),
					resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.debug", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "client_risk_configuration.0.enabled", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "client_risk_configuration.0.bot_detected", "false"),
					resource.TestCheckResourceAttr(tfResourcePath, "client_risk_configuration.0.impossible_travel", "true"),
				),
			},
			{
				// Partial block (only enabled set): omitted signals must default to true, not false (regression guard).
				Config: testAccTenantResourceIntelligentMFAPartialConfig(resourceName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "client_risk_configuration.0.enabled", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "client_risk_configuration.0.bot_detected", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "client_risk_configuration.0.untrusted_device", "true"),
				),
			},
		},
	})
}

func testAccTenantResourceIntelligentMFAConfig(resourceName string) string {
	return fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-imfa %[1]s"

  multi_factor_configuration {
    login_policy = "ChallengeOnHighRisk"
    debug        = true

    authenticator {
      enabled = true
    }
  }

  client_risk_configuration {
    enabled                = true
    blocklisted_ip         = true
    bot_detected           = false
    dormant_account        = true
    dormant_password       = true
    impossible_travel      = true
    recent_identity_change = true
    recent_password_change = true
    suspicious_user_agent  = true
    unrecognized_device    = true
    untrusted_device       = true
  }
}
`, resourceName)
}

func testAccTenantResourceIntelligentMFAPartialConfig(resourceName string) string {
	return fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-imfa %[1]s"

  client_risk_configuration {
    enabled = true
  }
}
`, resourceName)
}

// TestAccFusionauthTenant_tokenExchange covers the FusionAuth 1.70.0 token exchange configuration;
// skips on older servers.
func TestAccFusionauthTenant_tokenExchange(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.70.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceTokenExchangeConfig(resourceName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.enabled", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.debug", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.max_claim_depth", "5"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.policy_engine", "LAMBDA"),
					resource.TestCheckResourceAttrPair(tfResourcePath, "token_exchange_configuration.0.policy_engine_lambda_id", fmt.Sprintf("fusionauth_lambda.policy_%s", resourceName), "id"),
					resource.TestCheckResourceAttrPair(tfResourcePath, "token_exchange_configuration.0.populate_lambda_id", fmt.Sprintf("fusionauth_lambda.populate_%s", resourceName), "id"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.allowed_issuers.#", "2"),
					resource.TestCheckTypeSetElemAttr(tfResourcePath, "token_exchange_configuration.0.allowed_issuers.*", "https://issuer.example.com"),
					resource.TestCheckTypeSetElemAttr(tfResourcePath, "token_exchange_configuration.0.allowed_issuers.*", "http://localhost:9000"),
					resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
						"event":            "token.exchange",
						"enabled":          "true",
						"transaction_type": "Any",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
						"event":            "token.exchange.complete",
						"enabled":          "true",
						"transaction_type": "None",
					}),
				),
			},
			{
				// Partial block: omitted fields must fall back to the server defaults (max_claim_depth 2, not 0).
				Config: testAccTenantResourceTokenExchangePartialConfig(resourceName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.enabled", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.debug", "false"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.max_claim_depth", "2"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.policy_engine", "ENTITY"),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.policy_engine_lambda_id", ""),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.populate_lambda_id", ""),
					resource.TestCheckResourceAttr(tfResourcePath, "token_exchange_configuration.0.allowed_issuers.#", "0"),
				),
			},
		},
	})
}

func testAccTenantResourceTokenExchangeConfig(resourceName string) string {
	return testAccTenantTokenExchangeLambdasConfig(resourceName) + fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-token-exchange %[1]s"

  event_configuration {
    event            = "token.exchange"
    enabled          = true
    transaction_type = "Any"
  }
  event_configuration {
    event            = "token.exchange.complete"
    enabled          = true
    transaction_type = "None"
  }

  token_exchange_configuration {
    enabled                 = true
    allowed_issuers         = ["https://issuer.example.com", "http://localhost:9000"]
    debug                   = true
    max_claim_depth         = 5
    policy_engine           = "LAMBDA"
    policy_engine_lambda_id = fusionauth_lambda.policy_%[1]s.id
    populate_lambda_id      = fusionauth_lambda.populate_%[1]s.id
  }
}
`, resourceName)
}

func testAccTenantTokenExchangeLambdasConfig(resourceName string) string {
	return fmt.Sprintf(`
resource "fusionauth_lambda" "policy_%[1]s" {
  name = "test-acc-token-exchange-policy %[1]s"
  type = "TokenExchangePolicy"
  body = <<EOT
function policy(result, exchange, context) {
  result.decision = 'DENY';
}
EOT
}

resource "fusionauth_lambda" "populate_%[1]s" {
  name = "test-acc-token-exchange-populate %[1]s"
  type = "TokenExchangePopulate"
  body = <<EOT
function populate(jwt, exchange, context) {
}
EOT
}
`, resourceName)
}

// testAccTenantResourceTokenExchangePartialConfig keeps the lambdas so Terraform doesn't delete them
// before the tenant update releases them, which FusionAuth refuses.
func testAccTenantResourceTokenExchangePartialConfig(resourceName string) string {
	return testAccTenantTokenExchangeLambdasConfig(resourceName) + fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-token-exchange %[1]s"

  token_exchange_configuration {
    enabled       = true
    policy_engine = "ENTITY"
  }
}
`, resourceName)
}

// TestAccFusionauthTenant_cimd covers the FusionAuth 1.70.0 CIMD rate limit and events; skips on older servers.
func TestAccFusionauthTenant_cimd(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.70.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceCIMDConfig(resourceName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.cimd_client_registration.0.enabled", "true"),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.cimd_client_registration.0.limit", "7"),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.cimd_client_registration.0.time_period_in_seconds", "120"),
					// A partial block keeps the schema defaults for the omitted fields.
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.failed_login.0.limit", "5"),
					resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
						"event":            "cimd.registration.success",
						"enabled":          "true",
						"transaction_type": "None",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
						"event":            "cimd.registration.failed",
						"enabled":          "true",
						"transaction_type": "None",
					}),
				),
			},
		},
	})
}

func testAccTenantResourceCIMDConfig(resourceName string) string {
	return fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-cimd %[1]s"

  event_configuration {
    event            = "cimd.registration.success"
    enabled          = true
    transaction_type = "None"
  }
  event_configuration {
    event            = "cimd.registration.failed"
    enabled          = true
    transaction_type = "None"
  }

  rate_limit_configuration {
    cimd_client_registration {
      enabled                = true
      limit                  = 7
      time_period_in_seconds = 120
    }
    failed_login {
      enabled = true
    }
  }
}
`, resourceName)
}

// TestAccFusionauthTenant_passwordlessLoginAndAndroidOrigins covers the FusionAuth 1.71.0 passwordless login
// rate limit and WebAuthn allowed origins; skips on older servers.
func TestAccFusionauthTenant_passwordlessLoginAndAndroidOrigins(t *testing.T) {
	resourceName := randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)
	firstHash, secondHash := sha256.Sum256([]byte("first")), sha256.Sum256([]byte("second"))
	firstOrigin := "android:apk-key-hash:" + base64.RawURLEncoding.EncodeToString(firstHash[:])
	secondOrigin := "android:apk-key-hash:" + base64.RawURLEncoding.EncodeToString(secondHash[:])

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.71.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourcePasswordlessLoginAndAndroidOriginsConfig(resourceName, testAccAllowedOrigins(firstOrigin, secondOrigin), ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.passwordless_login.0.enabled", "true"),
					// A partial block keeps the schema defaults for the omitted fields.
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.passwordless_login.0.limit", "5"),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.passwordless_login.0.time_period_in_seconds", "60"),
					resource.TestCheckResourceAttr(tfResourcePath, "webauthn_configuration.0.allowed_origins.#", "2"),
					resource.TestCheckTypeSetElemAttr(tfResourcePath, "webauthn_configuration.0.allowed_origins.*", firstOrigin),
					resource.TestCheckTypeSetElemAttr(tfResourcePath, "webauthn_configuration.0.allowed_origins.*", secondOrigin),
				),
			},
			{
				Config: testAccTenantResourcePasswordlessLoginAndAndroidOriginsConfig(resourceName, testAccAllowedOrigins(secondOrigin), `
      limit                  = 3
      time_period_in_seconds = 300`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.passwordless_login.0.limit", "3"),
					resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.passwordless_login.0.time_period_in_seconds", "300"),
					resource.TestCheckResourceAttr(tfResourcePath, "webauthn_configuration.0.allowed_origins.#", "1"),
					resource.TestCheckTypeSetElemAttr(tfResourcePath, "webauthn_configuration.0.allowed_origins.*", secondOrigin),
				),
			},
			{
				// Omitting the last origin must clear it on the server; go-client omits an empty allowedOrigins.
				Config: testAccTenantResourcePasswordlessLoginAndAndroidOriginsConfig(resourceName, "", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "webauthn_configuration.0.allowed_origins.#", "0"),
					testAccCheckFusionauthTenantAllowedOrigins(tfResourcePath, 0),
				),
			},
		},
	})
}

// testAccAllowedOrigins renders an allowed_origins line for the WebAuthn config.
func testAccAllowedOrigins(origins ...string) string {
	return "\n    allowed_origins  = [\"" + strings.Join(origins, `", "`) + "\"]"
}

func testAccTenantResourcePasswordlessLoginAndAndroidOriginsConfig(resourceName, origins, passwordlessLogin string) string {
	return fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-passwordless-login %[1]s"

  rate_limit_configuration {
    passwordless_login {
      enabled = true%[3]s
    }
  }

  webauthn_configuration {
    enabled          = true
    relying_party_id = "example.com"%[2]s
  }
}
`, resourceName, origins, passwordlessLogin)
}

// testAccCheckFusionauthTenantAllowedOrigins checks the WebAuthn allowed origins count on the server, not in state.
func testAccCheckFusionauthTenantAllowedOrigins(resourceName string, want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		faClient := fusionauthClient()
		tenant, faErrs, err := faClient.RetrieveTenant(rs.Primary.ID)
		if errs := checkFusionauthErrors(faErrs, err); errs != nil {
			return errs
		}

		if got := len(tenant.Tenant.WebAuthnConfiguration.AllowedOrigins); got != want {
			return fmt.Errorf("server has %d allowed origins, want %d: %v", got, want, tenant.Tenant.WebAuthnConfiguration.AllowedOrigins)
		}

		return nil
	}
}

// TestAccFusionauthTenant_verificationKeyIds covers the FusionAuth 1.69.0 JWT verification key
// lists; skips on older servers.
func TestAccFusionauthTenant_verificationKeyIds(t *testing.T) {
	resourceName := randString10()
	firstKey, secondKey := randString10(), randString10()
	tfResourcePath := fmt.Sprintf("fusionauth_tenant.test_%s", resourceName)
	firstKeyPath := fmt.Sprintf("fusionauth_key.test_%s", firstKey)
	secondKeyPath := fmt.Sprintf("fusionauth_key.test_%s", secondKey)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t); skipIfFusionAuthBelow(t, "1.69.0") },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFusionauthTenantDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccTenantResourceVerificationKeyIDsConfig(resourceName, firstKey, secondKey, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.access_token_verification_key_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(tfResourcePath, "jwt_configuration.0.access_token_verification_key_ids.*", firstKeyPath, "id"),
					resource.TestCheckTypeSetElemAttrPair(tfResourcePath, "jwt_configuration.0.access_token_verification_key_ids.*", secondKeyPath, "id"),
					resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.id_token_verification_key_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(tfResourcePath, "jwt_configuration.0.id_token_verification_key_ids.*", firstKeyPath, "id"),
				),
			},
			{
				// Rotate off the first key on both lists.
				Config: testAccTenantResourceVerificationKeyIDsConfig(resourceName, firstKey, secondKey, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFusionauthTenantExists(tfResourcePath),
					resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.access_token_verification_key_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(tfResourcePath, "jwt_configuration.0.access_token_verification_key_ids.*", secondKeyPath, "id"),
					resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.id_token_verification_key_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(tfResourcePath, "jwt_configuration.0.id_token_verification_key_ids.*", secondKeyPath, "id"),
				),
			},
		},
	})
}

// testAccTenantResourceVerificationKeyIDsConfig returns terraform configuration for a tenant that
// trusts additional JWT verification keys. The signing keys are left computed, so the trusted keys
// are always keys the tenant doesn't already sign with.
func testAccTenantResourceVerificationKeyIDsConfig(resourceName, firstKey, secondKey string, rotated bool) string {
	accessTokenKeys := fmt.Sprintf("[fusionauth_key.test_%s.id, fusionauth_key.test_%s.id]", firstKey, secondKey)
	idTokenKeys := fmt.Sprintf("[fusionauth_key.test_%s.id]", firstKey)
	if rotated {
		accessTokenKeys = fmt.Sprintf("[fusionauth_key.test_%s.id]", secondKey)
		idTokenKeys = fmt.Sprintf("[fusionauth_key.test_%s.id]", secondKey)
	}

	return testKeyConfig(firstKey, "") +
		testKeyConfig(secondKey, "") +
		fmt.Sprintf(`
resource "fusionauth_tenant" "test_%[1]s" {
  name = "test-acc-verifykeys %[1]s"

  jwt_configuration {
    access_token_verification_key_ids = %[2]s
    id_token_verification_key_ids     = %[3]s
  }
}
`, resourceName, accessTokenKeys, idTokenKeys)
}

// testTenantAccTestCheckFuncs abstracts the test case setup required between
// create and update testing.
func testTenantAccTestCheckFuncs(
	tfResourcePath string,
	resourceName string,
	fromEmail string,
	minimumPasswordAgeSeconds int,
	minimumPasswordAgeEnabled bool,
	genericConnectorIncluded bool,
) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		testAccCheckFusionauthTenantExists(tfResourcePath),
		resource.TestCheckResourceAttrSet(tfResourcePath, "tenant_id"),

		// connector policies
		testAccCheckConnectorPolicies(tfResourcePath, genericConnectorIncluded),

		// user data
		testCheckResourceAttrJSON(tfResourcePath, "data", `{"user":"data","lives":"here"}`),

		// email_configuration
		testAccCheckEmailConfigurationAdditionalHeaders(tfResourcePath),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.default_from_name", "noreply"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.default_from_email", fromEmail),
		// resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.forgot_password_email_template_id", "UUID"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.host", "smtp.example.com"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.password", "s3cureP@ssw0rd"),
		// resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.passwordless_email_template_id", "UUID"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.port", "587"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.properties", "property=sold"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.security", "TLS"),
		// resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.set_password_email_template_id", "UUID"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.unverified.0.allow_email_change_when_gated", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.unverified.0.behavior", "Gated"),

		// event_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "event_configuration.#", "5"),
		resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
			"event":            "user.delete",
			"enabled":          "true",
			"transaction_type": "None",
		}),
		resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
			"event":            "user.create",
			"enabled":          "true",
			"transaction_type": "SuperMajority",
		}),
		resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
			"event":            "user.two-factor.challenge",
			"enabled":          "true",
			"transaction_type": "None",
		}),
		resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
			"event":            "user.two-factor.success",
			"enabled":          "true",
			"transaction_type": "None",
		}),
		resource.TestCheckTypeSetElemNestedAttrs(tfResourcePath, "event_configuration.*", map[string]string{
			"event":            "user.two-factor.failed-attempt",
			"enabled":          "false",
			"transaction_type": "None",
		}),

		// external_identifier_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.authorization_grant_id_time_to_live_in_seconds", "30"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.change_password_id_generator.0.length", "32"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.change_password_id_generator.0.type", "randomBytes"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.change_password_id_time_to_live_in_seconds", "600"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.device_code_time_to_live_in_seconds", "1800"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.device_user_code_id_generator.0.length", "6"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.device_user_code_id_generator.0.type", "randomAlphaNumeric"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.email_verification_id_generator.0.length", "32"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.email_verification_id_generator.0.type", "randomBytes"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.email_verification_one_time_code_generator.0.length", "6"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.email_verification_one_time_code_generator.0.type", "randomAlphaNumeric"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.email_verification_id_time_to_live_in_seconds", "86400"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.external_authentication_id_time_to_live_in_seconds", "300"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.login_intent_time_to_live_in_seconds", "3600"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.one_time_password_time_to_live_in_seconds", "60"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.passwordless_login_generator.0.length", "32"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.passwordless_login_generator.0.type", "randomBytes"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.passwordless_login_time_to_live_in_seconds", "600"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.registration_verification_id_generator.0.length", "32"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.registration_verification_id_generator.0.type", "randomBytes"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.registration_verification_one_time_code_generator.0.length", "6"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.registration_verification_one_time_code_generator.0.type", "randomAlphaNumeric"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.registration_verification_id_time_to_live_in_seconds", "86400"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.saml_v2_authn_request_id_ttl_seconds", "300"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.setup_password_id_generator.0.length", "32"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.setup_password_id_generator.0.type", "randomBytes"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.setup_password_id_time_to_live_in_seconds", "86400"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.two_factor_one_time_code_id_generator.0.length", "8"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.two_factor_one_time_code_id_generator.0.type", "randomDigits"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.two_factor_id_time_to_live_in_seconds", "300"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.two_factor_one_time_code_id_time_to_live_in_seconds", "60"),
		resource.TestCheckResourceAttr(tfResourcePath, "external_identifier_configuration.0.two_factor_trust_id_time_to_live_in_seconds", "2592000"),

		// failed_authentication_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.action_duration", "1"),
		resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.action_duration_unit", "DAYS"),
		resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.reset_count_in_seconds", "600"),
		resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.too_many_attempts", "3"),
		resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.action_cancel_policy_on_password_reset", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.email_user", "true"),
		// resource.TestCheckResourceAttr(tfResourcePath, "failed_authentication_configuration.0.user_action_id", "UUID"),

		// family_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.allow_child_registrations", "false"),
		// resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.#confirm_child_email_template_id", "UUID"),
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.delete_orphaned_accounts", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.delete_orphaned_accounts_days", "60"),
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.enabled", "true"),
		// resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.#family_request_email_template_id", "UUID"),
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.maximum_child_age", "14"),
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.minimum_owner_age", "18"),
		resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.parent_email_required", "false"),
		// resource.TestCheckResourceAttr(tfResourcePath, "family_configuration.0.#parent_registration_email_template_id", "UUID"),

		// form_configuration
		// resource.TestCheckResourceAttr(tfResourcePath, "form_configuration.0.admin_user_form_id", "UUID"),

		resource.TestCheckResourceAttr(tfResourcePath, "http_session_max_inactive_interval", "3400"),
		resource.TestCheckResourceAttr(tfResourcePath, "issuer", "https://example.com"),

		// jwt_configuration
		resource.TestCheckResourceAttrSet(tfResourcePath, "jwt_configuration.0.access_token_key_id"),
		resource.TestCheckResourceAttrSet(tfResourcePath, "jwt_configuration.0.id_token_key_id"),
		resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.time_to_live_in_seconds", "3600"),
		resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.refresh_token_sliding_window_maximum_time_to_live_in_minutes", "43200"),
		resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.refresh_token_time_to_live_in_minutes", "43200"),
		resource.TestCheckResourceAttr(tfResourcePath, "jwt_configuration.0.refresh_token_expiration_policy", "SlidingWindowWithMaximumLifetime"),

		// login_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "login_configuration.0.require_authentication", "true"),

		resource.TestCheckResourceAttr(tfResourcePath, "logout_url", "https://example.com/signed-out"),

		// maximum_password_age
		resource.TestCheckResourceAttr(tfResourcePath, "maximum_password_age.0.days", "90"),
		resource.TestCheckResourceAttr(tfResourcePath, "maximum_password_age.0.enabled", "true"),

		// minimum_password_age
		resource.TestCheckResourceAttr(tfResourcePath, "minimum_password_age.0.seconds", strconv.Itoa(minimumPasswordAgeSeconds)),
		resource.TestCheckResourceAttr(tfResourcePath, "minimum_password_age.0.enabled", strconv.FormatBool(minimumPasswordAgeEnabled)),

		// multi_factor_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.login_policy", "Enabled"),
		resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.authenticator.0.enabled", "true"),
		// resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.authenticator.0.template_id", "UUID"),
		// requires paid edition of FusionAuth
		resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.email.0.enabled", "false"),
		// resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.email.0.template_id", "UUID"),
		// requires paid edition of FusionAuth
		resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.sms.0.enabled", "false"),
		// resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.sms.0.messenger_id", "UUID"),
		// resource.TestCheckResourceAttr(tfResourcePath, "multi_factor_configuration.0.sms.0.template_id", "UUID"),

		resource.TestCheckResourceAttr(tfResourcePath, "name", fmt.Sprintf("test-acc %s", resourceName)),

		// password_encryption_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "password_encryption_configuration.0.encryption_scheme", "bcrypt"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_encryption_configuration.0.encryption_scheme_factor", "14"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_encryption_configuration.0.modify_encryption_scheme_on_login", "true"),

		// password_validation_rules
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.breach_detection.0.enabled", "false"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.breach_detection.0.match_mode", "Medium"),
		// resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.breach_detection.0.notify_user_email_template_id", "UUID"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.breach_detection.0.on_login", "NotifyUser"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.max_length", "50"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.min_length", "6"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.remember_previous_passwords.0.count", "3"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.remember_previous_passwords.0.enabled", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.required_mixed_case", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.require_non_alpha", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.require_number", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "password_validation_rules.0.validate_on_login", "true"),

		// rate_limit_configuration
		resource.TestCheckResourceAttrSet(tfResourcePath, "rate_limit_configuration.#"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.failed_login.0.enabled", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.failed_login.0.limit", "6"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.failed_login.0.time_period_in_seconds", "60"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.forgot_password.0.enabled", "false"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.forgot_password.0.limit", "5"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.forgot_password.0.time_period_in_seconds", "59"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_email_verification.0.enabled", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_email_verification.0.limit", "4"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_email_verification.0.time_period_in_seconds", "58"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_passwordless.0.enabled", "false"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_passwordless.0.limit", "3"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_passwordless.0.time_period_in_seconds", "57"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_passwordless_phone.0.enabled", "false"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_passwordless_phone.0.limit", "3"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_passwordless_phone.0.time_period_in_seconds", "57"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_registration_verification.0.enabled", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_registration_verification.0.limit", "2"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_registration_verification.0.time_period_in_seconds", "56"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_two_factor.0.enabled", "false"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_two_factor.0.limit", "1"),
		resource.TestCheckResourceAttr(tfResourcePath, "rate_limit_configuration.0.send_two_factor.0.time_period_in_seconds", "55"),

		// registration_configuration
		resource.TestCheckResourceAttrSet(tfResourcePath, "registration_configuration.#"),
		resource.TestCheckResourceAttr(tfResourcePath, "registration_configuration.0.blocked_domains.0", "blocked-domain.com"),

		// captcha_configuration
		resource.TestCheckResourceAttrSet(tfResourcePath, "captcha_configuration.#"),
		resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.enabled", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.captcha_method", "GoogleRecaptchaV3"),
		resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.secret_key", "captcha_secret_key"),
		resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.site_key", "captcha_site_key"),
		resource.TestCheckResourceAttr(tfResourcePath, "captcha_configuration.0.threshold", "0.5"),

		resource.TestCheckResourceAttrSet(tfResourcePath, "theme_id"),

		// user_delete_policy
		resource.TestCheckResourceAttr(tfResourcePath, "user_delete_policy.0.unverified_enabled", "true"),
		resource.TestCheckResourceAttr(tfResourcePath, "user_delete_policy.0.unverified_number_of_days_to_retain", "30"),

		// username_configuration
		resource.TestCheckResourceAttr(tfResourcePath, "username_configuration.0.unique.0.enabled", "false"),
		resource.TestCheckResourceAttr(tfResourcePath, "username_configuration.0.unique.0.number_of_digits", "8"),
		resource.TestCheckResourceAttr(tfResourcePath, "username_configuration.0.unique.0.separator", "_"),
		resource.TestCheckResourceAttr(tfResourcePath, "username_configuration.0.unique.0.strategy", "Always"),
	)
}

func testAccCheckConnectorPolicies(tfResourcePath string, genericConnectorIncluded bool) resource.TestCheckFunc {
	if genericConnectorIncluded {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(tfResourcePath, "connector_policy.#", "2"),
			resource.TestCheckResourceAttr(tfResourcePath, "connector_policy.1.connector_id", "e3306678-a53a-4964-9040-1c96f36dda72"),
		)
	}
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(tfResourcePath, "connector_policy.#", "1"),
		resource.TestCheckResourceAttr(tfResourcePath, "connector_policy.0.connector_id", "e3306678-a53a-4964-9040-1c96f36dda72"),
	)
}

func testAccCheckEmailConfigurationAdditionalHeaders(tfResourcePath string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.additional_headers.%", "2"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.additional_headers.HeaderName1", "HeaderValue1"),
		resource.TestCheckResourceAttr(tfResourcePath, "email_configuration.0.additional_headers.HeaderName2", "HeaderValue2"),
	)
}

func testAccCheckFusionauthTenantExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no resource id is set")
		}

		faClient := fusionauthClient()
		tenant, faErrs, err := faClient.RetrieveTenant(rs.Primary.ID)
		if errs := checkFusionauthErrors(faErrs, err); errs != nil {
			return err
		}

		if tenant == nil || tenant.StatusCode != http.StatusOK {
			// This is a weird edge case...
			return fmt.Errorf("failed to get resource: %#+v", tenant)
		}

		return nil
	}
}

func testAccCheckFusionauthTenantDestroy(s *terraform.State) error {
	faClient := fusionauthClient()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "fusionauth_tenant" {
			continue
		}

		// Ensure we retry for eventual consistency in HA setups.
		err := retry.RetryContext(context.Background(), retryTimeout, func() *retry.RetryError {
			tenant, faErrs, err := faClient.RetrieveTenant(rs.Primary.ID)
			if errs := checkFusionauthRetryErrors(faErrs, err); errs != nil {
				return errs
			}

			if tenant != nil && tenant.StatusCode == http.StatusNotFound {
				// resource destroyed!
				return nil
			}

			return retry.RetryableError(fmt.Errorf("fusionauth resource still exists: %s", rs.Primary.ID))
		})

		if err != nil {
			// We failed destroying the resource...
			return err
		}
	}

	return nil
}

// testAccTenantResourceBasicConfig generates the terraform config for the
// resources a tenant requires.
func testAccTenantResourceBasicConfig(
	resourceName string,
	themeKey string,
	accessTokenKey string,
	idTokenKey string,
	fromEmail string,
	minimumPasswordAgeSeconds int,
	minimumPasswordAgeEnabled bool,
	genericConnectorIncluded bool,
) string {
	return testAccKeyResourceConfig(
		"",
		accessTokenKey,
		fusionauth.Algorithm_RS256,
		2048,
		"FusionAuth",
	) +
		testAccKeyResourceConfig(
			"",
			idTokenKey,
			fusionauth.Algorithm_RS256,
			2048,
			"FusionAuth",
		) +
		testAccThemeResourceConfig(
			themeKey,
			testdata.MessageProperties(""),
			"/* stylez */",
			generateFusionAuthTemplate(),
		) +
		testAccGenericConnectorBasicConfig(
			resourceName,
			"http://example.com/connector",
			"1000",
			"password1",
			"username",
			"test-generic-connector"+resourceName,
			"1000",
		) +
		testAccTenantResourceConfig(
			resourceName,
			themeKey,
			fromEmail,
			minimumPasswordAgeSeconds,
			minimumPasswordAgeEnabled,
			genericConnectorIncluded,
		)
}

// testAccTenantResource returns terraform configuration to create a test
// tenant.
//
// Note:
//   - A bug in the terraform SDK means defaults configured for TypeList/TypeSet
//     schemas aren't applied unless the top level object is defined in the
//     config, for example, you have to explicitly add `minimum_password_age {}`
//     to get the defaults to propagate down into the object's properties.
//     Refer: https://github.com/hashicorp/terraform-plugin-sdk/issues/142
//   - `form_configuration.admin_user_form_id` is commented out as it requires a
//     paid edition of fusionauth.
//   - `multi_factor_configuration.email.enabled` is set to false, as it requires
//     a paid edition of fusionauth.
//   - `multi_factor_configuration.sms.enabled` is set to false, as it requires
//     a paid edition of fusionauth.
//   - `password_validation_rules.breach_detection.enabled` is set to false, as
//     it requires a paid edition of fusionauth.
//   - `username_configuration.unique.enabled` is set to false, as it requires a
//     paid edition of fusionauth.
func testAccTenantResourceConfig(
	resourceName string,
	themeKey string,
	fromEmail string,
	minimumPasswordAgeSeconds int,
	minimumPasswordAgeEnabled bool,
	genericConnectorIncluded bool,
) string {
	if themeKey != "" {
		themeKey = fmt.Sprintf(
			"\n  theme_id = fusionauth_theme.test_%s.id\n",
			themeKey,
		)
	}
	connectorPolicies := ""
	if genericConnectorIncluded {
		connectorPolicies = fmt.Sprintf(`
		  connector_policy {
				connector_id = fusionauth_generic_connector.test_%s.id
				domains      = ["*"]
				migrate      = true
			}
		  connector_policy {
				connector_id = "e3306678-a53a-4964-9040-1c96f36dda72"
				domains      = ["*"]
				migrate      = false
			}
		`, resourceName)
	}

	return fmt.Sprintf(`
# Tenant Setup
resource "fusionauth_tenant" "test_%[1]s" {
  #source_tenant_id = "UUID"
  #tenant_id        = "UUID"
  # connector policies %[6]s
  data = jsonencode({
	user  = "data"
	lives = "here"
  })
  email_configuration {
    default_from_name  = "noreply"
    additional_headers = {
      "HeaderName1" = "HeaderValue1"
      "HeaderName2" = "HeaderValue2"
    }
    default_from_email = "%[3]s"
    #forgot_password_email_template_id = ""
    host               = "smtp.example.com"
    password           = "s3cureP@ssw0rd"
    #passwordless_email_template_id = ""
    port               = 587
    properties         = "property=sold"
    security           = "TLS"
    # set_password_email_template_id = ""
    unverified {
      allow_email_change_when_gated = true
      behavior                      = "Gated"
    }
  }
  event_configuration {
    event            = "user.delete"
    enabled          = true
    transaction_type = "None"
  }
  event_configuration {
    event            = "user.create"
    enabled          = true
    transaction_type = "SuperMajority"
  }
  event_configuration {
    event            = "user.two-factor.challenge"
    enabled          = true
    transaction_type = "None"
  }
  event_configuration {
    event            = "user.two-factor.success"
    enabled          = true
    transaction_type = "None"
  }
  event_configuration {
    event            = "user.two-factor.failed-attempt"
    enabled          = false
    transaction_type = "None"
  }
  external_identifier_configuration {
    authorization_grant_id_time_to_live_in_seconds = 30
    change_password_id_generator {
      length = 32
      type   = "randomBytes"
    }
    change_password_id_time_to_live_in_seconds = 600
    device_code_time_to_live_in_seconds        = 1800
    device_user_code_id_generator {
      length = 6
      type   = "randomAlphaNumeric"
    }
    email_verification_id_generator {
      length = 32
      type   = "randomBytes"
    }
    email_verification_one_time_code_generator {   # Technically Optional
      length = 6
      type   = "randomAlphaNumeric"
    }
    email_verification_id_time_to_live_in_seconds      = 86400
    external_authentication_id_time_to_live_in_seconds = 300
    login_intent_time_to_live_in_seconds               = 3600
    one_time_password_time_to_live_in_seconds          = 60
    passwordless_login_generator {
      length = 32
      type   = "randomBytes"
    }
    passwordless_login_time_to_live_in_seconds = 600
    registration_verification_id_generator {
      length = 32
      type   = "randomBytes"
    }
    registration_verification_one_time_code_generator { # Optional since v1.28.0
      length = 6
      type   = "randomAlphaNumeric"
    }
    registration_verification_id_time_to_live_in_seconds = 86400
    saml_v2_authn_request_id_ttl_seconds = 300
    setup_password_id_generator {
      length = 32
      type   = "randomBytes"
    }
    setup_password_id_time_to_live_in_seconds   = 86400
    two_factor_one_time_code_id_generator { # Optional since v1.28.0
      length = 8
      type   = "randomDigits"
    }
    two_factor_id_time_to_live_in_seconds               = 300
    two_factor_one_time_code_id_time_to_live_in_seconds = 60
    two_factor_trust_id_time_to_live_in_seconds         = 2592000
  }
  failed_authentication_configuration {
    action_duration        = 1
    action_duration_unit   = "DAYS"
    reset_count_in_seconds = 600
    too_many_attempts      = 3
    action_cancel_policy_on_password_reset = true
    email_user             = true
    #user_action_id         = "UUID"
  }
  family_configuration {
    allow_child_registrations             = false
    #confirm_child_email_template_id       = "UUID"
    delete_orphaned_accounts              = true
    delete_orphaned_accounts_days         = 60
    enabled                               = true
    #family_request_email_template_id      = "UUID"
    maximum_child_age                     = 14
    minimum_owner_age                     = 18
    parent_email_required                 = false
    #parent_registration_email_template_id = "UUID"
  }
  form_configuration {
    # requires paid edition of FusionAuth
    #admin_user_form_id = "UUID"
  }
  http_session_max_inactive_interval = 3400
  issuer   = "https://example.com"
  jwt_configuration {
    refresh_token_expiration_policy = "SlidingWindowWithMaximumLifetime"
    refresh_token_time_to_live_in_minutes = 43200
    time_to_live_in_seconds               = 3600
    refresh_token_sliding_window_maximum_time_to_live_in_minutes = 43200
  }
  login_configuration {
    require_authentication = true
  }
  logout_url = "https://example.com/signed-out"
  maximum_password_age {
    days    = 90
    enabled = true
  }
  minimum_password_age {
    seconds = %[4]d
    enabled = %[5]t
  }
  multi_factor_configuration {
    login_policy = "Enabled"
    authenticator {
      enabled     = true
      #template_id = "UUID"
    }
    email {
      # requires paid edition of FusionAuth
      enabled     = false
      #template_id = "UUID"
    }
    sms {
      # requires paid edition of FusionAuth
      enabled      = false
      #messenger_id = "UUID"
      #template_id  = "UUID"
    }
  }
  name = "test-acc %[1]s"
  password_encryption_configuration {
    encryption_scheme                 = "bcrypt"
    encryption_scheme_factor          = 14
    modify_encryption_scheme_on_login = true
  }
  password_validation_rules {
    breach_detection {
      # requires paid edition of FusionAuth
      enabled                       = false
      match_mode                    = "Medium"
      #notify_user_email_template_id = "UUID"
      on_login                      = "NotifyUser"
    }
    max_length = 50
    min_length = 6
    remember_previous_passwords {
      count   = 3
      enabled = true
    }
    required_mixed_case = true
    require_non_alpha   = true
    require_number      = true
    validate_on_login   = true
  }
  rate_limit_configuration {
    failed_login {
      enabled                = true
      limit                  = 6
      time_period_in_seconds = 60
    }
    forgot_password {
      enabled                = false
      limit                  = 5
      time_period_in_seconds = 59
    }
    send_email_verification {
      enabled                = true
      limit                  = 4
      time_period_in_seconds = 58
    }
    send_passwordless {
      enabled                = false
      limit                  = 3
      time_period_in_seconds = 57
    }
	send_passwordless_phone {
      enabled                = false
      limit                  = 3
      time_period_in_seconds = 57
    }
    send_registration_verification {
      enabled                = true
      limit                  = 2
      time_period_in_seconds = 56
    }
    send_two_factor {
      enabled                = false
      limit                  = 1
      time_period_in_seconds = 55
    }
  }
  captcha_configuration {
    enabled    		= true
    captcha_method  = "GoogleRecaptchaV3"
    site_key   		= "captcha_site_key"
    secret_key 		= "captcha_secret_key"
    threshold  		= 0.5
  }
  registration_configuration {
	blocked_domains = ["blocked-domain.com"]
  }
  # theme_id%[2]s
  user_delete_policy {
    unverified_enabled                  = true
    unverified_number_of_days_to_retain = 30
  }
  username_configuration {
    unique {
      # requires paid edition of FusionAuth
      enabled          = false
      number_of_digits = 8
      separator        = "_"
      strategy         = "Always"
    }
  }
}
`,
		resourceName,
		themeKey,
		fromEmail,
		minimumPasswordAgeSeconds,
		minimumPasswordAgeEnabled,
		connectorPolicies,
	)
}
