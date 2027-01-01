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

func (c *Caller) Addresses(ctx context.Context, application string) (Addresses, error) {
	var out Addresses
	err := c.inApplication(ctx, http.MethodGet, application, "/domains", nil, &out)
	return out, err
}

func (c *Caller) MoveApplication(ctx context.Context, application, host string) (Addresses, error) {
	var out Addresses
	in := struct {
		Host string `json:"host"`
	}{host}
	err := c.inApplication(ctx, http.MethodPut, application, "/issuer", in, &out)
	return out, err
}

func (c *Caller) AddDomain(ctx context.Context, application, name string) (Domain, error) {
	var out Domain
	in := struct {
		Domain string `json:"domain"`
	}{name}
	err := c.inApplication(ctx, http.MethodPost, application, "/domains", in, &out)
	return out, err
}

func (c *Caller) Domain(ctx context.Context, application, name string) (Domain, bool, error) {
	all, err := c.Addresses(ctx, application)
	one, ok := first(all.Domains, func(d Domain) bool { return d.Domain == name })
	return one, ok && err == nil, err
}

func (c *Caller) VerifyDomain(ctx context.Context, application, name string) error {
	return c.inApplication(ctx, http.MethodPost, application, "/domains/"+url.PathEscape(name)+"/verify", nil, nil)
}

func (c *Caller) RemoveDomain(ctx context.Context, application, name string) error {
	return ended(missing(c.inApplication(ctx, http.MethodDelete, application, "/domains/"+url.PathEscape(name), nil, nil), "the domain "+name, func() (bool, error) {
		_, there, err := c.Domain(ctx, application, name)
		return there, err
	}))
}
