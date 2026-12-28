package api

import (
	"context"
	"net/http"
	"net/url"
)

const organizationNotFound = "organization_not_found"

type Organization struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	AllowedAPIs []string `json:"allowed_resources"`
}

type NewOrganization struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name,omitempty"`
	AllowedAPIs []string `json:"allowed_resources"`
}

type OrganizationChanges struct {
	Name        *string   `json:"name,omitempty"`
	DisplayName *string   `json:"display_name,omitempty"`
	AllowedAPIs *[]string `json:"allowed_resources,omitempty"`
}

func (c *Client) CreateOrganization(ctx context.Context, tenant string, in NewOrganization) (Organization, error) {
	var out Organization
	err := c.inTenant(ctx, http.MethodPost, tenant, "/organizations", in, &out)
	return out, err
}

func (c *Client) Organization(ctx context.Context, tenant, id string) (Organization, bool, error) {
	var out Organization
	err := c.inTenant(ctx, http.MethodGet, tenant, "/organizations/"+url.PathEscape(id), nil, &out)
	return found(out, "", err, organizationNotFound)
}

func (c *Client) ChangeOrganization(ctx context.Context, tenant, id string, in OrganizationChanges) (Organization, error) {
	var out Organization
	err := c.inTenant(ctx, http.MethodPatch, tenant, "/organizations/"+url.PathEscape(id), in, &out)
	return out, err
}

func (c *Client) DeleteOrganization(ctx context.Context, tenant, id string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, "/organizations/"+url.PathEscape(id), nil, nil), organizationNotFound)
}
