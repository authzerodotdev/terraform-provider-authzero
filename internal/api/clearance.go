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
	Person    bool     `json:"person,omitempty"`
	TenantID  string   `json:"tenant_id,omitempty"`
	Role      string   `json:"role,omitempty"`
	Show      []string `json:"show,omitempty"`
	Passkey   bool     `json:"passkey,omitempty"`
	ExpiresIn int64    `json:"expires_in,omitempty"`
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

type ClientRule struct {
	Name         string   `json:"name"`
	ResourceType string   `json:"resource_type"`
	Actions      []string `json:"actions,omitempty"`
	Ask          string   `json:"ask,omitempty"`
	Approval     Approval `json:"approval"`
}

type clientRules struct {
	Rules []ClientRule `json:"rules"`
}

func (c *Caller) Clearance(ctx context.Context, application, key string) (Clearance, bool, error) {
	var out Clearance
	err := c.inApplication(ctx, http.MethodGet, application, "/clearance/routes/"+url.PathEscape(key), nil, &out)
	return found(out, "", err, routeNotFound)
}

func (c *Caller) SetClearance(ctx context.Context, application, key string, in Clearance) (Clearance, error) {
	var out Clearance
	err := c.inApplication(ctx, http.MethodPut, application, "/clearance/routes/"+url.PathEscape(key), in, &out)
	return out, err
}

func (c *Caller) ClientRules(ctx context.Context, application string) ([]ClientRule, error) {
	var out clientRules
	err := c.inApplication(ctx, http.MethodGet, application, "/clearance/clients", nil, &out)
	return out.Rules, err
}

func (c *Caller) SetClientRules(ctx context.Context, application string, in []ClientRule) ([]ClientRule, error) {
	var out clientRules
	err := c.inApplication(ctx, http.MethodPut, application, "/clearance/clients", clientRules{in}, &out)
	return out.Rules, err
}
