package shopify

import (
	"encoding/json"
	"fmt"
	"log"
	"reflect"

	shopify "github.com/edahlseng/terraform-provider-shopify/shopify/shopify-go"
	"github.com/hashicorp/terraform/helper/schema"
)

func resourceShopifyWebPixel() *schema.Resource {
	return &schema.Resource{
		Create: resourceShopifyWebPixelCreate,
		Read:   resourceShopifyWebPixelRead,
		Update: resourceShopifyWebPixelUpdate,
		Delete: resourceShopifyWebPixelDelete,

		Schema: map[string]*schema.Schema{
			"settings": {
				Type:             schema.TypeString,
				Required:         true,
				Description:      "Web pixel settings as a JSON-encoded string, matching the schema declared in the app's shopify.extension.toml.",
				DiffSuppressFunc: suppressEquivalentJSON,
			},
		},

		Importer: &schema.ResourceImporter{
			State: resourceShopifyWebPixelImport,
		},
	}
}

// resourceShopifyWebPixelImport ignores the supplied id and looks up the app's
// actual (singleton) web pixel. An app has at most one web pixel per store, so
// there is nothing to disambiguate — and this surfaces a typo/wrong-store
// import as an error instead of silently "succeeding" against whatever exists.
func resourceShopifyWebPixelImport(d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*shopify.Client)

	webPixel, _, err := client.WebPixels.Read()
	if err != nil {
		return nil, fmt.Errorf("Error reading Shopify web pixel for import: %s", err)
	}
	if webPixel.Id == "" {
		return nil, fmt.Errorf("no web pixel exists on this store to import (this app owns none)")
	}

	d.SetId(webPixel.Id)
	d.Set("settings", webPixel.Settings)

	return []*schema.ResourceData{d}, nil
}

// suppressEquivalentJSON avoids perpetual diffs when Shopify returns the same
// settings with different key ordering/whitespace than the configured string.
func suppressEquivalentJSON(k, old, new string, d *schema.ResourceData) bool {
	var oldParsed, newParsed interface{}
	if err := json.Unmarshal([]byte(old), &oldParsed); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(new), &newParsed); err != nil {
		return false
	}
	return reflect.DeepEqual(oldParsed, newParsed)
}

func resourceShopifyWebPixelCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*shopify.Client)

	webPixel, _, err := client.WebPixels.Create(d.Get("settings").(string))
	if err != nil {
		return fmt.Errorf("Error creating Shopify web pixel: %s", err)
	}

	d.SetId(webPixel.Id)
	d.Set("settings", webPixel.Settings)

	return nil
}

func resourceShopifyWebPixelUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*shopify.Client)

	webPixel, _, err := client.WebPixels.Update(d.Id(), d.Get("settings").(string))
	if err != nil {
		return fmt.Errorf("Error updating Shopify web pixel: %s", err)
	}

	d.Set("settings", webPixel.Settings)

	return nil
}

func resourceShopifyWebPixelRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*shopify.Client)

	webPixel, _, err := client.WebPixels.Read()
	if err != nil {
		return fmt.Errorf("Error reading Shopify web pixel: %s", err)
	}

	// An app has a single web pixel; an empty Id means it no longer exists.
	if webPixel.Id == "" {
		log.Printf("Removing web pixel from state because it no longer exists in Shopify")
		d.SetId("")
		return nil
	}

	// Web pixels are a per-app singleton, so the query returns the app's current
	// pixel regardless of the tracked id. If the tracked pixel was replaced
	// out-of-band (different id), we adopt the current one — but log it, since
	// that self-healing would otherwise be invisible.
	if d.Id() != "" && d.Id() != webPixel.Id {
		log.Printf("[WARN] shopify_web_pixel: tracked id %s no longer exists; adopting the app's current pixel %s (web pixels are a per-app singleton)", d.Id(), webPixel.Id)
	}

	d.SetId(webPixel.Id)
	d.Set("settings", webPixel.Settings)

	return nil
}

func resourceShopifyWebPixelDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*shopify.Client)

	_, err := client.WebPixels.Delete(d.Id())
	if err != nil {
		return fmt.Errorf("Error deleting Shopify web pixel: %s", err)
	}

	return nil
}
