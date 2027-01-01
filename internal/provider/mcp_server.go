package provider

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var namesByRoute = types.SetType{ElemType: types.StringType}

type mcpServer struct{ connected }

func newMCPServer() resource.Resource { return &mcpServer{} }

type mcpServerModel struct {
	Application  types.String `tfsdk:"application"`
	ID           types.String `tfsdk:"id"`
	Key          types.String `tfsdk:"key"`
	Name         types.String `tfsdk:"name"`
	Instructions types.String `tfsdk:"instructions"`
	Domain       types.String `tfsdk:"domain"`
	Routes       types.Map    `tfsdk:"routes"`
	Plans        types.Map    `tfsdk:"plans"`
	URL          types.String `tfsdk:"url"`
	Paused       types.Bool   `tfsdk:"paused"`
}

func (*mcpServer) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_mcp_server"
}

func namesAttribute(description string) schema.MapAttribute {
	return schema.MapAttribute{
		ElementType: namesByRoute, Optional: true, Computed: true, MarkdownDescription: description,
		Default:    mapdefault.StaticValue(types.MapValueMust(namesByRoute, map[string]attr.Value{})),
		Validators: []validator.Map{mapvalidator.ValueSetsAre(setvalidator.SizeAtLeast(1))},
	}
}

func (*mcpServer) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "An MCP server that Relay hosts for you. Its tools are `authzero_mcp_tool`, and they call your API through routes of Relay. The tools of an MCP server that you have already are not in a file: a person looks at each of them in the console and allows it. People sign in to it with the organizations of the application.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"id":          givenOut("The same as `key`. Use it in the tools, so that they are made again when the server is replaced."),
			"key":         fixedName("The name of the server in its address, such as `orders`: lowercase letters, digits and hyphens. A change replaces the server."),
			"name": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "The name that people see when they connect. Without it, the name is the key.",
				Validators:    []validator.String{stringvalidator.LengthBetween(1, 60), stringvalidator.RegexMatches(trimmed, "must have no spaces around it")},
				PlanModifiers: []planmodifier.String{likeTheKey{}},
			},
			"instructions": optionalText("Tells the agent what the server is for and how its tools belong together, at most 2,000 characters."),
			"domain":       optionalText("A verified domain of the application for the address of the server, such as `mcp.example.com`. Without it, the server is on the address of the application. People sign in again after a change."),
			"routes":       namesAttribute("The routes that the tools may use, by the `id` of `authzero_relay_route`, and the names of the permissions there. Routes that somebody added in the console are taken away."),
			"plans":        namesAttribute("The operations that agents may use in plans of their own, by route. Only operations that read are possible, at most 100. Without it, there are no plans."),
			"url":          givenOut("The address for clients."),
			"paused":       schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the server is paused. Servers are paused in the console, and Terraform leaves that as it is."},
		},
	}
}

func (*mcpServer) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res, "key") {
		var key types.String
		res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("key"), &key)...)
		res.Diagnostics.AddWarning("An MCP server is deleted", "Agents cannot use "+key.ValueString()+" from then on. Its tools go with it, also those that are not in the file.")
		return
	}
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var before, after types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("domain"), &before)...)
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("domain"), &after)...)
	if !after.Equal(before) {
		res.Diagnostics.Append(res.Plan.SetAttribute(ctx, path.Root("url"), types.StringUnknown())...)
		res.Diagnostics.AddWarning("The address of an MCP server changes", "Agents have to connect to the new address, and people sign in again.")
	}
}

func namesOf(ctx context.Context, m types.Map, diags *diag.Diagnostics) map[string][]string {
	out := map[string][]string{}
	if m.IsNull() || m.IsUnknown() {
		return out
	}
	diags.Append(m.ElementsAs(ctx, &out, false)...)
	for _, names := range out {
		slices.Sort(names)
	}
	return out
}

func (s *mcpServer) give(ctx context.Context, application, key string, before, after map[string][]string, diags *diag.Diagnostics) {
	for _, route := range slices.Sorted(maps.Keys(before)) {
		if _, stays := after[route]; stays {
			continue
		}
		if err := s.client.TakeRoute(ctx, application, key, route); err != nil {
			diags.AddAttributeError(path.Root("routes"), failed, err.Error())
			return
		}
	}
	for _, route := range slices.Sorted(maps.Keys(after)) {
		if slices.Equal(before[route], after[route]) {
			continue
		}
		if err := s.client.GiveRoute(ctx, application, key, api.MCPRoute{Route: route, Permissions: after[route]}); err != nil {
			diags.AddAttributeError(path.Root("routes").AtMapKey(route), failed, err.Error())
			return
		}
	}
}

