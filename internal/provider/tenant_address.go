package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type tenantAddress struct{ connected }

func newTenantAddress() resource.Resource { return &tenantAddress{} }

type tenantAddressModel struct {
	Tenant types.String `tfsdk:"tenant"`
	Host   types.String `tfsdk:"host"`
	Issuer types.String `tfsdk:"issuer"`
}

func (*tenantAddress) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_tenant_address"
}

func (*tenantAddress) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "The address where people of a tenant sign in, and the issuer of its tokens. A tenant always has one, so destroying the resource changes nothing. The service client needs the role `tenant_owner`.",
		Attributes: map[string]schema.Attribute{
			"tenant": tenantAttribute(),
			"host": schema.StringAttribute{
				Required: true, MarkdownDescription: "A proven domain of the tenant, best as a reference to `authzero_domain_verification`, or its first address. After a change the old address works for 30 days. Passkeys and the redirect addresses of single sign-on connections have to be set up again.",
				Validators: []validator.String{canonicalDomain{}},
			},
			"issuer": schema.StringAttribute{Computed: true, MarkdownDescription: "The issuer in the tokens of the tenant."},
		},
	}
}

func (*tenantAddress) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		res.Diagnostics.AddWarning("The address of the tenant stays as it is", "A tenant always has one. Terraform only stops managing it.")
	}
	if req.Plan.Raw.IsNull() || req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	res.Diagnostics.AddWarning("The tenant moves to another address",
		"People sign in at the new address at once, unless it is the address already. Passkeys and the redirect addresses of single sign-on connections belong to the old one and have to be set up again. The old address still renews its tokens for 30 days.")
}

func (a *tenantAddress) move(ctx context.Context, plan tenantAddressModel, diags *diag.Diagnostics) tenantAddressModel {
	now, err := a.client.MoveTenant(ctx, plan.Tenant.ValueString(), plan.Host.ValueString())
	if err != nil {
		diags.AddError(failed, err.Error())
	}
	return addressState(plan.Tenant, now)
}

func (a *tenantAddress) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan tenantAddressModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if made := a.move(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, made)...)
	}
}

func (a *tenantAddress) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan tenantAddressModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if now := a.move(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, now)...)
	}
}

func (a *tenantAddress) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var tenant types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("tenant"), &tenant)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := a.client.Addresses(ctx, tenant.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, addressState(tenant, now))...)
}

func (*tenantAddress) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (*tenantAddress) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importTenant(ctx, req, res)
}

func addressState(tenant types.String, a api.Addresses) tenantAddressModel {
	return tenantAddressModel{Tenant: tenant, Host: types.StringValue(strings.TrimPrefix(a.Issuer, "https://")), Issuer: types.StringValue(a.Issuer)}
}
