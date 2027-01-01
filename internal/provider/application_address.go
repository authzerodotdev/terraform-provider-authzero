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

type applicationAddress struct{ connected }

func newApplicationAddress() resource.Resource { return &applicationAddress{} }

type applicationAddressModel struct {
	Application types.String `tfsdk:"application"`
	Host        types.String `tfsdk:"host"`
	Issuer      types.String `tfsdk:"issuer"`
}

func (*applicationAddress) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_application_address"
}

func (*applicationAddress) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "The address where people of an application sign in, and the issuer of its tokens. An application always has one, so destroying the resource changes nothing. The service client needs the role `application_owner`.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"host": schema.StringAttribute{
				Required: true, MarkdownDescription: "A proven domain of the application, best as a reference to `authzero_domain_verification`, or its first address. After a change the old address works for 30 days. Passkeys and the redirect addresses of single sign-on connections have to be set up again.",
				Validators: []validator.String{canonicalDomain{}},
			},
			"issuer": schema.StringAttribute{Computed: true, MarkdownDescription: "The issuer in the tokens of the application."},
		},
	}
}

func (*applicationAddress) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		res.Diagnostics.AddWarning("The address of the application stays as it is", "An application always has one. Terraform only stops managing it.")
	}
	if req.Plan.Raw.IsNull() || req.Plan.Raw.Equal(req.State.Raw) {
		return
	}
	res.Diagnostics.AddWarning("The application moves to another address",
		"People sign in at the new address at once, unless it is the address already. Passkeys and the redirect addresses of single sign-on connections belong to the old one and have to be set up again. The old address still renews its tokens for 30 days.")
}

func (a *applicationAddress) move(ctx context.Context, plan applicationAddressModel, diags *diag.Diagnostics) applicationAddressModel {
	now, err := a.client.MoveApplication(ctx, plan.Application.ValueString(), plan.Host.ValueString())
	if err != nil {
		diags.AddError(failed, err.Error())
	}
	return addressState(plan.Application, now)
}

func (a *applicationAddress) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan applicationAddressModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if made := a.move(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, made)...)
	}
}

func (a *applicationAddress) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan applicationAddressModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if now := a.move(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, now)...)
	}
}

func (a *applicationAddress) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := a.client.Addresses(ctx, application.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, addressState(application, now))...)
}

func (*applicationAddress) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (*applicationAddress) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importApplication(ctx, req, res)
}

func addressState(application types.String, a api.Addresses) applicationAddressModel {
	return applicationAddressModel{Application: application, Host: types.StringValue(strings.TrimPrefix(a.Issuer, "https://")), Issuer: types.StringValue(a.Issuer)}
}