func planning(all map[string][]string) *[]api.MCPPlanning {
	out := make([]api.MCPPlanning, 0, len(all))
	for _, route := range slices.Sorted(maps.Keys(all)) {
		out = append(out, api.MCPPlanning{Route: route, Operations: all[route]})
	}
	return &out
}

func warn(now api.MCPServer, diags *diag.Diagnostics) {
	for _, p := range now.Plans {
		if len(p.Closed) > 0 {
			diags.AddAttributeWarning(path.Root("plans").AtMapKey(p.Route), "Agents cannot use some of the operations in plans", "The route does not allow this server to read them, or the OpenAPI file does not have them: "+strings.Join(p.Closed, ", ")+".")
		}
	}
	for _, w := range now.Warnings {
		switch w.Code {
		case "many_tools":
			diags.AddWarning("The MCP server has many tools", "More than 20 are published, and agents choose worse.")
		case "similar_tools":
			diags.AddWarning("The MCP server has tools that are alike", "An agent may take one for the other: "+strings.Join(w.Tools, ", ")+".")
		}
	}
}

func (s *mcpServer) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan mcpServerModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	routes, plans := namesOf(ctx, plan.Routes, &res.Diagnostics), namesOf(ctx, plan.Plans, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}
	application, key := plan.Application.ValueString(), plan.Key.ValueString()
	made, err := s.client.CreateMCPServer(ctx, application, api.NewMCPServer{
		Key: key, Name: known(plan.Name, plan.Key).ValueString(), Instructions: plan.Instructions.ValueString(), Domain: plan.Domain.ValueString(),
	})
	if api.HasCode(err, "mcp_server_exists") {
		res.Diagnostics.AddAttributeError(path.Root("key"), "The application has this MCP server already", "To manage it here, import it with APPLICATION/KEY.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, mcpServerState(plan.Application, made))...)
	if s.give(ctx, application, key, nil, routes, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	in := api.MCPServerChanges{}
	if len(plans) > 0 {
		in.Plans = planning(plans)
	}
	s.finish(ctx, plan.Application, key, in, &res.Diagnostics, func(now mcpServerModel) { res.Diagnostics.Append(res.State.Set(ctx, now)...) })
}

func (s *mcpServer) finish(ctx context.Context, application types.String, key string, in api.MCPServerChanges, diags *diag.Diagnostics, keep func(mcpServerModel)) {
	now, err := s.client.ChangeMCPServer(ctx, application.ValueString(), key, in)
	if err != nil {
		diags.AddError(failed, err.Error())
		return
	}
	warn(now, diags)
	keep(mcpServerState(application, now))
}

func (s *mcpServer) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application, key types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("key"), &key)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := s.client.MCPServer(ctx, application.ValueString(), key.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, mcpServerState(application, now))...)
	}
}

func (s *mcpServer) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan, state mcpServerModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	before, after := namesOf(ctx, state.Routes, &res.Diagnostics), namesOf(ctx, plan.Routes, &res.Diagnostics)
	plansBefore, plans := namesOf(ctx, state.Plans, &res.Diagnostics), namesOf(ctx, plan.Plans, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}
	key := plan.Key.ValueString()
	if s.give(ctx, plan.Application.ValueString(), key, before, after, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	in := api.MCPServerChanges{
		Name: changedText(state.Name, known(plan.Name, plan.Key)), Instructions: changedOrCleared(state.Instructions, plan.Instructions), Domain: changedOrCleared(state.Domain, plan.Domain),
	}
	if !sameJSON(plansBefore, plans) {
		in.Plans = planning(plans)
	}
	s.finish(ctx, plan.Application, key, in, &res.Diagnostics, func(now mcpServerModel) {
		now.Paused = known(plan.Paused, now.Paused)
		res.Diagnostics.Append(res.State.Set(ctx, now)...)
	})
}

func (s *mcpServer) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state mcpServerModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := s.client.DeleteMCPServer(ctx, state.Application.ValueString(), state.Key.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*mcpServer) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "key", "APPLICATION/KEY", routeKey, req, res)
}

func mcpServerState(application types.String, now api.MCPServer) mcpServerModel {
	routes, plans := map[string]attr.Value{}, map[string]attr.Value{}
	for _, one := range now.Routes {
		routes[one.Route] = setOf(one.Permissions)
	}
	for _, one := range now.Plans {
		plans[one.Route] = setOf(one.Operations)
	}
	return mcpServerModel{
		Application: application, ID: types.StringValue(now.Key), Key: types.StringValue(now.Key), Name: types.StringValue(now.Name), Instructions: textOrNull(now.Instructions), Domain: textOrNull(now.Domain),
		Routes: types.MapValueMust(namesByRoute, routes), Plans: types.MapValueMust(namesByRoute, plans), URL: types.StringValue(now.URL), Paused: types.BoolValue(now.Paused),
	}
}
