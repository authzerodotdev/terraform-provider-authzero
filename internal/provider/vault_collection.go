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

var collectionName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

type vaultCollection struct{ connected }

func newVaultCollection() resource.Resource { return &vaultCollection{} }

type vaultCollectionModel struct {
	Tenant      types.String `tfsdk:"tenant"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

func (*vaultCollection) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_vault_collection"
}

func (*vaultCollection) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "A collection of secrets in the Vault. A service gets access to a whole collection. A collection is deleted only when it is empty.",
		Attributes: map[string]schema.Attribute{
			"tenant":      tenantAttribute(),
			"name":        fixedName("The name of the collection, such as `services`: lowercase letters, digits and hyphens. A change replaces the collection."),
			"description": optionalText("What the secrets are for."),
		},
	}
}

func (v *vaultCollection) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan vaultCollectionModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	made, err := v.client.CreateCollection(ctx, plan.Tenant.ValueString(), api.Collection{Name: plan.Name.ValueString(), Description: plan.Description.ValueString()})
	if api.HasCode(err, "collection_exists") {
		res.Diagnostics.AddAttributeError(path.Root("name"), "The tenant has this collection already", "To manage it here, import it with TENANT/NAME.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, collectionState(plan.Tenant, made))...)
}

func (v *vaultCollection) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state vaultCollectionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := v.client.Collection(ctx, state.Tenant.ValueString(), state.Name.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, collectionState(state.Tenant, now))...)
	}
}

func (v *vaultCollection) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan vaultCollectionModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := v.client.DescribeCollection(ctx, plan.Tenant.ValueString(), plan.Name.ValueString(), plan.Description.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, collectionState(plan.Tenant, now))...)
}

func (v *vaultCollection) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state vaultCollectionModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := v.client.DeleteCollection(ctx, state.Tenant.ValueString(), state.Name.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*vaultCollection) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "name", "TENANT/NAME", collectionName, req, res)
}

func collectionState(tenant types.String, c api.Collection) vaultCollectionModel {
	return vaultCollectionModel{Tenant: tenant, Name: types.StringValue(c.Name), Description: textOrNull(c.Description)}
}
