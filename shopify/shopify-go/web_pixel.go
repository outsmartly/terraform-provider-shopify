package shopifygo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/dghubble/sling"
)

// WebPixelService talks to Shopify's web pixel API. Unlike webhooks (REST),
// web pixels are only available through the GraphQL Admin API, so this service
// posts GraphQL documents to admin/api/<version>/graphql.json.
type WebPixelService struct {
	sling      *sling.Sling
	apiVersion string
}

func newWebPixelService(sling *sling.Sling, apiVersion string) *WebPixelService {
	return &WebPixelService{
		sling:      sling,
		apiVersion: apiVersion,
	}
}

func (service *WebPixelService) path() string {
	return fmt.Sprintf("admin/api/%s/graphql.json", service.apiVersion)
}

// -----------------------------------------------------------------------------
// Types
// -----------------------------------------------------------------------------

// WebPixel is an app-owned web pixel. Settings is the JSON-encoded string of the
// pixel's settings, matching the schema declared in the app's shopify.extension.toml.
type WebPixel struct {
	Id       string `json:"id"`
	Settings string `json:"settings"`
}

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type userError struct {
	Field   []string `json:"field"`
	Message string   `json:"message"`
	Code    string   `json:"code"`
}

// combinedError folds the three failure channels of a GraphQL call — transport
// error, top-level `errors`, and mutation `userErrors` — into one error. A
// GraphQL response is HTTP 200 even when it carries errors, so callers must
// always inspect the body; this centralizes that.
func combinedError(resp *http.Response, httpErr error, gqlErrors []graphQLError, userErrors []userError) error {
	if httpErr != nil {
		return httpErr
	}
	if resp != nil && (resp.StatusCode < 200 || resp.StatusCode > 299) {
		return fmt.Errorf("Shopify GraphQL HTTP %d", resp.StatusCode)
	}
	if len(gqlErrors) > 0 {
		msgs := make([]string, 0, len(gqlErrors))
		for _, e := range gqlErrors {
			msgs = append(msgs, e.Message)
		}
		return fmt.Errorf("Shopify GraphQL error: %s", strings.Join(msgs, "; "))
	}
	if len(userErrors) > 0 {
		msgs := make([]string, 0, len(userErrors))
		for _, e := range userErrors {
			if len(e.Field) > 0 {
				msgs = append(msgs, fmt.Sprintf("%s: %s", strings.Join(e.Field, "."), e.Message))
			} else {
				msgs = append(msgs, e.Message)
			}
		}
		return fmt.Errorf("Shopify userError: %s", strings.Join(msgs, "; "))
	}
	return nil
}

// -----------------------------------------------------------------------------
// CRUD
// -----------------------------------------------------------------------------

const webPixelCreateMutation = `mutation WebPixelCreate($settings: JSON!) {
  webPixelCreate(webPixel: { settings: $settings }) {
    webPixel { id settings }
    userErrors { field message code }
  }
}`

func (service *WebPixelService) Create(settings string) (WebPixel, *http.Response, error) {
	body := graphQLRequest{
		Query:     webPixelCreateMutation,
		Variables: map[string]interface{}{"settings": settings},
	}
	var out struct {
		Data struct {
			WebPixelCreate struct {
				WebPixel   WebPixel    `json:"webPixel"`
				UserErrors []userError `json:"userErrors"`
			} `json:"webPixelCreate"`
		} `json:"data"`
		Errors []graphQLError `json:"errors"`
	}
	transportError := new(json.RawMessage)
	resp, err := service.sling.New().Post(service.path()).BodyJSON(body).Receive(&out, transportError)
	if e := combinedError(resp, err, out.Errors, out.Data.WebPixelCreate.UserErrors); e != nil {
		return WebPixel{}, resp, e
	}
	return out.Data.WebPixelCreate.WebPixel, resp, nil
}

const webPixelReadQuery = `query WebPixelRead { webPixel { id settings } }`

// Read returns the app's single web pixel. An app has at most one web pixel per
// store, so this argument-less query is the read/drift source. When none exists
// the returned WebPixel has an empty Id.
func (service *WebPixelService) Read() (WebPixel, *http.Response, error) {
	body := graphQLRequest{Query: webPixelReadQuery}
	var out struct {
		Data struct {
			WebPixel *WebPixel `json:"webPixel"`
		} `json:"data"`
		Errors []graphQLError `json:"errors"`
	}
	transportError := new(json.RawMessage)
	resp, err := service.sling.New().Post(service.path()).BodyJSON(body).Receive(&out, transportError)
	if e := combinedError(resp, err, out.Errors, nil); e != nil {
		return WebPixel{}, resp, e
	}
	if out.Data.WebPixel == nil {
		return WebPixel{}, resp, nil
	}
	return *out.Data.WebPixel, resp, nil
}

const webPixelUpdateMutation = `mutation WebPixelUpdate($id: ID!, $settings: JSON!) {
  webPixelUpdate(id: $id, webPixel: { settings: $settings }) {
    webPixel { id settings }
    userErrors { field message code }
  }
}`

func (service *WebPixelService) Update(id string, settings string) (WebPixel, *http.Response, error) {
	body := graphQLRequest{
		Query:     webPixelUpdateMutation,
		Variables: map[string]interface{}{"id": id, "settings": settings},
	}
	var out struct {
		Data struct {
			WebPixelUpdate struct {
				WebPixel   WebPixel    `json:"webPixel"`
				UserErrors []userError `json:"userErrors"`
			} `json:"webPixelUpdate"`
		} `json:"data"`
		Errors []graphQLError `json:"errors"`
	}
	transportError := new(json.RawMessage)
	resp, err := service.sling.New().Post(service.path()).BodyJSON(body).Receive(&out, transportError)
	if e := combinedError(resp, err, out.Errors, out.Data.WebPixelUpdate.UserErrors); e != nil {
		return WebPixel{}, resp, e
	}
	return out.Data.WebPixelUpdate.WebPixel, resp, nil
}

const webPixelDeleteMutation = `mutation WebPixelDelete($id: ID!) {
  webPixelDelete(id: $id) {
    deletedWebPixelId
    userErrors { field message code }
  }
}`

func (service *WebPixelService) Delete(id string) (*http.Response, error) {
	body := graphQLRequest{
		Query:     webPixelDeleteMutation,
		Variables: map[string]interface{}{"id": id},
	}
	var out struct {
		Data struct {
			WebPixelDelete struct {
				DeletedWebPixelId string      `json:"deletedWebPixelId"`
				UserErrors        []userError `json:"userErrors"`
			} `json:"webPixelDelete"`
		} `json:"data"`
		Errors []graphQLError `json:"errors"`
	}
	transportError := new(json.RawMessage)
	resp, err := service.sling.New().Post(service.path()).BodyJSON(body).Receive(&out, transportError)
	return resp, combinedError(resp, err, out.Errors, out.Data.WebPixelDelete.UserErrors)
}
