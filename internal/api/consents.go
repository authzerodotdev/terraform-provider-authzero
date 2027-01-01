package api

import (
	"context"
	"net/http"
	"net/url"
)

type Preapproval struct {
	ID       string   `json:"id"`
	ClientID string   `json:"client_id"`
	API      string   `json:"resource"`
	Scopes   []string `json:"scopes"`
	TenantID string   `json:"tenant_id"`
	EndsAt   string   `json:"ends_at"`
}

type NewPreapproval struct {
	ClientID string   `json:"client_id"`
	API      string   `json:"resource"`
	Scopes   []string `json:"scopes"`
	TenantID string   `json:"tenant_id,omitempty"`
	Days     int64    `json:"days,omitempty"`
}

func (p NewPreapproval) Same(o Preapproval) bool {
	return p.ClientID == o.ClientID && p.API == o.API && p.TenantID == o.TenantID
}

type ConsentPolicy struct {
	AgentDays  int64  `json:"agent_days"`
	UnusedDays int64  `json:"unused_days"`
	NewClients string `json:"new_clients,omitempty"`
}

func (c *Caller) GivePreapproval(ctx context.Context, application string, in NewPreapproval) (Preapproval, error) {
	var out Preapproval
	err := c.inApplication(ctx, http.MethodPost, application, "/preapprovals", in, &out)
	return out, err
}

func (c *Caller) Preapproval(ctx context.Context, application, clientID string, fits func(Preapproval) bool) (Preapproval, bool, error) {
	q := url.Values{"limit": {"100"}}
	if clientID != "" {
		q.Set("client_id", clientID)
	}
	for {
		var page struct {
			Preapprovals []Preapproval `json:"preapprovals"`
			NextAfter    string        `json:"next_after"`
		}
		if err := c.inApplication(ctx, http.MethodGet, application, "/preapprovals?"+q.Encode(), nil, &page); err != nil {
			return Preapproval{}, false, err
		}
		if one, ok := first(page.Preapprovals, fits); ok || page.NextAfter == "" {
			return one, ok, nil
		}
		q.Set("after", page.NextAfter)
	}
}

func (c *Caller) WithdrawPreapproval(ctx context.Context, application, id string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, "/preapprovals/"+url.PathEscape(id), nil, nil), "preapproval_not_found")
}

func (c *Caller) ConsentPolicy(ctx context.Context, application string) (ConsentPolicy, error) {
	var out ConsentPolicy
	err := c.inApplication(ctx, http.MethodGet, application, "/consent-policy", nil, &out)
	return out, err
}

func (c *Caller) SetConsentPolicy(ctx context.Context, application string, in ConsentPolicy) (ConsentPolicy, error) {
	var out ConsentPolicy
	err := c.inApplication(ctx, http.MethodPut, application, "/consent-policy", in, &out)
	return out, err
}
