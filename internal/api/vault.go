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
	Collection string
	Name       string
	TenantID   string
}

type RelayUse struct {
	Server   string `json:"server"`
	Attach   string `json:"attach,omitempty"`
	Header   string `json:"header,omitempty"`
	Prefix   string `json:"prefix,omitempty"`
	Username string `json:"username,omitempty"`
	KeyID    string `json:"key_id,omitempty"`
	Region   string `json:"region,omitempty"`
	Service  string `json:"service,omitempty"`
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

func (c *Caller) CreateCollection(ctx context.Context, application string, in Collection) (Collection, error) {
	var out Collection
	err := c.inApplication(ctx, http.MethodPost, application, "/vault/collections", in, &out)
	return out, err
}

func (c *Caller) Collection(ctx context.Context, application, name string) (Collection, bool, error) {
	var out Collection
	err := c.inApplication(ctx, http.MethodGet, application, collection(name), nil, &out)
	return found(out, "", err, collectionNotFound)
}

func (c *Caller) DescribeCollection(ctx context.Context, application, name, description string) (Collection, error) {
	var out Collection
	err := c.inApplication(ctx, http.MethodPatch, application, collection(name), map[string]string{"description": description}, &out)
	return out, err
}

func (c *Caller) DeleteCollection(ctx context.Context, application, name string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, collection(name), nil, nil), collectionNotFound)
}

func (c *Caller) VaultAccess(ctx context.Context, application, name, clientID string) (VaultAccess, bool, error) {
	var out struct {
		Access []VaultAccess `json:"access"`
	}
	err := c.inApplication(ctx, http.MethodGet, application, collection(name)+"/access", nil, &out)
	if HasCode(err, collectionNotFound) {
		return VaultAccess{}, false, nil
	}
	a, ok := first(out.Access, func(one VaultAccess) bool { return one.ClientID == clientID })
	return a, ok, err
}

func (c *Caller) SetVaultAccess(ctx context.Context, application, name string, in VaultAccess) (VaultAccess, error) {
	var out VaultAccess
	err := c.inApplication(ctx, http.MethodPut, application, vaultAccess(name, in.ClientID), map[string]bool{"read": in.Read, "write": in.Write}, &out)
	return out, err
}

func (c *Caller) DeleteVaultAccess(ctx context.Context, application, name, clientID string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, vaultAccess(name, clientID), nil, nil), collectionNotFound, accessNotFound)
}

func (c *Caller) Secret(ctx context.Context, application string, ref SecretRef) (Secret, bool, error) {
	var out Secret
	err := c.inApplication(ctx, http.MethodGet, application, ref.path(), nil, &out)
	return found(out, "", err, secretNotFound, collectionNotFound)
}

func (c *Caller) CreateSecret(ctx context.Context, application string, ref SecretRef, in NewValue) (Secret, error) {
	var out Secret
	err := c.inApplication(ctx, http.MethodPut, application, ref.path(), in, &out, onlyNew)
	return out, err
}

func (c *Caller) ReplaceSecret(ctx context.Context, application string, ref SecretRef, in NewValue) (Secret, error) {
	var out Secret
	err := c.inApplication(ctx, http.MethodPut, application, ref.path(), in, &out)
	return out, err
}

func (c *Caller) DeleteSecret(ctx context.Context, application string, ref SecretRef) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, ref.path(), nil, nil), secretNotFound, collectionNotFound)
}

func onlyNew(h http.Header) { h.Set("If-None-Match", "*") }

func collection(name string) string { return "/vault/collections/" + url.PathEscape(name) }

func vaultAccess(name, clientID string) string {
	return collection(name) + "/access/" + url.PathEscape(clientID)
}

func (r SecretRef) path() string {
	path := collection(r.Collection) + "/secrets/" + url.PathEscape(r.Name)
	if r.TenantID != "" {
		path += "?" + url.Values{"tenant": {r.TenantID}}.Encode()
	}
	return path
}
