package provider

import (
	"context"
	"encoding/json"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var toolName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

type mcpTool struct{ connected }

func newMCPTool() resource.Resource { return &mcpTool{} }

type mcpToolModel struct {
	Application types.String `tfsdk:"application"`
	Server      types.String `tfsdk:"server"`
	Route       types.String `tfsdk:"route"`
	Source      toolSource   `tfsdk:"source"`
	Published   types.Bool   `tfsdk:"published"`
	Name        types.String `tfsdk:"name"`
	Version     types.Int64  `tfsdk:"version"`
	State       types.String `tfsdk:"state"`
}

func (*mcpTool) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_mcp_tool"
}

func (*mcpTool) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "A tool of an MCP server. It is checked against the OpenAPI file of the route, so let it depend on `authzero_api_description`: use its `route` here. Every change is a new version, and agents see it the next time they list the tools.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"server":      fixedName("The MCP server: use the `id` of `authzero_mcp_server`."),
			"route":       schema.StringAttribute{Required: true, MarkdownDescription: "The route that the tool calls: use the `route` of `authzero_api_description`."},
			"source": schema.StringAttribute{
				CustomType: toolSourceType{}, Required: true, PlanModifiers: []planmodifier.String{sameTool{}},
				MarkdownDescription: "The tool in the language `authzero.tool/v1`, as JSON, such as `file(\"get_order.json\")` or `jsonencode({…})`. The console and the SDKs draft one for each operation. A change of the `name` in it replaces the tool.",
			},
			"published": flag(true, "Whether agents can use the latest version. With `false`, no agent sees the tool. The default is `true`."),
			"name":      schema.StringAttribute{Computed: true, MarkdownDescription: "The name in the source."},
			"version":   schema.Int64Attribute{Computed: true, MarkdownDescription: "The latest version."},
			"state":     schema.StringAttribute{Computed: true, MarkdownDescription: "`open` when agents can use it, `draft` when it is not published, and `not_given` when the route does not let the server do everything that the tool needs."},
		},
	}
}

func (*mcpTool) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var source toolSource
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("source"), &source)...)
	name := source.name()
	if res.Diagnostics.HasError() || name == "" {
		return
	}
	res.Diagnostics.Append(res.Plan.SetAttribute(ctx, path.Root("name"), name)...)
	if req.State.Raw.IsNull() {
		return
	}
	var before, after mcpToolModel
	res.Diagnostics.Append(req.State.Get(ctx, &before)...)
	res.Diagnostics.Append(res.Plan.Get(ctx, &after)...)
	if res.Diagnostics.HasError() {
		return
	}
	if before.Name.ValueString() != name {
		res.RequiresReplace = append(res.RequiresReplace, path.Root("source"))
		return
	}
	if after.Route.Equal(before.Route) && after.Published.Equal(before.Published) && sameDocument(before.Source.ValueString(), after.Source.ValueString()) {
		after.Version, after.State = before.Version, before.State
		res.Diagnostics.Append(res.Plan.Set(ctx, after)...)
	}
}

func (m mcpToolModel) sent() api.MCPToolSource {
	return api.MCPToolSource{Route: m.Route.ValueString(), Source: json.RawMessage(m.Source.ValueString())}
}

func (m *mcpToolModel) see(now api.MCPTool) {
	m.Name, m.Version, m.State = types.StringValue(now.Name), types.Int64Value(now.Latest), types.StringValue(now.State)
	m.Published = types.BoolValue(now.Published > 0 && now.Published == now.Latest)
}

func (t *mcpTool) publish(ctx context.Context, plan mcpToolModel, now api.MCPTool, diags *diag.Diagnostics) api.MCPTool {
	application, server, err := plan.Application.ValueString(), plan.Server.ValueString(), error(nil)
	switch wanted := plan.Published.ValueBool(); {
	case wanted && now.Published != now.Latest:
		now, err = t.client.PublishMCPTool(ctx, application, server, now.Name, now.Latest)
	case !wanted && now.Published > 0:
		now, err = t.client.UnpublishMCPTool(ctx, application, server, now.Name)
	}
	if err != nil {
		diags.AddAttributeError(path.Root("published"), failed, err.Error())
		return now
	}
	if now.State == "not_given" {
		diags.AddWarning("Agents do not see the tool "+now.Name, "The route does not let the MCP server do everything that the tool needs. Give it the permissions in routes of authzero_mcp_server.")
	}
	return now
}

func (t *mcpTool) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan mcpToolModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	made, err := t.client.CreateMCPTool(ctx, plan.Application.ValueString(), plan.Server.ValueString(), plan.sent())
	if api.HasCode(err, "mcp_tool_exists") {
		res.Diagnostics.AddAttributeError(path.Root("source"), "The MCP server has a tool with this name already", "To manage it here, import it with APPLICATION/SERVER/TOOL.")
		return
	}
	if err != nil {
		res.Diagnostics.AddAttributeError(path.Root("source"), failed, err.Error())
		return
	}
	kept := plan
	kept.see(made)
	res.Diagnostics.Append(res.State.Set(ctx, kept)...)
	if made = t.publish(ctx, plan, made, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	plan.see(made)
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (t *mcpTool) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state mcpToolModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	application, server := state.Application.ValueString(), state.Server.ValueString()
	now, found, err := t.client.MCPTool(ctx, application, server, state.Name.ValueString())
	var latest api.MCPToolSource
	if err == nil && found {
		latest, found, err = t.client.MCPToolVersion(ctx, application, server, now.Name, now.Latest)
	}
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.Route, state.Source = types.StringValue(latest.Route), newToolSource(latest.Source)
		state.see(now)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (t *mcpTool) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan, state mcpToolModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	application, server, name := plan.Application.ValueString(), plan.Server.ValueString(), state.Name.ValueString()
	if !plan.Route.Equal(state.Route) || !sameDocument(plan.Source.ValueString(), state.Source.ValueString()) {
		if _, err := t.client.AddMCPToolVersion(ctx, application, server, name, plan.sent()); err != nil {
			res.Diagnostics.AddAttributeError(path.Root("source"), failed, err.Error())
			return
		}
	}
	now, found, err := t.client.MCPTool(ctx, application, server, name)
	if err != nil || !found {
		res.Diagnostics.AddError(failed, "The tool "+name+" cannot be read: "+reason(err))
		return
	}
	kept := plan
	kept.see(now)
	res.Diagnostics.Append(res.State.Set(ctx, kept)...)
	if now = t.publish(ctx, plan, now, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	plan.see(now)
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func reason(err error) string {
	if err == nil {
		return "it does not exist any more"
	}
	return err.Error()
}

func (t *mcpTool) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state mcpToolModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := t.client.DeleteMCPTool(ctx, state.Application.ValueString(), state.Server.ValueString(), state.Name.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*mcpTool) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importPair(ctx, part{"server", routeKey}, part{"name", toolName}, "APPLICATION/SERVER/TOOL", req, res)
}
