package api

import (
	"context"
	"net/http"
	"net/url"
)

type Condition struct {
	Field    string   `json:"field"`
	MoreThan string   `json:"more_than,omitempty"`
	OneOf    []string `json:"one_of,omitempty"`
}

type Judge struct {
	Show     []string `json:"show,omitempty"`
	NoAnswer string   `json:"no_answer,omitempty"`
}

type Approval struct {
	Person         bool     `json:"person,omitempty"`
	OrganizationID string   `json:"organization_id,omitempty"`
	Role           string   `json:"role,omitempty"`
	Show           []string `json:"show,omitempty"`
	Passkey        bool     `json:"passkey,omitempty"`
	ExpiresIn      int64    `json:"expires_in,omitempty"`
}

type ClearanceRule struct {
	Name     string      `json:"name"`
	Methods  []string    `json:"methods"`
	Path     string      `json:"path"`
	When     []Condition `json:"when,omitempty"`
	Answer   string      `json:"answer"`
	Mode     string      `json:"mode,omitempty"`
	Judge    *Judge      `json:"judge,omitempty"`
	Approval *Approval   `json:"approval,omitempty"`
}

type Clearance struct {
	Task  string          `json:"task"`
	Rules []ClearanceRule `json:"rules"`
}

type ApplicationRule struct {
	Name         string   `json:"name"`
	ResourceType string   `json:"resource_type"`
	Actions      []string `json:"actions,omitempty"`
	Ask          string   `json:"ask,omitempty"`
	Approval     Approval `json:"approval"`
}

type applicationRules struct {
	Rules []ApplicationRule `json:"rules"`
}

func (c *Client) Clearance(ctx context.Context, tenant, key string) (Clearance, bool, error) {
	var out Clearance
	err := c.inTenant(ctx, http.MethodGet, tenant, "/clearance/routes/"+url.PathEscape(key), nil, &out)
	return found(out, "", err, routeNotFound)
}

func (c *Client) SetClearance(ctx context.Context, tenant, key string, in Clearance) (Clearance, error) {
	var out Clearance
	err := c.inTenant(ctx, http.MethodPut, tenant, "/clearance/routes/"+url.PathEscape(key), in, &out)
	return out, err
}

func (c *Client) ApplicationRules(ctx context.Context, tenant string) ([]ApplicationRule, error) {
	var out applicationRules
	err := c.inTenant(ctx, http.MethodGet, tenant, "/clearance/applications", nil, &out)
	return out.Rules, err
}

func (c *Client) SetApplicationRules(ctx context.Context, tenant string, in []ApplicationRule) ([]ApplicationRule, error) {
	var out applicationRules
	err := c.inTenant(ctx, http.MethodPut, tenant, "/clearance/applications", applicationRules{in}, &out)
	return out.Rules, err
}
