package api

import (
	"context"
	"net/http"
	"net/url"
	"slices"
)

const (
	permissionNotFound = "permission_not_found"
	roleNotFound       = "role_not_found"
	unknownAPI         = "unknown_resource"
)

type Permission struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type permissions struct {
	Permissions []Permission `json:"permissions"`
}

func (p permissions) named(name string) (Permission, bool) {
	return first(p.Permissions, func(one Permission) bool { return one.Name == name })
}

type Role struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type RoleChanges struct {
	Description *string   `json:"description,omitempty"`
	Permissions *[]string `json:"permissions,omitempty"`
}

type Access struct {
	API    string   `json:"resource"`
	Scopes []string `json:"scopes"`
}

func (c *Client) Permission(ctx context.Context, tenant, name string) (Permission, bool, error) {
	var out permissions
	err := c.inTenant(ctx, http.MethodGet, tenant, "/permissions", nil, &out)
	p, ok := out.named(name)
	return p, ok, err
}

func (c *Client) DefinePermission(ctx context.Context, tenant string, in Permission) (Permission, error) {
	var out permissions
	err := c.inTenant(ctx, http.MethodPost, tenant, "/permissions", permissions{[]Permission{in}}, &out)
	p, _ := out.named(in.Name)
	return p, err
}

func (c *Client) DeletePermission(ctx context.Context, tenant, name string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, "/permissions/"+url.PathEscape(name), nil, nil), permissionNotFound)
}

func (c *Client) RolesWith(ctx context.Context, tenant, permission string) ([]string, error) {
	var out struct {
		Roles []Role `json:"roles"`
	}
	err := c.inTenant(ctx, http.MethodGet, tenant, "/roles", nil, &out)
	var names []string
	for _, r := range out.Roles {
		if slices.Contains(r.Permissions, permission) {
			names = append(names, r.Name)
		}
	}
	return names, err
}

func (c *Client) CreateRole(ctx context.Context, tenant string, in Role) (Role, error) {
	var out Role
	err := c.inTenant(ctx, http.MethodPost, tenant, "/roles", in, &out)
	return out, err
}

func (c *Client) Role(ctx context.Context, tenant, name string) (Role, bool, error) {
	var out Role
	err := c.inTenant(ctx, http.MethodGet, tenant, "/roles/"+url.PathEscape(name), nil, &out)
	return found(out, "", err, roleNotFound)
}

func (c *Client) ChangeRole(ctx context.Context, tenant, name string, in RoleChanges) (Role, error) {
	var out Role
	err := c.inTenant(ctx, http.MethodPatch, tenant, "/roles/"+url.PathEscape(name), in, &out)
	return out, err
}

func (c *Client) DeleteRole(ctx context.Context, tenant, name string) error {
	return gone(c.inTenant(ctx, http.MethodDelete, tenant, "/roles/"+url.PathEscape(name), nil, nil), roleNotFound)
}

func (c *Client) Access(ctx context.Context, tenant, clientID, api string) (Access, bool, error) {
	var out struct {
		Assignments []Access `json:"assignments"`
	}
	err := c.inTenant(ctx, http.MethodGet, tenant, assignmentsOf(clientID), nil, &out)
	if HasCode(err, clientNotFound) {
		return Access{}, false, nil
	}
	a, ok := first(out.Assignments, func(one Access) bool { return one.API == api })
	return a, ok, err
}

func (c *Client) SetAccess(ctx context.Context, tenant, clientID string, in Access) (Access, error) {
	var out Access
	err := c.inTenant(ctx, http.MethodPut, tenant, assignmentsOf(clientID), in, &out)
	return out, err
}

func (c *Client) DeleteAccess(ctx context.Context, tenant, clientID, api string) error {
	return gone(c.inTenant(ctx, http.MethodPut, tenant, assignmentsOf(clientID), Access{API: api, Scopes: []string{}}, nil), clientNotFound, unknownAPI)
}

func assignmentsOf(clientID string) string {
	return "/clients/" + url.PathEscape(clientID) + "/assignments"
}

func first[T any](all []T, fits func(T) bool) (one T, ok bool) {
	if i := slices.IndexFunc(all, fits); i >= 0 {
		return all[i], true
	}
	return one, false
}
