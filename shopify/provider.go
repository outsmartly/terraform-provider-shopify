package shopify

import (
	"fmt"

	"github.com/hashicorp/terraform/helper/schema"
	"github.com/hashicorp/terraform/terraform"
)

// validateNonEmptyAPIVersion rejects an explicitly-set empty api_version, which
// the EnvDefaultFunc can't backfill and would otherwise produce a confusing
// admin/api//graphql.json 404 on every GraphQL call.
func validateNonEmptyAPIVersion(v interface{}, k string) (warnings []string, errors []error) {
	if v.(string) == "" {
		errors = append(errors, fmt.Errorf("%q must not be empty", k))
	}
	return
}

func Provider() terraform.ResourceProvider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"domain": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("SHOPIFY_DOMAIN", nil),
				Description: "Domain of the Shopify store",
			},
			"access_token": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				DefaultFunc: schema.EnvDefaultFunc("SHOPIFY_ACCESS_TOKEN", nil),
				Description: "Shopify access token",
			},
			"api_version": &schema.Schema{
				Type:         schema.TypeString,
				Optional:     true,
				DefaultFunc:  schema.EnvDefaultFunc("SHOPIFY_API_VERSION", "2025-01"),
				ValidateFunc: validateNonEmptyAPIVersion,
				Description:  "Shopify GraphQL Admin API version (used by GraphQL-only resources like shopify_web_pixel)",
			},
		},

		ResourcesMap: map[string]*schema.Resource{
			"shopify_webhook":   resourceShopifyWebhook(),
			"shopify_web_pixel": resourceShopifyWebPixel(),
		},

		ConfigureFunc: providerConfigure,
	}
}

func providerConfigure(d *schema.ResourceData) (interface{}, error) {
	config := Config{
		ShopifyDomain:      d.Get("domain").(string),
		ShopifyAccessToken: d.Get("access_token").(string),
		ShopifyApiVersion:  d.Get("api_version").(string),
	}

	client := config.NewClient()

	return client, nil
}
