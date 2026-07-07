package shopify

import (
	"testing"

	"github.com/hashicorp/terraform/helper/schema"
)

// TestProvider validates the provider schema, including the newly registered
// shopify_web_pixel resource. InternalValidate catches malformed schemas
// (bad field combos, missing CRUD, etc.) without any network access.
func TestProvider(t *testing.T) {
	if err := Provider().(*schema.Provider).InternalValidate(); err != nil {
		t.Fatalf("provider InternalValidate failed: %s", err)
	}
}

func TestProviderHasWebPixelResource(t *testing.T) {
	p := Provider().(*schema.Provider)
	if _, ok := p.ResourcesMap["shopify_web_pixel"]; !ok {
		t.Fatal("expected shopify_web_pixel resource to be registered")
	}
}

func TestValidateNonEmptyAPIVersion(t *testing.T) {
	if _, errs := validateNonEmptyAPIVersion("2025-01", "api_version"); len(errs) != 0 {
		t.Fatalf("expected no errors for a valid version, got %v", errs)
	}
	if _, errs := validateNonEmptyAPIVersion("", "api_version"); len(errs) == 0 {
		t.Fatal("expected an error for an empty version")
	}
}

func TestSuppressEquivalentJSON(t *testing.T) {
	cases := []struct {
		name     string
		old      string
		new      string
		suppress bool
	}{
		{"identical", `{"partnerId":"123"}`, `{"partnerId":"123"}`, true},
		{"reordered keys", `{"a":"1","b":"2"}`, `{"b":"2","a":"1"}`, true},
		{"whitespace only", `{"partnerId":"123"}`, `{ "partnerId": "123" }`, true},
		{"different value", `{"partnerId":"123"}`, `{"partnerId":"456"}`, false},
		{"invalid old", `not json`, `{"partnerId":"123"}`, false},
		{"invalid new", `{"partnerId":"123"}`, `not json`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := suppressEquivalentJSON("settings", c.old, c.new, nil)
			if got != c.suppress {
				t.Fatalf("suppressEquivalentJSON(%q, %q) = %v, want %v", c.old, c.new, got, c.suppress)
			}
		})
	}
}
