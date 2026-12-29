package api

import (
	"context"
	"net/http"
)

type SecuritySettings struct {
	AttackMode     string            `json:"attack_mode,omitempty"`
	BotProtection  string            `json:"bot_protection,omitempty"`
	SecondDetector string            `json:"second_detector,omitempty"`
	DLP            map[string]string `json:"dlp,omitempty"`
	WebOrigins     *[]string         `json:"web_origins,omitempty"`
	ReadImages     *bool             `json:"read_images,omitempty"`
}

func (c *Client) SecuritySettings(ctx context.Context, tenant string) (SecuritySettings, error) {
	var out SecuritySettings
	err := c.inTenant(ctx, http.MethodGet, tenant, "/security/settings", nil, &out)
	return out, err
}

func (c *Client) ChangeSecuritySettings(ctx context.Context, tenant string, in SecuritySettings) (SecuritySettings, error) {
	var out SecuritySettings
	err := c.inTenant(ctx, http.MethodPatch, tenant, "/security/settings", in, &out)
	return out, err
}
