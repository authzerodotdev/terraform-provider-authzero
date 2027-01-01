package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

const (
	apiNotDescribed    = "api_not_described"
	mcpServerNotFound  = "mcp_server_not_found"
	mcpServerNotListed = "mcp_server_not_listed"
	mcpToolNotFound    = "mcp_tool_not_found"
)

type ToolProblem struct {
	At      string `json:"at"`
	Message string `json:"message"`
}

type UnfitTool struct {
	Server   string        `json:"mcp_server"`
	Tool     string        `json:"tool"`
	Problems []ToolProblem `json:"problems"`
}

type APIDescription struct {
	Title     string      `json:"title"`
	Version   string      `json:"version"`
	Unfit     []UnfitTool `json:"unfit"`
	CreatedAt string      `json:"created_at"`
}

type GraphQLDescription struct {
	Schema     string            `json:"schema"`
	Operations string            `json:"operations"`
	Scalars    map[string]string `json:"scalars,omitempty"`
}

type NewAPIDescription struct {
	Document    *string             `json:"document,omitempty"`
	Descriptors *string             `json:"descriptors,omitempty"`
	GraphQL     *GraphQLDescription `json:"graphql,omitempty"`
}

type MCPRoute struct {
	Route       string   `json:"route,omitempty"`
	Permissions []string `json:"permissions"`
}

type MCPPlanning struct {
	Route      string   `json:"route"`
	Operations []string `json:"operations"`
	Closed     []string `json:"closed,omitempty"`
}

type MCPWarning struct {
	Code  string   `json:"code"`
	Tools []string `json:"tools"`
}

type MCPServer struct {
	Key          string        `json:"key"`
	Name         string        `json:"name"`
	Instructions string        `json:"instructions"`
	Domain       string        `json:"domain"`
	Paused       bool          `json:"paused"`
	URL          string        `json:"url"`
	Routes       []MCPRoute    `json:"routes"`
	Plans        []MCPPlanning `json:"plans"`
	Warnings     []MCPWarning  `json:"warnings"`
}

type NewMCPServer struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	Instructions string `json:"instructions,omitempty"`
	Domain       string `json:"domain,omitempty"`
}

type MCPServerChanges struct {
	Name         *string        `json:"name,omitempty"`
	Instructions *string        `json:"instructions,omitempty"`
	Domain       *string        `json:"domain,omitempty"`
	Paused       *bool          `json:"paused,omitempty"`
	Plans        *[]MCPPlanning `json:"plans,omitempty"`
}

type MCPTool struct {
	Name      string `json:"name"`
	Route     string `json:"route"`
	State     string `json:"state"`
	Latest    int64  `json:"latest_version"`
	Published int64  `json:"published_version"`
}

type MCPToolSource struct {
	Route  string          `json:"route"`
	Source json.RawMessage `json:"source"`
}

func (c *Caller) DescribeAPI(ctx context.Context, application, key string, in NewAPIDescription) (APIDescription, error) {
	var out APIDescription
	err := c.inApplication(ctx, http.MethodPut, application, described(key), in, &out)
	return out, err
}

func (c *Caller) APIDescription(ctx context.Context, application, key string) (APIDescription, bool, error) {
	var out APIDescription
	err := c.inApplication(ctx, http.MethodGet, application, described(key), nil, &out)
	return found(out, "", err, routeNotFound, apiNotDescribed)
}

func (c *Caller) ForgetAPI(ctx context.Context, application, key string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, described(key), nil, nil), routeNotFound, apiNotDescribed)
}

func (c *Caller) CreateMCPServer(ctx context.Context, application string, in NewMCPServer) (MCPServer, error) {
	var out MCPServer
	err := c.inApplication(ctx, http.MethodPost, application, "/relay/mcp-servers", in, &out)
	return out, err
}

func (c *Caller) MCPServer(ctx context.Context, application, key string) (MCPServer, bool, error) {
	var out MCPServer
	err := c.inApplication(ctx, http.MethodGet, application, mcpServer(key), nil, &out)
	return found(out, "", err, mcpServerNotFound)
}

func (c *Caller) ChangeMCPServer(ctx context.Context, application, key string, in MCPServerChanges) (MCPServer, error) {
	var out MCPServer
	err := c.inApplication(ctx, http.MethodPatch, application, mcpServer(key), in, &out)
	return out, err
}

func (c *Caller) DeleteMCPServer(ctx context.Context, application, key string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, mcpServer(key), nil, nil), mcpServerNotFound)
}

func (c *Caller) GiveRoute(ctx context.Context, application, server string, in MCPRoute) error {
	address := mcpRoute(in.Route, server)
	in.Route = ""
	return c.inApplication(ctx, http.MethodPut, application, address, in, nil)
}

func (c *Caller) TakeRoute(ctx context.Context, application, server, key string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, mcpRoute(key, server), nil, nil), routeNotFound, mcpServerNotListed)
}

func (c *Caller) MCPTool(ctx context.Context, application, server, name string) (MCPTool, bool, error) {
	var out MCPTool
	err := c.inApplication(ctx, http.MethodGet, application, mcpTool(server, name), nil, &out)
	return found(out, "", err, mcpServerNotFound, mcpToolNotFound)
}

func (c *Caller) MCPToolVersion(ctx context.Context, application, server, name string, version int64) (MCPToolSource, bool, error) {
	var out MCPToolSource
	err := c.inApplication(ctx, http.MethodGet, application, mcpTool(server, name)+"/versions/"+strconv.FormatInt(version, 10), nil, &out)
	return found(out, "", err, mcpServerNotFound, mcpToolNotFound, "version_not_found")
}

func (c *Caller) CreateMCPTool(ctx context.Context, application, server string, in MCPToolSource) (MCPTool, error) {
	var out MCPTool
	err := c.inApplication(ctx, http.MethodPost, application, mcpServer(server)+"/tools", in, &out)
	return out, err
}

func (c *Caller) AddMCPToolVersion(ctx context.Context, application, server, name string, in MCPToolSource) (int64, error) {
	var out struct {
		Version int64 `json:"version"`
	}
	err := c.inApplication(ctx, http.MethodPost, application, mcpTool(server, name)+"/versions", in, &out)
	return out.Version, err
}

func (c *Caller) PublishMCPTool(ctx context.Context, application, server, name string, version int64) (MCPTool, error) {
	var out MCPTool
	err := c.inApplication(ctx, http.MethodPut, application, mcpTool(server, name)+"/publication", map[string]int64{"version": version}, &out)
	return out, err
}

func (c *Caller) UnpublishMCPTool(ctx context.Context, application, server, name string) (MCPTool, error) {
	var out MCPTool
	err := c.inApplication(ctx, http.MethodDelete, application, mcpTool(server, name)+"/publication", nil, &out)
	return out, err
}

func (c *Caller) DeleteMCPTool(ctx context.Context, application, server, name string) error {
	return gone(c.inApplication(ctx, http.MethodDelete, application, mcpTool(server, name), nil, nil), mcpServerNotFound, mcpToolNotFound)
}

func described(key string) string { return route(key) + "/api-description" }

func mcpServer(key string) string { return "/relay/mcp-servers/" + url.PathEscape(key) }

func mcpRoute(key, server string) string {
	return route(key) + "/mcp-servers/" + url.PathEscape(server)
}

func mcpTool(server, name string) string {
	return mcpServer(server) + "/tools/" + url.PathEscape(name)
}
