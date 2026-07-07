package shopify

import (
	"github.com/hashicorp/terraform/helper/schema"
	"github.com/hashicorp/terraform/terraform"
)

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
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("SHOPIFY_API_VERSION", "2025-01"),
				Description: "Shopify GraphQL Admin API version (used by GraphQL-only resources like shopify_web_pixel)",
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
