package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type tenant struct{ connected }

func newTenant() resource.Resource { return &tenant{} }

type tenantModel struct {
	Application types.String `tfsdk:"application"`
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	AllowedAPIs types.Set    `tfsdk:"allowed_resources"`
}

func (*tenant) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_tenant"
}

func (*tenant) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	displayName := optionalText("The name that people see. Without it they see `name`.")
	displayName.Validators = append(displayName.Validators, stringvalidator.RegexMatches(trimmed, "must have no spaces around it"))
	res.Schema = schema.Schema{
		MarkdownDescription: "A tenant of an application, such as a company that uses your product. Its members are people, and they are not in the file.",
		Attributes: map[string]schema.Attribute{
			"application":  applicationAttribute(),
			"id":           givenOut("The ID that AuthZero chose. Tokens carry it as `tenant_id`."),
			"name":         schema.StringAttribute{Required: true, MarkdownDescription: "The short name, unique in the application, with lowercase letters, digits and hyphens. A client can name the tenant with it when a person signs in."},
			"display_name": displayName,
			"allowed_resources": schema.SetAttribute{
				ElementType: types.StringType, Optional: true,
				MarkdownDescription: "The identifiers of the APIs that members can get tokens for in the name of the tenant. Without it, all APIs. An empty list means none.",
			},
		},
	}
}

func (*tenant) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if !ends(ctx, req, res) {
		return
	}
	var name types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &name)...)
	res.Diagnostics.AddWarning("A tenant is deleted for good", name.ValueString()+" loses its members, their roles and everything they allowed in it. The people themselves stay.")
}

func (o *tenant) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan tenantModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.NewTenant{Name: plan.Name.ValueString(), DisplayName: plan.DisplayName.ValueString(), AllowedAPIs: listOrNone(ctx, plan.AllowedAPIs, &res.Diagnostics)}
	if res.Diagnostics.HasError() {
		return
	}
	made, err := o.client.CreateTenant(ctx, plan.Application.ValueString(), in)
	if api.HasCode(err, "tenant_exists") {
		res.Diagnostics.AddAttributeError(path.Root("name"), "The application has a tenant with this name already", "To manage it here, import it with APPLICATION/ID.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, tenantState(plan.Application, made))...)
}

func (o *tenant) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state tenantModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := o.client.Tenant(ctx, state.Application.ValueString(), state.ID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, tenantState(state.Application, now))...)
	}
}

func (o *tenant) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var state, plan tenantModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.TenantChanges{Name: changedText(state.Name, plan.Name), DisplayName: changedOrCleared(state.DisplayName, plan.DisplayName)}
	if !plan.AllowedAPIs.Equal(state.AllowedAPIs) {
		list := listOrNone(ctx, plan.AllowedAPIs, &res.Diagnostics)
		in.AllowedAPIs = &list
	}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := o.client.ChangeTenant(ctx, plan.Application.ValueString(), plan.ID.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, tenantState(plan.Application, now))...)
}

func (o *tenant) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state tenantModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := o.client.DeleteTenant(ctx, state.Application.ValueString(), state.ID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*tenant) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "id", "APPLICATION/ID", uuid, req, res)
}

func tenantState(application types.String, o api.Tenant) tenantModel {
	allowed := types.SetNull(types.StringType)
	if o.AllowedAPIs != nil {
		allowed = setOf(o.AllowedAPIs)
	}
	return tenantModel{Application: application, ID: types.StringValue(o.ID), Name: types.StringValue(o.Name), DisplayName: textOrNull(o.DisplayName), AllowedAPIs: allowed}
}

func listOrNone(ctx context.Context, set types.Set, diags *diag.Diagnostics) []string {
	if set.IsNull() {
		return nil
	}
	return listOf(ctx, set, diags)
}
