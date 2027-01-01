package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const serviceRolesForm = "APPLICATION/TENANT_ID/CLIENT_ID"

type serviceRoles struct{ connected }

func newServiceRoles() resource.Resource { return &serviceRoles{} }

type serviceRolesModel struct {
	Application types.String `tfsdk:"application"`
	TenantID    types.String `tfsdk:"tenant_id"`
	ClientID    types.String `tfsdk:"client_id"`
	Roles       types.Set    `tfsdk:"roles"`
}

func (*serviceRoles) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_service_roles"
}

func (*serviceRoles) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "All the roles that a service holds in the tenant it belongs to. Roles that somebody added in the console are taken away by the next `apply`.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"tenant_id":   fixedName("The ID of the tenant. The client has to belong to it: use the same `tenant_id` there."),
			"client_id":   fixedName("The client ID of the client. A change takes the roles away from the old client."),
			"roles": schema.SetAttribute{
				ElementType: types.StringType, Required: true,
				MarkdownDescription: "The names of the roles, at least one. An agent holds no role with a permission that changes who has access, such as `authzero:members.manage`.",
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
			},
		},
	}
}

func (s *serviceRoles) held(ctx context.Context, m serviceRolesModel) (roles []string, belongs bool, err error) {
	app, found, err := s.client.Client(ctx, m.Application.ValueString(), m.ClientID.ValueString())
	if err != nil || !found || app.TenantID != m.TenantID.ValueString() {
		return nil, false, err
	}
	roles, belongs, err = s.client.ServiceRoles(ctx, m.Application.ValueString(), m.ClientID.ValueString())
	return roles, belongs, err
}

func (s *serviceRoles) set(ctx context.Context, m *serviceRolesModel, diags *diag.Diagnostics) {
	roles := listOf(ctx, m.Roles, diags)
	if diags.HasError() {
		return
	}
	now, err := s.client.SetServiceRoles(ctx, m.Application.ValueString(), m.ClientID.ValueString(), roles)
	if err != nil {
		diags.AddError(failed, err.Error())
		return
	}
	m.Roles = setOf(now)
}

func (s *serviceRoles) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan serviceRolesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	roles, belongs, err := s.held(ctx, plan)
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !belongs:
		res.Diagnostics.AddAttributeError(path.Root("tenant_id"), "The client does not belong to this tenant", "Set tenant_id of the client to the same tenant.")
	case len(roles) > 0:
		res.Diagnostics.AddAttributeError(path.Root("client_id"), "The service holds roles in this tenant already", "To manage them here, import it with "+serviceRolesForm+".")
	default:
		s.set(ctx, &plan, &res.Diagnostics)
	}
	if !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, plan)...)
	}
}

func (s *serviceRoles) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state serviceRolesModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	roles, _, err := s.held(ctx, state)
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case len(roles) == 0:
		res.State.RemoveResource(ctx)
	default:
		state.Roles = setOf(roles)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (s *serviceRoles) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan serviceRolesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if s.set(ctx, &plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, plan)...)
	}
}

func (s *serviceRoles) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state serviceRolesModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := s.client.DeleteServiceRoles(ctx, state.Application.ValueString(), state.ClientID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*serviceRoles) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importPair(ctx, part{"tenant_id", uuid}, part{"client_id", clientID}, serviceRolesForm, req, res)
}
