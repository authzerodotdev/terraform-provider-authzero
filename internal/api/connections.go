package api

import (
	"context"
	"net/http"
	"net/url"
)

type Connection struct {
	ID                string             `json:"id"`
	Name              string             `json:"name"`
	Protocol          string             `json:"protocol"`
	Issuer            string             `json:"issuer"`
	RedirectURI       string             `json:"redirect_uri"`
	EntityID          string             `json:"entity_id"`
	MetadataURL       string             `json:"metadata_url"`
	ClientID          string             `json:"client_id"`
	HasClientSecret   bool               `json:"has_client_secret"`
	OrganizationID    string             `json:"organization_id"`
	Domains           []ConnectionDomain `json:"domains"`
	Required          bool               `json:"required"`
	CreateUsers       bool               `json:"create_users"`
	AcceptsAssertions bool               `json:"accepts_assertions"`
	State             string             `json:"state"`
}

type ConnectionDomain struct {
	Domain      string `json:"domain"`
	State       string `json:"state"`
	RecordName  string `json:"record_name"`
	RecordValue string `json:"record_value"`
}

type ConnectionChanges struct {
	Name              *string   `json:"name,omitempty"`
	Protocol          *string   `json:"protocol,omitempty"`
	Issuer            *string   `json:"issuer,omitempty"`
	ClientID          *string   `json:"client_id,omitempty"`
	ClientSecret      *string   `json:"client_secret,omitempty"`
	MetadataURL       *string   `json:"metadata_url,omitempty"`
	Metadata          *string   `json:"metadata,omitempty"`
	OrganizationID    *string   `json:"organization_id,omitempty"`
	Domains           *[]string `json:"domains,omitempty"`
	Required          *bool     `json:"required,omitempty"`
	CreateUsers       *bool     `json:"create_users,omitempty"`
	AcceptsAssertions *bool     `json:"accepts_assertions,omitempty"`
}

func (c Connection) Domain(name string) (ConnectionDomain, bool) {
	return first(c.Domains, func(d ConnectionDomain) bool { return d.Domain == name })
}

func connectionPath(id string) string { return "/sso/connections/" + url.PathEscape(id) }

func (c *Client) CreateConnection(ctx context.Context, tenant string, in ConnectionChanges) (Connection, error) {
	var out Connection
	err := c.inTenant(ctx, http.MethodPost, tenant, "/sso/connections", in, &out)
	return out, err
}

func (c *Client) Connection(ctx context.Context, tenant, id string) (Connection, bool, error) {
	var out struct {
		Connections []Connection `json:"connections"`
	}
	if err := c.inTenant(ctx, http.MethodGet, tenant, "/sso/connections", nil, &out); err != nil {
		return Connection{}, false, err
	}
	one, ok := first(out.Connections, func(one Connection) bool { return one.ID == id })
	return one, ok, nil
}

func (c *Client) ChangeConnection(ctx context.Context, tenant, id string, in ConnectionChanges) (Connection, error) {
	var out Connection
	err := c.inTenant(ctx, http.MethodPatch, tenant, connectionPath(id), in, &out)
	return out, c.missingConnection(ctx, tenant, id, err)
}

func (c *Client) DeleteConnection(ctx context.Context, tenant, id string) error {
	return ended(c.missingConnection(ctx, tenant, id, c.inTenant(ctx, http.MethodDelete, tenant, connectionPath(id), nil, nil)))
}

func (c *Client) VerifyConnectionDomain(ctx context.Context, tenant, id, domain string) error {
	return c.inTenant(ctx, http.MethodPost, tenant, connectionPath(id)+"/domains/"+url.PathEscape(domain)+"/verify", nil, nil)
}

func (c *Client) missingConnection(ctx context.Context, tenant, id string, err error) error {
	return missing(err, "the connection "+id, func() (bool, error) {
		_, there, err := c.Connection(ctx, tenant, id)
		return there, err
	})
}
