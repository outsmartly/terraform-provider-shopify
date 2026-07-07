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
			State: schema.ImportStatePassthrough,
		},
	}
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
