package api

import (
	"cmp"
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
	ReadFiles      *bool             `json:"read_files,omitempty"`
	UnreadFiles    map[string]string `json:"unread_files,omitempty"`
}

func (c *Caller) SecuritySettings(ctx context.Context, application string) (SecuritySettings, error) {
	var out SecuritySettings
	err := c.inApplication(ctx, http.MethodGet, application, "/security/settings", nil, &out)
	return out, err
}

func (c *Caller) ChangeSecuritySettings(ctx context.Context, application string, in SecuritySettings) (SecuritySettings, error) {
	var out SecuritySettings
	err := c.inApplication(ctx, http.MethodPatch, application, "/security/settings", in, &out)
	return out, err
}

type AuditLog struct {
	RetentionDays     int64 `json:"retention_days"`
	NextRetentionDays int64 `json:"next_retention_days,omitempty"`
}

func (l AuditLog) Wanted() int64 { return cmp.Or(l.NextRetentionDays, l.RetentionDays) }

type AuditLogChanges struct {
	RetentionDays int64 `json:"retention_days"`
}

func (c *Caller) AuditLog(ctx context.Context, application string) (AuditLog, error) {
	var out AuditLog
	err := c.inApplication(ctx, http.MethodGet, application, "/security/audit-log", nil, &out)
	return out, err
}

func (c *Caller) ChangeAuditLog(ctx context.Context, application string, in AuditLogChanges) (AuditLog, error) {
	var out AuditLog
	err := c.inApplication(ctx, http.MethodPatch, application, "/security/audit-log", in, &out)
	return out, err
}
