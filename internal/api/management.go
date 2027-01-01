package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

const (
	stateDeleted       = "deleted"
	unknownApplication = "not_found"
	clientNotFound     = "client_not_found"
	apiNotFound        = "resource_not_found"
)

type Client struct {
	ClientID     string          `json:"client_id"`
	Name         string          `json:"client_name"`
	RedirectURIs []string        `json:"redirect_uris"`
	GrantTypes   []string        `json:"grant_types"`
	AuthMethod   string          `json:"token_endpoint_auth_method"`
	JWKS         json.RawMessage `json:"jwks"`
	IDTokenAlg   string          `json:"id_token_signed_response_alg"`
	RequirePKCE  bool            `json:"require_pkce"`
	TenantID     string          `json:"tenant_id"`
	State        string          `json:"state"`
}

type NewClient struct {
	Name         string          `json:"client_name"`
	RedirectURIs []string        `json:"redirect_uris"`
	GrantTypes   []string        `json:"grant_types"`
	AuthMethod   string          `json:"token_endpoint_auth_method"`
	JWKS         json.RawMessage `json:"jwks,omitempty"`
	IDTokenAlg   string          `json:"id_token_signed_response_alg"`
	RequirePKCE  bool            `json:"require_pkce"`
	TenantID     string          `json:"tenant_id,omitempty"`
}

type ClientChanges struct {
	Name         *string         `json:"client_name,omitempty"`
	RedirectURIs *[]string       `json:"redirect_uris,omitempty"`
	JWKS         json.RawMessage `json:"jwks,omitempty"`
	IDTokenAlg   *string         `json:"id_token_signed_response_alg,omitempty"`
	RequirePKCE  *bool           `json:"require_pkce,omitempty"`
}

type API struct {
	ID                    string            `json:"id"`
	Identifier            string            `json:"identifier"`
	Name                  string            `json:"name"`
	Scopes                []string          `json:"scopes"`
	State                 string            `json:"state"`
	ServingClientID       string            `json:"serving_client_id"`
	MCPServer             bool              `json:"mcp_server"`
	RequiresTenant        bool              `json:"requires_tenant"`
	EntitlementNamespaces []string          `json:"entitlement_namespaces"`
	AccessTokenAlg        string            `json:"access_token_signing_alg"`
	AccessTokenLifetime   int64             `json:"access_token_lifetime_seconds"`
	AccessTokenFormat     string            `json:"access_token_format"`
	ScopeDescriptions     map[string]string `json:"scope_descriptions"`
	ObjectTypes           map[string]string `json:"object_types"`
	Warnings              []string          `json:"warnings"`
}

type NewAPI struct {
	Identifier            string            `json:"identifier"`
	Name                  string            `json:"name"`
	Scopes                []string          `json:"scopes"`
	MCPServer             bool              `json:"mcp_server"`
	RequiresTenant        bool              `json:"requires_tenant"`
	EntitlementNamespaces []string          `json:"entitlement_namespaces"`
	AccessTokenAlg        string            `json:"access_token_signing_alg"`
	AccessTokenLifetime   int64             `json:"access_token_lifetime_seconds,omitempty"`
	AccessTokenFormat     string            `json:"access_token_format"`
	ScopeDescriptions     map[string]string `json:"scope_descriptions"`
	ObjectTypes           map[string]string `json:"object_types"`
}

type APIChanges struct {
	Name                  *string            `json:"name,omitempty"`
	Scopes                *[]string          `json:"scopes,omitempty"`
	MCPServer             *bool              `json:"mcp_server,omitempty"`
	RequiresTenant        *bool              `json:"requires_tenant,omitempty"`
	EntitlementNamespaces *[]string          `json:"entitlement_namespaces,omitempty"`
	AccessTokenAlg        *string            `json:"access_token_signing_alg,omitempty"`
	AccessTokenLifetime   *int64             `json:"access_token_lifetime_seconds,omitempty"`
	AccessTokenFormat     *string            `json:"access_token_format,omitempty"`
	ScopeDescriptions     *map[string]string `json:"scope_descriptions,omitempty"`
	ObjectTypes           *map[string]string `json:"object_types,omitempty"`
}

func (c *Caller) CreateClient(ctx context.Context, application string, in NewClient) (Client, error) {
	var out Client
	err := c.inApplication(ctx, http.MethodPost, application, "/clients", in, &out)
	return out, err
}

func (c *Caller) Client(ctx context.Context, application, clientID string) (Client, bool, error) {
	var out Client
	err := c.inApplication(ctx, http.MethodGet, application, "/clients/"+url.PathEscape(clientID), nil, &out)
	return found(out, out.State, err, clientNotFound)
}

func (c *Caller) ChangeClient(ctx context.Context, application, clientID string, in ClientChanges) (Client, error) {
	var out Client
	err := c.inApplication(ctx, http.MethodPatch, application, "/clients/"+url.PathEscape(clientID), in, &out)
	return out, err
}

func (c *Caller) DeleteClient(ctx context.Context, application, clientID string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, "/clients/"+url.PathEscape(clientID), nil, nil), clientNotFound)
}

func (c *Caller) CreateAPI(ctx context.Context, application string, in NewAPI) (API, error) {
	var out API
	err := c.inApplication(ctx, http.MethodPost, application, "/resources", in, &out)
	return out, err
}

func (c *Caller) API(ctx context.Context, application, id string) (API, bool, error) {
	var out API
	err := c.inApplication(ctx, http.MethodGet, application, "/resources/"+url.PathEscape(id), nil, &out)
	return found(out, out.State, err, apiNotFound)
}

func (c *Caller) ChangeAPI(ctx context.Context, application, id string, in APIChanges) (API, error) {
	var out API
	err := c.inApplication(ctx, http.MethodPatch, application, "/resources/"+url.PathEscape(id), in, &out)
	return out, err
}

func (c *Caller) DeleteAPI(ctx context.Context, application, id string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, "/resources/"+url.PathEscape(id), nil, nil), apiNotFound)
}

func (c *Caller) inApplication(ctx context.Context, method, application, path string, in, out any, options ...option) error {
	err := c.call(ctx, method, "/applications/"+url.PathEscape(application)+path, in, out, options...)
	if HasCode(err, unknownApplication) {
		return fmt.Errorf("the application %q does not exist, or the service client %q has no role in it that allows this: %w", application, c.clientID, err)
	}
	return err
}

func found[T any](v T, state string, err error, missing ...string) (T, bool, error) {
	if HasCode(err, missing...) {
		return v, false, nil
	}
	return v, err == nil && state != stateDeleted, err
}

func gone(err error, missing ...string) error {
	if HasCode(err, missing...) {
		return nil
	}
	return err
}

var errMissing = errors.New("it does not exist any more")

func missing(err error, what string, look func() (bool, error)) error {
	if !HasCode(err, unknownApplication) {
		return err
	}
	if there, failure := look(); there || failure != nil {
		return err
	}
	return fmt.Errorf("%s: %w", what, errMissing)
}

func ended(err error) error {
	if errors.Is(err, errMissing) {
		return nil
	}
	return err
}
