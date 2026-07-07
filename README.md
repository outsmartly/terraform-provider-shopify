# Shopify Terraform Provider

## Setup

From within the Shopify Admin Interface:

- Click on "Apps" from the list on the left hand sidebar (or go to <yourstore>.myshopify.com/admin/apps
- Click on "Manage private apps" (or go to <yourstore>.myshopify.com/admin/apps/private)
- Create a new private app
- Configure the provider as follows:

```hcl
provider "shopify" {
  access_token = "<app password>"
  domain       = "<yourstore>.myshopify.com"
}
```

## Resources

### shopify_webhook

For reference, see [Shopify's Webhook Documentation](https://help.shopify.com/en/api/reference/events/webhook).

_Note: Webhooks created via this resource are not visible within the Shopify Admin GUI. To view webhook created this resource, an API request needs to be made with the same app credentials passed into this provider. Example:_

```shell
curl https://<yourstore>.myshopify.com/admin/webhooks.json -H "X-Shopify-Access-Token: <app password>"
```

#### Example Usage:

```hcl
resource "shopify_webhook" "example" {
  address = "https://mywebhook.example.com"
  topic   = "orders/create"
  format  = "json"
}
```

#### Argument Reference:

The following arguments are supported:

- topic (Required) - The event topic for which webhook messages should be sent. See the Shopify documentation for the full list of available topics.
- address (Required) - The full URL to send webhooks to
- format (Required) - The format to send webhook messages in. Can be either `json` or `xml`.

#### Attributes Reference

In addition to all arguments above, the following attributes are exported:

- topic - The event topic for which webhook messages are sent
- address - The full URL to send webhooks to
- format - The format to send webhook messages in. Will be one of `json` or `xml`.

#### Import

Instances can be imported using the id, e.g.

```shell
terraform import shopify_webhook.example 440719081554
```

### shopify_web_pixel

Manages an **app-owned web pixel** (Settings → Customer events) via the GraphQL
Admin `webPixelCreate` / `webPixelUpdate` / `webPixelDelete` mutations.

_Note: web pixels are GraphQL-only, so this resource uses the provider's
`api_version` (default `2025-01`). The `access_token` **must** belong to the app
that deployed the web-pixel extension — a web pixel created with a different
app's token has no runtime code. `settings` must be a JSON string matching the
schema declared in that app's `shopify.extension.toml`; unmatched keys fail with
`INVALID_SETTINGS`._

#### Example Usage:

```hcl
resource "shopify_web_pixel" "insider_debug" {
  settings = jsonencode({
    partnerId = "12345"
  })
}
```

#### Argument Reference:

- settings (Required) - Web pixel settings as a JSON-encoded string, matching
  the schema declared in the app's `shopify.extension.toml`. Equivalent JSON
  (key order / whitespace) does not produce a diff.

#### Attributes Reference

- id - The web pixel's GraphQL global id (e.g. `gid://shopify/WebPixel/123`).
- settings - The settings string as returned by Shopify.

#### Import

An app owns at most one web pixel per store, so import looks up that singleton
directly — the id argument is a required placeholder and is ignored (the real
`gid://shopify/WebPixel/...` is discovered). Import errors if the app owns no
pixel on the store.

```shell
terraform import shopify_web_pixel.insider_debug placeholder
```

## Building The Provider

### Prerequisites

- Go
- GNU Make
- GNU Parallel
- tfplugindocs
  ^ you will have to figure out how to install these yourself

or, you can just install Nix, then run `nix develop -c $SHELL` to enter a shell with all of these tools installed!

### Building

```shell
make build # `gnumake build` on macOS
```

or

```shell
nix build .
```

or

```shell
nix build github:outsmartly/terraform-provider-shopify
```
