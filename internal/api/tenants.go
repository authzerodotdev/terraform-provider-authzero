package api

import (
	"context"
	"net/http"
	"net/url"
)

const tenantNotFound = "tenant_not_found"

type Tenant struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	AllowedAPIs []string `json:"allowed_resources"`
}

type NewTenant struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name,omitempty"`
	AllowedAPIs []string `json:"allowed_resources"`
}

type TenantChanges struct {
	Name        *string   `json:"name,omitempty"`
	DisplayName *string   `json:"display_name,omitempty"`
	AllowedAPIs *[]string `json:"allowed_resources,omitempty"`
}

func (c *Caller) CreateTenant(ctx context.Context, application string, in NewTenant) (Tenant, error) {
	var out Tenant
	err := c.inApplication(ctx, http.MethodPost, application, "/tenants", in, &out)
	return out, err
}

func (c *Caller) Tenant(ctx context.Context, application, id string) (Tenant, bool, error) {
	var out Tenant
	err := c.inApplication(ctx, http.MethodGet, application, "/tenants/"+url.PathEscape(id), nil, &out)
	return found(out, "", err, tenantNotFound)
}

func (c *Caller) ChangeTenant(ctx context.Context, application, id string, in TenantChanges) (Tenant, error) {
	var out Tenant
	err := c.inApplication(ctx, http.MethodPatch, application, "/tenants/"+url.PathEscape(id), in, &out)
	return out, err
}

func (c *Caller) DeleteTenant(ctx context.Context, application, id string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, "/tenants/"+url.PathEscape(id), nil, nil), tenantNotFound)
}
