package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var roleName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

type role struct{ connected }

func newRole() resource.Resource { return &role{} }

type roleModel struct {
	Application types.String `tfsdk:"application"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Permissions types.Set    `tfsdk:"permissions"`
}

func (*role) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_role"
}

func (*role) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "A role of an application: a name for a list of permissions. People and services hold it in a tenant. Who holds it is not in the file.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"name":        fixedName("The name of the role, such as `editor`. A change replaces the role, and everybody who holds the old one loses it."),
			"description": optionalText("What the role is for."),
			"permissions": listAttribute("The names of the permissions. A change counts for everybody who holds the role from their next request."),
		},
	}
}

func (*role) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if !ends(ctx, req, res, "name") {
		return
	}
	var name types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &name)...)
	res.Diagnostics.AddWarning("People lose a role", "Everybody who holds the role "+name.ValueString()+" loses it.")
}

func (r *role) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan roleModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.Role{Name: plan.Name.ValueString(), Description: plan.Description.ValueString(), Permissions: listOf(ctx, plan.Permissions, &res.Diagnostics)}
	if res.Diagnostics.HasError() {
		return
	}
	made, err := r.client.CreateRole(ctx, plan.Application.ValueString(), in)
	if api.HasCode(err, "role_exists") {
		res.Diagnostics.AddAttributeError(path.Root("name"), "The application has this role already", "To manage it here, import it with APPLICATION/NAME.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, roleState(plan.Application, made))...)
}

func (r *role) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state roleModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := r.client.Role(ctx, state.Application.ValueString(), state.Name.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, roleState(state.Application, now))...)
	}
}

func (r *role) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var state, plan roleModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.RoleChanges{Description: changedOrCleared(state.Description, plan.Description), Permissions: changedList(ctx, state.Permissions, plan.Permissions, &res.Diagnostics)}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := r.client.ChangeRole(ctx, plan.Application.ValueString(), plan.Name.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, roleState(plan.Application, now))...)
}

func (r *role) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state roleModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteRole(ctx, state.Application.ValueString(), state.Name.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*role) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "name", "APPLICATION/NAME", roleName, req, res)
}

func roleState(application types.String, r api.Role) roleModel {
	return roleModel{Application: application, Name: types.StringValue(r.Name), Description: textOrNull(r.Description), Permissions: setOf(r.Permissions)}
}
