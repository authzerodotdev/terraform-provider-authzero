package api

import (
	"context"
	"net/http"
	"net/url"
)

const DomainVerified = "verified"

type Domain struct {
	Domain      string `json:"domain"`
	State       string `json:"state"`
	RecordName  string `json:"record_name"`
	RecordValue string `json:"record_value"`
	Target      string `json:"target"`
}

type Addresses struct {
	Issuer  string   `json:"issuer"`
	Domains []Domain `json:"domains"`
}

func (c *Client) Addresses(ctx context.Context, tenant string) (Addresses, error) {
	var out Addresses
	err := c.inTenant(ctx, http.MethodGet, tenant, "/domains", nil, &out)
	return out, err
}

func (c *Client) MoveTenant(ctx context.Context, tenant, host string) (Addresses, error) {
	var out Addresses
	in := struct {
		Host string `json:"host"`
	}{host}
	err := c.inTenant(ctx, http.MethodPut, tenant, "/issuer", in, &out)
	return out, err
}

func (c *Client) AddDomain(ctx context.Context, tenant, name string) (Domain, error) {
	var out Domain
	in := struct {
		Domain string `json:"domain"`
	}{name}
	err := c.inTenant(ctx, http.MethodPost, tenant, "/domains", in, &out)
	return out, err
}

func (c *Client) Domain(ctx context.Context, tenant, name string) (Domain, bool, error) {
	all, err := c.Addresses(ctx, tenant)
	one, ok := first(all.Domains, func(d Domain) bool { return d.Domain == name })
	return one, ok && err == nil, err
}

func (c *Client) VerifyDomain(ctx context.Context, tenant, name string) error {
	return c.inTenant(ctx, http.MethodPost, tenant, "/domains/"+url.PathEscape(name)+"/verify", nil, nil)
}

func (c *Client) RemoveDomain(ctx context.Context, tenant, name string) error {
	return ended(missing(c.inTenant(ctx, http.MethodDelete, tenant, "/domains/"+url.PathEscape(name), nil, nil), "the domain "+name, func() (bool, error) {
		_, there, err := c.Domain(ctx, tenant, name)
		return there, err
	}))
}
