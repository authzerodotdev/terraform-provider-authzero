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
	Rules       []RelayRule `json:"rules,omitempty"`
}

type RelaySecret struct {
	Collection string `json:"collection"`
	Name       string `json:"name"`
	Owner      string `json:"owner,omitempty"`
}

type RelayToken struct {
	API    string   `json:"api"`
	Scopes []string `json:"scopes"`
}

type RelaySignIn struct {
	TokenURL   string   `json:"token_url"`
	Collection string   `json:"collection"`
	Name       string   `json:"name"`
	Scopes     []string `json:"scopes,omitempty"`
	Resource   string   `json:"resource,omitempty"`
}

type RelaySource struct {
	Secret  *RelaySecret `json:"secret,omitempty"`
	Service *string      `json:"service,omitempty"`
	Recipe  *string      `json:"recipe,omitempty"`
	Token   *RelayToken  `json:"token,omitempty"`
	Client  *RelaySignIn `json:"client,omitempty"`
	None    *bool        `json:"none,omitempty"`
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
	Answers     string            `json:"answer_protection"`
	Orders      string            `json:"answer_instructions"`
	Signed      bool              `json:"signed"`
	Speaks      string            `json:"speaks"`
}

type NewRoute struct {
	RelaySource

	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Server      string            `json:"server"`
	Permissions []RelayPermission `json:"permissions"`
	Data        string            `json:"data_protection,omitempty"`
	Answers     string            `json:"answer_protection,omitempty"`
	Orders      string            `json:"answer_instructions,omitempty"`
	Speaks      string            `json:"speaks,omitempty"`
}

type RouteChanges struct {
	RelaySource

	Name        *string           `json:"name,omitempty"`
	Paused      *bool             `json:"paused,omitempty"`
	Permissions []RelayPermission `json:"permissions,omitempty"`
	Data        *string           `json:"data_protection,omitempty"`
	Answers     *string           `json:"answer_protection,omitempty"`
	Orders      *string           `json:"answer_instructions,omitempty"`
}

func (c *Caller) CreateRoute(ctx context.Context, application string, in NewRoute) (Route, error) {
	var out Route
	err := c.inApplication(ctx, http.MethodPost, application, "/relay/routes", in, &out)
	return out, err
}

func (c *Caller) Route(ctx context.Context, application, key string) (Route, bool, error) {
	var out Route
	err := c.inApplication(ctx, http.MethodGet, application, route(key), nil, &out)
	return found(out, "", err, routeNotFound)
}

func (c *Caller) ChangeRoute(ctx context.Context, application, key string, in RouteChanges) (Route, error) {
	var out Route
	err := c.inApplication(ctx, http.MethodPatch, application, route(key), in, &out)
	return out, err
}

func (c *Caller) DeleteRoute(ctx context.Context, application, key string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, route(key), nil, nil), routeNotFound)
}

func (c *Caller) RelayClient(ctx context.Context, application, key, clientID string) (RelayClient, bool, error) {
	r, ok, err := c.Route(ctx, application, key)
	if err != nil || !ok {
		return RelayClient{}, false, err
	}
	one, ok := first(r.Clients, func(one RelayClient) bool { return one.ClientID == clientID })
	return one, ok, nil
}

func (c *Caller) SetRelayClient(ctx context.Context, application, key string, in RelayClient) (RelayClient, error) {
	var out RelayClient
	address := relayClient(key, in.ClientID)
	in.ClientID = ""
	err := c.inApplication(ctx, http.MethodPut, application, address, in, &out)
	return out, err
}

func (c *Caller) DeleteRelayClient(ctx context.Context, application, key, clientID string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, relayClient(key, clientID), nil, nil), routeNotFound, clientNotListed)
}

func route(key string) string { return "/relay/routes/" + url.PathEscape(key) }

func relayClient(key, clientID string) string {
	return route(key) + "/clients/" + url.PathEscape(clientID)
}
