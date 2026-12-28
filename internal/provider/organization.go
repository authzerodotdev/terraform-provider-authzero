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

type organization struct{ connected }

func newOrganization() resource.Resource { return &organization{} }

type organizationModel struct {
	Tenant      types.String `tfsdk:"tenant"`
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	AllowedAPIs types.Set    `tfsdk:"allowed_resources"`
}

func (*organization) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_organization"
}

func (*organization) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	displayName := optionalText("The name that people see. Without it they see `name`.")
	displayName.Validators = append(displayName.Validators, stringvalidator.RegexMatches(trimmed, "must have no spaces around it"))
	res.Schema = schema.Schema{
		MarkdownDescription: "An organization of a tenant, such as a company that uses your product. Its members are people, and they are not in the file.",
		Attributes: map[string]schema.Attribute{
			"tenant":       tenantAttribute(),
			"id":           givenOut("The ID that AuthZero chose. Tokens carry it as `org_id`."),
			"name":         schema.StringAttribute{Required: true, MarkdownDescription: "The short name, unique in the tenant, with lowercase letters, digits and hyphens. An application can name the organization with it when a person signs in."},
			"display_name": displayName,
			"allowed_resources": schema.SetAttribute{
				ElementType: types.StringType, Optional: true,
				MarkdownDescription: "The identifiers of the APIs that members can get tokens for in the name of the organization. Without it, all APIs. An empty list means none.",
			},
		},
	}
}

func (*organization) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if !ends(ctx, req, res) {
		return
	}
	var name types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("name"), &name)...)
	res.Diagnostics.AddWarning("An organization is deleted for good", name.ValueString()+" loses its members, their roles and everything they allowed in it. The people themselves stay.")
}

func (o *organization) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan organizationModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.NewOrganization{Name: plan.Name.ValueString(), DisplayName: plan.DisplayName.ValueString(), AllowedAPIs: listOrNone(ctx, plan.AllowedAPIs, &res.Diagnostics)}
	if res.Diagnostics.HasError() {
		return
	}
	made, err := o.client.CreateOrganization(ctx, plan.Tenant.ValueString(), in)
	if api.HasCode(err, "organization_exists") {
		res.Diagnostics.AddAttributeError(path.Root("name"), "The tenant has an organization with this name already", "To manage it here, import it with TENANT/ID.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, organizationState(plan.Tenant, made))...)
}

func (o *organization) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state organizationModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := o.client.Organization(ctx, state.Tenant.ValueString(), state.ID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, organizationState(state.Tenant, now))...)
	}
}

func (o *organization) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var state, plan organizationModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.OrganizationChanges{Name: changedText(state.Name, plan.Name), DisplayName: changedOrCleared(state.DisplayName, plan.DisplayName)}
	if !plan.AllowedAPIs.Equal(state.AllowedAPIs) {
		list := listOrNone(ctx, plan.AllowedAPIs, &res.Diagnostics)
		in.AllowedAPIs = &list
	}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := o.client.ChangeOrganization(ctx, plan.Tenant.ValueString(), plan.ID.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, organizationState(plan.Tenant, now))...)
}

func (o *organization) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state organizationModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := o.client.DeleteOrganization(ctx, state.Tenant.ValueString(), state.ID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*organization) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "id", "TENANT/ID", uuid, req, res)
}

func organizationState(tenant types.String, o api.Organization) organizationModel {
	allowed := types.SetNull(types.StringType)
	if o.AllowedAPIs != nil {
		allowed = setOf(o.AllowedAPIs)
	}
	return organizationModel{Tenant: tenant, ID: types.StringValue(o.ID), Name: types.StringValue(o.Name), DisplayName: textOrNull(o.DisplayName), AllowedAPIs: allowed}
}

func listOrNone(ctx context.Context, set types.Set, diags *diag.Diagnostics) []string {
	if set.IsNull() {
		return nil
	}
	return listOf(ctx, set, diags)
}
