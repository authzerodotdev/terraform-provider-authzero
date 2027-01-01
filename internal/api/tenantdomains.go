package api

import (
	"context"
	"net/http"
	"net/url"
)

const (
	PolicyNone     = "none"
	domainNotFound = "domain_not_found"
)

type TenantDomain struct {
	Domain      string `json:"domain"`
	State       string `json:"state"`
	Policy      string `json:"policy"`
	RecordName  string `json:"record_name"`
	RecordValue string `json:"record_value"`
}

type DomainPolicy struct {
	DecidedBy string `json:"decided_by"`
}

func tenantDomain(tenant, name string) string {
	return "/tenants/" + url.PathEscape(tenant) + "/domains/" + url.PathEscape(name)
}

func (c *Caller) AddTenantDomain(ctx context.Context, application, tenant, name string) (TenantDomain, error) {
	var out TenantDomain
	in := struct {
		Domain string `json:"domain"`
	}{name}
	err := c.inApplication(ctx, http.MethodPost, application, "/tenants/"+url.PathEscape(tenant)+"/domains", in, &out)
	return out, err
}

func (c *Caller) TenantDomain(ctx context.Context, application, tenant, name string) (TenantDomain, bool, error) {
	var out TenantDomain
	err := c.inApplication(ctx, http.MethodGet, application, tenantDomain(tenant, name), nil, &out)
	return found(out, "", err, domainNotFound, tenantNotFound)
}

func (c *Caller) VerifyTenantDomain(ctx context.Context, application, tenant, name string) error {
	return c.inApplication(ctx, http.MethodPost, application, tenantDomain(tenant, name)+"/verify", nil, nil)
}

func (c *Caller) SetTenantDomainPolicy(ctx context.Context, application, tenant, name, policy string) (TenantDomain, error) {
	var out TenantDomain
	in := struct {
		Policy string `json:"policy"`
	}{policy}
	err := c.inApplication(ctx, http.MethodPatch, application, tenantDomain(tenant, name), in, &out)
	return out, err
}

func (c *Caller) EndTenantDomainPolicy(ctx context.Context, application, tenant, name string) error {
	_, err := c.SetTenantDomainPolicy(ctx, application, tenant, name, PolicyNone)
	return gone(err, domainNotFound, tenantNotFound)
}

func (c *Caller) RemoveTenantDomain(ctx context.Context, application, tenant, name string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, tenantDomain(tenant, name), nil, nil), domainNotFound, tenantNotFound)
}

func (c *Caller) DomainPolicy(ctx context.Context, application string) (DomainPolicy, error) {
	var out DomainPolicy
	err := c.inApplication(ctx, http.MethodGet, application, "/domain-policy", nil, &out)
	return out, err
}

func (c *Caller) SetDomainPolicy(ctx context.Context, application string, in DomainPolicy) (DomainPolicy, error) {
	var out DomainPolicy
	err := c.inApplication(ctx, http.MethodPut, application, "/domain-policy", in, &out)
	return out, err
}
