package api

import (
	"context"
	"net/http"
	"net/url"
)

const (
	collectionNotFound = "collection_not_found"
	secretNotFound     = "secret_not_found"
	accessNotFound     = "vault_access_not_found"
)

type Collection struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type VaultAccess struct {
	ClientID string `json:"client_id"`
	Read     bool   `json:"read"`
	Write    bool   `json:"write"`
}

type SecretRef struct {
	Collection     string
	Name           string
	OrganizationID string
}

type RelayUse struct {
	Server   string `json:"server"`
	Attach   string `json:"attach,omitempty"`
	Header   string `json:"header,omitempty"`
	Prefix   string `json:"prefix,omitempty"`
	Username string `json:"username,omitempty"`
}

type Secret struct {
	ExpiresAt string    `json:"expires_at"`
	Relay     *RelayUse `json:"relay"`
}

type NewValue struct {
	Value     string    `json:"value"`
	ExpiresAt *string   `json:"expires_at"`
	Relay     *RelayUse `json:"relay,omitempty"`
}

func (c *Client) CreateCollection(ctx context.Context, tenant string, in Collection) (Collection, error) {
	var out Collection
	err := c.inTenant(ctx, http.MethodPost, tenant, "/vault/collections", in, &out)
	return out, err
}

func (c *Client) Collection(ctx context.Context, tenant, name string) (Collection, bool, error) {
	var out Collection
	err := c.inTenant(ctx, http.MethodGet, tenant, collection(name), nil, &out)
	return found(out, "", err, collectionNotFound)
}

func (c *Client) DescribeCollection(ctx context.Context, tenant, name, description string) (Collection, error) {
	var out Collection
	err := c.inTenant(ctx, http.MethodPatch, tenant, collection(name), map[string]string{"description": description}, &out)
	return out, err
}

func (c *Client) DeleteCollection(ctx context.Context, tenant, name string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, collection(name), nil, nil), collectionNotFound)
}

func (c *Client) VaultAccess(ctx context.Context, tenant, name, clientID string) (VaultAccess, bool, error) {
	var out struct {
		Access []VaultAccess `json:"access"`
	}
	err := c.inTenant(ctx, http.MethodGet, tenant, collection(name)+"/access", nil, &out)
	if HasCode(err, collectionNotFound) {
		return VaultAccess{}, false, nil
	}
	a, ok := first(out.Access, func(one VaultAccess) bool { return one.ClientID == clientID })
	return a, ok, err
}

func (c *Client) SetVaultAccess(ctx context.Context, tenant, name string, in VaultAccess) (VaultAccess, error) {
	var out VaultAccess
	err := c.inTenant(ctx, http.MethodPut, tenant, vaultAccess(name, in.ClientID), map[string]bool{"read": in.Read, "write": in.Write}, &out)
	return out, err
}

func (c *Client) DeleteVaultAccess(ctx context.Context, tenant, name, clientID string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, vaultAccess(name, clientID), nil, nil), collectionNotFound, accessNotFound)
}

func (c *Client) Secret(ctx context.Context, tenant string, ref SecretRef) (Secret, bool, error) {
	var out Secret
	err := c.inTenant(ctx, http.MethodGet, tenant, ref.path(), nil, &out)
	return found(out, "", err, secretNotFound, collectionNotFound)
}

func (c *Client) CreateSecret(ctx context.Context, tenant string, ref SecretRef, in NewValue) (Secret, error) {
	var out Secret
	err := c.inTenant(ctx, http.MethodPut, tenant, ref.path(), in, &out, onlyNew)
	return out, err
}

func (c *Client) ReplaceSecret(ctx context.Context, tenant string, ref SecretRef, in NewValue) (Secret, error) {
	var out Secret
	err := c.inTenant(ctx, http.MethodPut, tenant, ref.path(), in, &out)
	return out, err
}

func (c *Client) DeleteSecret(ctx context.Context, tenant string, ref SecretRef) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, ref.path(), nil, nil), secretNotFound, collectionNotFound)
}

func onlyNew(h http.Header) { h.Set("If-None-Match", "*") }

func collection(name string) string { return "/vault/collections/" + url.PathEscape(name) }

func vaultAccess(name, clientID string) string {
	return collection(name) + "/access/" + url.PathEscape(clientID)
}

func (r SecretRef) path() string {
	path := collection(r.Collection) + "/secrets/" + url.PathEscape(r.Name)
	if r.OrganizationID != "" {
		path += "?" + url.Values{"organization": {r.OrganizationID}}.Encode()
	}
	return path
}
