package fusionauth

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// diffSuppressCertKey suppresses terraform reporting differences in certificate
// keys if the returned content is equivalent.
func diffSuppressCertKey(_, oldStr, newStr string, _ *schema.ResourceData) bool {
	clean := func(s string) string {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\n", "")
		s = strings.ReplaceAll(s, "-----BEGIN CERTIFICATE-----", "")
		s = strings.ReplaceAll(s, "-----END CERTIFICATE-----", "")
		s = strings.ReplaceAll(s, "-----BEGIN PUBLIC KEY-----", "")
		s = strings.ReplaceAll(s, "-----END PUBLIC KEY-----", "")
		s = strings.ReplaceAll(s, "-----BEGIN PRIVATE KEY-----", "")
		s = strings.ReplaceAll(s, "-----END PRIVATE KEY-----", "")
		return s
	}
	oldStr = clean(oldStr)
	newStr = clean(newStr)
	return oldStr == newStr
}

// diffSuppressJSON suppresses terraform reporting differences in schema if the
// returned JSON is equivalent.
func diffSuppressJSON(_, oldJSON, newJSON string, _ *schema.ResourceData) bool {
	equal, err := isEqualJSON(oldJSON, newJSON)
	if err != nil {
		return false
	}

	return equal
}

// diffSuppressTemplate suppresses terraform reporting differences in schema if
// the returned template content is equivalent.
func diffSuppressTemplate(_, oldStr, newStr string, _ *schema.ResourceData) bool {
	clean := func(s string) string {
		s = strings.ReplaceAll(s, " ", "")
		s = strings.ReplaceAll(s, "\t", "")
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\n", "")
		return s
	}
	oldStr = clean(oldStr)
	newStr = clean(newStr)
	return oldStr == newStr
}

// suppressBlockDiff is a custom diff suppressor for the "block" attribute.
func suppressBlockDiff(_, oldVal, newVal string, _ *schema.ResourceData) bool {
	if newVal == "0" && oldVal == "1" {
		return true
	}
	return false
}

// suppressBlockDiffOnly limits suppressBlockDiff to the block's own count, since SDK v2 also applies a
// block's DiffSuppressFunc to its nested attributes and would swallow a nested set going from 1 to 0.
func suppressBlockDiffOnly(key string) schema.SchemaDiffSuppressFunc {
	return func(k, oldVal, newVal string, d *schema.ResourceData) bool {
		return k == key+".#" && suppressBlockDiff(k, oldVal, newVal, d)
	}
}

// suppressWriteOnlyDiff keeps a write-only value out of the plan, otherwise SDK v2 can't treat an
// unchanged plan as a no-op and reports empty nested collections as a perpetual diff.
func suppressWriteOnlyDiff(_, _, _ string, _ *schema.ResourceData) bool {
	return true
}
