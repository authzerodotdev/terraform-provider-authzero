package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type serviceAccess struct{ connected }

func newServiceAccess() resource.Resource { return &serviceAccess{} }

type serviceAccessModel struct {
	Application types.String `tfsdk:"application"`
	ClientID    types.String `tfsdk:"client_id"`
	API         types.String `tfsdk:"api"`
	Scopes      types.Set    `tfsdk:"scopes"`
}

func (*serviceAccess) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_service_access"
}

func (*serviceAccess) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "The scopes that a service may ask for at one API by itself, without a person.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"client_id":   fixedName("The client ID of the client. It needs the grant type `client_credentials`. A change takes the access away from the old client."),
			"api":         fixedName("The identifier of the API, such as `https://api.example.com`. A change takes the access to the old API away."),
			"scopes": schema.SetAttribute{
				ElementType: types.StringType, Required: true, MarkdownDescription: "The scopes, at least one. The API must have them.",
				Validators: []validator.Set{setvalidator.SizeAtLeast(1)},
			},
		},
	}
}

func (s *serviceAccess) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan serviceAccessModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.Access{API: plan.API.ValueString(), Scopes: listOf(ctx, plan.Scopes, &res.Diagnostics)}
	if res.Diagnostics.HasError() {
		return
	}
	_, exists, err := s.client.Access(ctx, plan.Application.ValueString(), plan.ClientID.ValueString(), in.API)
	if err == nil && exists {
		res.Diagnostics.AddAttributeError(path.Root("api"), "The service has access to this API already", "To manage it here, import it with APPLICATION/CLIENT_ID/API.")
		return
	}
	if err == nil {
		in, err = s.client.SetAccess(ctx, plan.Application.ValueString(), plan.ClientID.ValueString(), in)
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	plan.Scopes = setOf(in.Scopes)
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (s *serviceAccess) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state serviceAccessModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := s.client.Access(ctx, state.Application.ValueString(), state.ClientID.ValueString(), state.API.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.Scopes = setOf(now.Scopes)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (s *serviceAccess) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan serviceAccessModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.Access{API: plan.API.ValueString(), Scopes: listOf(ctx, plan.Scopes, &res.Diagnostics)}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := s.client.SetAccess(ctx, plan.Application.ValueString(), plan.ClientID.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	plan.Scopes = setOf(now.Scopes)
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (s *serviceAccess) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state serviceAccessModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := s.client.DeleteAccess(ctx, state.Application.ValueString(), state.ClientID.ValueString(), state.API.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*serviceAccess) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	const form = "APPLICATION/CLIENT_ID/API"
	named, address, ok := cutLast(req.ID)
	if !ok {
		res.Diagnostics.AddError("The import needs "+form, "Got "+req.ID+".")
		return
	}
	importInto(ctx, "client_id", form, clientID, resource.ImportStateRequest{ID: named}, res)
	res.Diagnostics.Append(res.State.SetAttribute(ctx, path.Root("api"), address)...)
}

func cutLast(id string) (named, address string, ok bool) {
	application, rest, _ := strings.Cut(id, "/")
	client, address, ok := strings.Cut(rest, "/")
	return application + "/" + client, address, ok && address != ""
}
