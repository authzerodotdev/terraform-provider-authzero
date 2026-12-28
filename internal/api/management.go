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
	stateDeleted   = "deleted"
	unknownTenant  = "not_found"
	clientNotFound = "client_not_found"
	apiNotFound    = "resource_not_found"
)

type Application struct {
	ClientID       string          `json:"client_id"`
	Name           string          `json:"client_name"`
	RedirectURIs   []string        `json:"redirect_uris"`
	GrantTypes     []string        `json:"grant_types"`
	AuthMethod     string          `json:"token_endpoint_auth_method"`
	JWKS           json.RawMessage `json:"jwks"`
	IDTokenAlg     string          `json:"id_token_signed_response_alg"`
	RequirePKCE    bool            `json:"require_pkce"`
	OrganizationID string          `json:"organization_id"`
	State          string          `json:"state"`
}

type NewApplication struct {
	Name           string          `json:"client_name"`
	RedirectURIs   []string        `json:"redirect_uris"`
	GrantTypes     []string        `json:"grant_types"`
	AuthMethod     string          `json:"token_endpoint_auth_method"`
	JWKS           json.RawMessage `json:"jwks,omitempty"`
	IDTokenAlg     string          `json:"id_token_signed_response_alg"`
	RequirePKCE    bool            `json:"require_pkce"`
	OrganizationID string          `json:"organization_id,omitempty"`
}

type ApplicationChanges struct {
	Name         *string         `json:"client_name,omitempty"`
	RedirectURIs *[]string       `json:"redirect_uris,omitempty"`
	JWKS         json.RawMessage `json:"jwks,omitempty"`
	IDTokenAlg   *string         `json:"id_token_signed_response_alg,omitempty"`
	RequirePKCE  *bool           `json:"require_pkce,omitempty"`
}

type API struct {
	ID                    string   `json:"id"`
	Identifier            string   `json:"identifier"`
	Name                  string   `json:"name"`
	Scopes                []string `json:"scopes"`
	State                 string   `json:"state"`
	ServingClientID       string   `json:"serving_client_id"`
	MCPServer             bool     `json:"mcp_server"`
	RequiresOrganization  bool     `json:"requires_organization"`
	EntitlementNamespaces []string `json:"entitlement_namespaces"`
	AccessTokenAlg        string   `json:"access_token_signing_alg"`
	Warnings              []string `json:"warnings"`
}

type NewAPI struct {
	Identifier            string   `json:"identifier"`
	Name                  string   `json:"name"`
	Scopes                []string `json:"scopes"`
	MCPServer             bool     `json:"mcp_server"`
	RequiresOrganization  bool     `json:"requires_organization"`
	EntitlementNamespaces []string `json:"entitlement_namespaces"`
	AccessTokenAlg        string   `json:"access_token_signing_alg"`
}

type APIChanges struct {
	Name                  *string   `json:"name,omitempty"`
	Scopes                *[]string `json:"scopes,omitempty"`
	MCPServer             *bool     `json:"mcp_server,omitempty"`
	RequiresOrganization  *bool     `json:"requires_organization,omitempty"`
	EntitlementNamespaces *[]string `json:"entitlement_namespaces,omitempty"`
	AccessTokenAlg        *string   `json:"access_token_signing_alg,omitempty"`
}

func (c *Client) CreateApplication(ctx context.Context, tenant string, in NewApplication) (Application, error) {
	var out Application
	err := c.inTenant(ctx, http.MethodPost, tenant, "/clients", in, &out)
	return out, err
}

func (c *Client) Application(ctx context.Context, tenant, clientID string) (Application, bool, error) {
	var out Application
	err := c.inTenant(ctx, http.MethodGet, tenant, "/clients/"+url.PathEscape(clientID), nil, &out)
	return found(out, out.State, err, clientNotFound)
}

func (c *Client) ChangeApplication(ctx context.Context, tenant, clientID string, in ApplicationChanges) (Application, error) {
	var out Application
	err := c.inTenant(ctx, http.MethodPatch, tenant, "/clients/"+url.PathEscape(clientID), in, &out)
	return out, err
}

func (c *Client) DeleteApplication(ctx context.Context, tenant, clientID string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, "/clients/"+url.PathEscape(clientID), nil, nil), clientNotFound)
}

func (c *Client) CreateAPI(ctx context.Context, tenant string, in NewAPI) (API, error) {
	var out API
	err := c.inTenant(ctx, http.MethodPost, tenant, "/resources", in, &out)
	return out, err
}

func (c *Client) API(ctx context.Context, tenant, id string) (API, bool, error) {
	var out API
	err := c.inTenant(ctx, http.MethodGet, tenant, "/resources/"+url.PathEscape(id), nil, &out)
	return found(out, out.State, err, apiNotFound)
}

func (c *Client) ChangeAPI(ctx context.Context, tenant, id string, in APIChanges) (API, error) {
	var out API
	err := c.inTenant(ctx, http.MethodPatch, tenant, "/resources/"+url.PathEscape(id), in, &out)
	return out, err
}

func (c *Client) DeleteAPI(ctx context.Context, tenant, id string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, "/resources/"+url.PathEscape(id), nil, nil), apiNotFound)
}

func (c *Client) inTenant(ctx context.Context, method, tenant, path string, in, out any, options ...option) error {
	err := c.call(ctx, method, "/tenants/"+url.PathEscape(tenant)+path, in, out, options...)
	if HasCode(err, unknownTenant) {
		return fmt.Errorf("the tenant %q does not exist, or the service client %q has no role in it that allows this: %w", tenant, c.clientID, err)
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
	if !HasCode(err, unknownTenant) {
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
