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
	noTenant           = "no_tenant"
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

func (c *Caller) Permission(ctx context.Context, application, name string) (Permission, bool, error) {
	var out permissions
	err := c.inApplication(ctx, http.MethodGet, application, "/permissions", nil, &out)
	p, ok := out.named(name)
	return p, ok, err
}

func (c *Caller) DefinePermission(ctx context.Context, application string, in Permission) (Permission, error) {
	var out permissions
	err := c.inApplication(ctx, http.MethodPost, application, "/permissions", permissions{[]Permission{in}}, &out)
	p, _ := out.named(in.Name)
	return p, err
}

func (c *Caller) DeletePermission(ctx context.Context, application, name string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, "/permissions/"+url.PathEscape(name), nil, nil), permissionNotFound)
}

func (c *Caller) RolesWith(ctx context.Context, application, permission string) ([]string, error) {
	var out struct {
		Roles []Role `json:"roles"`
	}
	err := c.inApplication(ctx, http.MethodGet, application, "/roles", nil, &out)
	var names []string
	for _, r := range out.Roles {
		if slices.Contains(r.Permissions, permission) {
			names = append(names, r.Name)
		}
	}
	return names, err
}

func (c *Caller) CreateRole(ctx context.Context, application string, in Role) (Role, error) {
	var out Role
	err := c.inApplication(ctx, http.MethodPost, application, "/roles", in, &out)
	return out, err
}

func (c *Caller) Role(ctx context.Context, application, name string) (Role, bool, error) {
	var out Role
	err := c.inApplication(ctx, http.MethodGet, application, "/roles/"+url.PathEscape(name), nil, &out)
	return found(out, "", err, roleNotFound)
}

func (c *Caller) ChangeRole(ctx context.Context, application, name string, in RoleChanges) (Role, error) {
	var out Role
	err := c.inApplication(ctx, http.MethodPatch, application, "/roles/"+url.PathEscape(name), in, &out)
	return out, err
}

func (c *Caller) DeleteRole(ctx context.Context, application, name string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, "/roles/"+url.PathEscape(name), nil, nil), roleNotFound)
}

func (c *Caller) Access(ctx context.Context, application, clientID, api string) (Access, bool, error) {
	var out struct {
		Assignments []Access `json:"assignments"`
	}
	err := c.inApplication(ctx, http.MethodGet, application, assignmentsOf(clientID), nil, &out)
	if HasCode(err, clientNotFound) {
		return Access{}, false, nil
	}
	a, ok := first(out.Assignments, func(one Access) bool { return one.API == api })
	return a, ok, err
}

func (c *Caller) SetAccess(ctx context.Context, application, clientID string, in Access) (Access, error) {
	var out Access
	err := c.inApplication(ctx, http.MethodPut, application, assignmentsOf(clientID), in, &out)
	return out, err
}

func (c *Caller) DeleteAccess(ctx context.Context, application, clientID, api string) error {
	return gone(c.inApplication(ctx, http.MethodPut, application, assignmentsOf(clientID), Access{API: api, Scopes: []string{}}, nil), clientNotFound, unknownAPI)
}

type heldRoles struct {
	Roles []string `json:"roles"`
}

func (c *Caller) ServiceRoles(ctx context.Context, application, clientID string) ([]string, bool, error) {
	var out heldRoles
	err := c.inApplication(ctx, http.MethodGet, application, rolesOf(clientID), nil, &out)
	return found(out.Roles, "", err, clientNotFound)
}

func (c *Caller) SetServiceRoles(ctx context.Context, application, clientID string, roles []string) ([]string, error) {
	var out heldRoles
	err := c.inApplication(ctx, http.MethodPut, application, rolesOf(clientID), heldRoles{roles}, &out)
	return out.Roles, err
}

func (c *Caller) DeleteServiceRoles(ctx context.Context, application, clientID string) error {
	return gone(c.inApplication(ctx, http.MethodPut, application, rolesOf(clientID), heldRoles{[]string{}}, nil), clientNotFound, noTenant)
}

func rolesOf(clientID string) string {
	return "/clients/" + url.PathEscape(clientID) + "/roles"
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
