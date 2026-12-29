package api

import (
	"context"
	"net/http"
	"net/url"
)

const (
	routeNotFound   = "route_not_found"
	clientNotListed = "client_not_listed"
)

type RelayRule struct {
	Methods []string `json:"methods"`
	Path    string   `json:"path"`
}

type RelayPermission struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Rules       []RelayRule `json:"rules"`
}

type RelaySecret struct {
	Collection string `json:"collection"`
	Name       string `json:"name"`
	Owner      string `json:"owner,omitempty"`
}

type RelaySource struct {
	Secret  *RelaySecret `json:"secret,omitempty"`
	Service *string      `json:"service,omitempty"`
	Recipe  *string      `json:"recipe,omitempty"`
}

type RelayClient struct {
	ClientID      string   `json:"client_id,omitempty"`
	Permissions   []string `json:"permissions"`
	WithoutPerson bool     `json:"without_person"`
}

type Route struct {
	RelaySource

	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Server      string            `json:"server"`
	BaseURL     string            `json:"base_url"`
	Credential  string            `json:"credential"`
	Paused      bool              `json:"paused"`
	Permissions []RelayPermission `json:"permissions"`
	Clients     []RelayClient     `json:"clients"`
	Data        string            `json:"data_protection"`
	Signed      bool              `json:"signed"`
}

type NewRoute struct {
	RelaySource

	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Server      string            `json:"server"`
	Permissions []RelayPermission `json:"permissions"`
	Data        string            `json:"data_protection,omitempty"`
}

type RouteChanges struct {
	RelaySource

	Name        *string           `json:"name,omitempty"`
	Paused      *bool             `json:"paused,omitempty"`
	Permissions []RelayPermission `json:"permissions,omitempty"`
	Data        *string           `json:"data_protection,omitempty"`
}

func (c *Client) CreateRoute(ctx context.Context, tenant string, in NewRoute) (Route, error) {
	var out Route
	err := c.inTenant(ctx, http.MethodPost, tenant, "/relay/routes", in, &out)
	return out, err
}

func (c *Client) Route(ctx context.Context, tenant, key string) (Route, bool, error) {
	var out Route
	err := c.inTenant(ctx, http.MethodGet, tenant, route(key), nil, &out)
	return found(out, "", err, routeNotFound)
}

func (c *Client) ChangeRoute(ctx context.Context, tenant, key string, in RouteChanges) (Route, error) {
	var out Route
	err := c.inTenant(ctx, http.MethodPatch, tenant, route(key), in, &out)
	return out, err
}

func (c *Client) DeleteRoute(ctx context.Context, tenant, key string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, route(key), nil, nil), routeNotFound)
}

func (c *Client) RelayClient(ctx context.Context, tenant, key, clientID string) (RelayClient, bool, error) {
	r, ok, err := c.Route(ctx, tenant, key)
	if err != nil || !ok {
		return RelayClient{}, false, err
	}
	one, ok := first(r.Clients, func(one RelayClient) bool { return one.ClientID == clientID })
	return one, ok, nil
}

func (c *Client) SetRelayClient(ctx context.Context, tenant, key string, in RelayClient) (RelayClient, error) {
	var out RelayClient
	address := relayClient(key, in.ClientID)
	in.ClientID = ""
	err := c.inTenant(ctx, http.MethodPut, tenant, address, in, &out)
	return out, err
}

func (c *Client) DeleteRelayClient(ctx context.Context, tenant, key, clientID string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, relayClient(key, clientID), nil, nil), routeNotFound, clientNotListed)
}

func route(key string) string { return "/relay/routes/" + url.PathEscape(key) }

func relayClient(key, clientID string) string {
	return route(key) + "/clients/" + url.PathEscape(clientID)
}
