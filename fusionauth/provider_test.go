package fusionauth

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/FusionAuth/go-client/pkg/fusionauth"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const (
	providerFusionauth = "fusionauth"
	retryTimeout       = 10 * time.Second
)

// testAccProviderFactories is a static map containing only the main provider instance
var testAccProviderFactories map[string]func() (*schema.Provider, error)

func init() {
	// Always allocate a new provider instance each invocation, otherwise gRPC
	// ProviderConfigure() can overwrite configuration during concurrent testing.
	testAccProviderFactories = map[string]func() (*schema.Provider, error){
		providerFusionauth: func() (*schema.Provider, error) {
			// Create a provider instance...
			p := Provider()

			// Then pump the provider with the required Terraform configuration.
			if diags := p.Configure(context.Background(), terraform.NewResourceConfigRaw(nil)); diags.HasError() {
				return nil, fmt.Errorf("error configuring provider: %#+v", diags)
			}

			return p, nil
		},
	}
}

// fusionauthClient extracts the underlying client from a configured provider
func fusionauthClient() fusionauth.FusionAuthClient {
	return fusionauthProviderClient().FAClient
}

// fusionauthProviderClient extracts the provider client configuration, for the resources that are
// read via a raw request rather than the go-client.
func fusionauthProviderClient() Client {
	provider, err := testAccProviderFactories[providerFusionauth]()
	if err != nil {
		log.Println("[ERROR] error getting Fusionauth Provider")
	}

	return provider.Meta().(Client)
}

// testAccPreCheck validates the necessary test API keys exist in the testing
// environment
func testAccPreCheck(t *testing.T) {
	if v := os.Getenv("FA_DOMAIN"); v == "" {
		t.Fatal("FA_DOMAIN must be set for acceptance tests")
	}
	if v := os.Getenv("FA_API_KEY"); v == "" {
		t.Fatal("FA_API_KEY must be set for acceptance tests")
	}
}

// testCheckResourceAttrJSON compares the specified resource's JSON serialized
// attribute data against the expected data.
//
//nolint:unparam
func testCheckResourceAttrJSON(resourceName, attributeName, expectedData string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("resource ID is not set")
		}

		data, ok := rs.Primary.Attributes[attributeName]
		if !ok {
			return fmt.Errorf("user data is not set")
		}

		equal, err := isEqualJSON(data, expectedData)
		if err != nil {
			return err
		} else if !equal {
			return fmt.Errorf("resource %s.%s expected %s, got %s", resourceName, attributeName, expectedData, data)
		}

		return nil
	}
}

// checkFusionauthErrors checks for low-level client errors and then any
// reported fusionauth errors.
func checkFusionauthErrors(faErrs *fusionauth.Errors, err error) error {
	if err != nil {
		// low-level error performing api request
		return err
	}

	if faErrs != nil && faErrs.Present() {
		// Fusionauth has errors to report
		return fmt.Errorf("fusionauth errors: %#+v", faErrs)
	}

	return nil
}

// checkFusionauthRetryErrors wraps checking for fusionauth or low-level client
// errors and returns a non-retryable error on failure.
func checkFusionauthRetryErrors(faErrs *fusionauth.Errors, err error) *retry.RetryError {
	if anErr := checkFusionauthErrors(faErrs, err); anErr != nil {
		return retry.NonRetryableError(anErr)
	}

	return nil
}

// stringSliceToHCL takes a string slice and marshals it to JSON in order to
// generate an HCL syntactically compatible array.
func stringSliceToHCL(values []string) string {
	output := "[]"
	if len(values) > 0 {
		bytes, _ := json.Marshal(values)
		output = string(bytes)
	}

	return output
}

// randString10 returns a random alpha-numeric string of 10 characters.
func randString10() string {
	return acctest.RandString(10)
}

// randString20 returns a random alpha-numeric string of 20 characters.
func randString20() string {
	return acctest.RandString(20)
}

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("Provider().InternalValidate() = %s", err)
	}
}

// testAccCheckNoStateValue checks that no attribute of the resource holds any of the values, for
// secrets that must stay out of state.
func testAccCheckNoStateValue(resourceName string, values ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		return checkNoAttributeValue(rs.Primary.Attributes, values)
	}
}

// testAccCheckNoImportStateValue is testAccCheckNoStateValue for an import step.
func testAccCheckNoImportStateValue(values ...string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		for _, is := range states {
			if err := checkNoAttributeValue(is.Attributes, values); err != nil {
				return err
			}
		}

		return nil
	}
}

func checkNoAttributeValue(attributes map[string]string, values []string) error {
	for k, v := range attributes {
		for _, value := range values {
			if strings.Contains(v, value) {
				return fmt.Errorf("attribute %s holds a value that must not be in state", k)
			}
		}
	}

	return nil
}
