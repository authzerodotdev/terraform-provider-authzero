package provider

import (
	"context"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var permissionName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}:[a-z0-9_.:-]{1,96}$`)

type permission struct{ connected }

func newPermission() resource.Resource { return &permission{} }

type permissionModel struct {
	Application types.String `tfsdk:"application"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

func (*permission) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_permission"
}

func (*permission) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "A permission of an application. Roles are made of permissions.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"name":        fixedName("What is allowed, as `namespace:action`, such as `documents:read`. The namespaces `op` and `authzero` are reserved. A change replaces the permission, and every role loses the old one."),
			"description": optionalText("What the permission means, for the people who build roles."),
		},
	}
}

func (p *permission) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if p.client == nil || !ends(ctx, req, res, "name") {
		return
	}
	var state permissionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	roles, err := p.client.RolesWith(ctx, state.Application.ValueString(), state.Name.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	if len(roles) > 0 {
		res.Diagnostics.AddWarning("Roles lose a permission", "These roles have "+state.Name.ValueString()+" now and lose it: "+strings.Join(roles, ", ")+".")
	}
}

func (p *permission) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan permissionModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	_, exists, err := p.client.Permission(ctx, plan.Application.ValueString(), plan.Name.ValueString())
	if err == nil && exists {
		res.Diagnostics.AddAttributeError(path.Root("name"), "The application has this permission already", "To manage it here, import it with APPLICATION/NAME.")
		return
	}
	if err == nil {
		err = p.define(ctx, plan)
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (p *permission) define(ctx context.Context, plan permissionModel) error {
	_, err := p.client.DefinePermission(ctx, plan.Application.ValueString(), api.Permission{Name: plan.Name.ValueString(), Description: plan.Description.ValueString()})
	return err
}

func (p *permission) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state permissionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := p.client.Permission(ctx, state.Application.ValueString(), state.Name.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.Description = textOrNull(now.Description)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (p *permission) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan permissionModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := p.define(ctx, plan); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (p *permission) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state permissionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := p.client.DeletePermission(ctx, state.Application.ValueString(), state.Name.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*permission) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "name", "APPLICATION/NAME", permissionName, req, res)
}
