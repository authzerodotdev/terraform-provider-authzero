package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type vaultAccess struct{ connected }

func newVaultAccess() resource.Resource { return &vaultAccess{} }

type vaultAccessModel struct {
	Application types.String `tfsdk:"application"`
	Collection  types.String `tfsdk:"collection"`
	ClientID    types.String `tfsdk:"client_id"`
	Read        types.Bool   `tfsdk:"read"`
	Write       types.Bool   `tfsdk:"write"`
}

func (*vaultAccess) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_vault_access"
}

func (*vaultAccess) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "What a service may do by itself with the secrets of a collection.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"collection":  fixedName("The name of the collection. A change takes the access to the old collection away."),
			"client_id":   fixedName("The client ID of the client. It needs the grant type `client_credentials` and belongs to no tenant. A change takes the access away from the old client."),
			"read":        schema.BoolAttribute{Required: true, MarkdownDescription: "Whether it may list the secrets and read their values. It never reads a secret for Relay."},
			"write":       schema.BoolAttribute{Required: true, MarkdownDescription: "Whether it may store and delete secrets. This does not include reading."},
		},
	}
}

func (*vaultAccess) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, res *resource.ValidateConfigResponse) {
	var c vaultAccessModel
	res.Diagnostics.Append(req.Config.Get(ctx, &c)...)
	if c.Read.Equal(types.BoolValue(false)) && c.Write.Equal(types.BoolValue(false)) {
		res.Diagnostics.AddAttributeError(path.Root("read"), "The access allows nothing", "Give read, write or both, or leave the resource out.")
	}
}

func (v *vaultAccess) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan vaultAccessModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	_, exists, err := v.client.VaultAccess(ctx, plan.Application.ValueString(), plan.Collection.ValueString(), plan.ClientID.ValueString())
	if err == nil && exists {
		res.Diagnostics.AddAttributeError(path.Root("client_id"), "The service has access to this collection already", "To manage it here, import it with APPLICATION/COLLECTION/CLIENT_ID.")
		return
	}
	if err == nil {
		err = v.set(ctx, plan)
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (v *vaultAccess) set(ctx context.Context, plan vaultAccessModel) error {
	_, err := v.client.SetVaultAccess(ctx, plan.Application.ValueString(), plan.Collection.ValueString(), api.VaultAccess{ClientID: plan.ClientID.ValueString(), Read: plan.Read.ValueBool(), Write: plan.Write.ValueBool()})
	return err
}

func (v *vaultAccess) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state vaultAccessModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := v.client.VaultAccess(ctx, state.Application.ValueString(), state.Collection.ValueString(), state.ClientID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.Read, state.Write = types.BoolValue(now.Read), types.BoolValue(now.Write)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (v *vaultAccess) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan vaultAccessModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := v.set(ctx, plan); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (v *vaultAccess) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state vaultAccessModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := v.client.DeleteVaultAccess(ctx, state.Application.ValueString(), state.Collection.ValueString(), state.ClientID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*vaultAccess) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importPair(ctx, part{"collection", collectionName}, part{"client_id", clientID}, "APPLICATION/COLLECTION/CLIENT_ID", req, res)
}
