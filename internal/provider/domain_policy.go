package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type domainPolicy struct{ connected }

func newDomainPolicy() resource.Resource { return &domainPolicy{} }

type domainPolicyModel struct {
	Application types.String `tfsdk:"application"`
	DecidedBy   types.String `tfsdk:"decided_by"`
}

func (*domainPolicy) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_domain_policy"
}

func (*domainPolicy) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "Who may say what the proven email domain of a tenant does. An application always has this setting, so there is one resource for each application, and destroying it changes nothing.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"decided_by": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "`administrators`: only you. `tenants`: also the administrators of a tenant, with the tenant API. `nobody`: every policy rests and does nothing. An application starts with `administrators`.",
				Validators:          []validator.String{stringvalidator.OneOf("administrators", "tenants", "nobody")},
			},
		},
	}
}

func (*domainPolicy) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		res.Diagnostics.AddWarning("The domain policy stays as it is", "An application always has it. Terraform only stops managing it.")
	}
}

func (p *domainPolicy) set(ctx context.Context, plan domainPolicyModel, diags *diag.Diagnostics) {
	if diags.HasError() {
		return
	}
	if _, err := p.client.SetDomainPolicy(ctx, plan.Application.ValueString(), api.DomainPolicy{DecidedBy: plan.DecidedBy.ValueString()}); err != nil {
		diags.AddError(failed, err.Error())
	}
}

func (p *domainPolicy) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan domainPolicyModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if p.set(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, plan)...)
	}
}

func (p *domainPolicy) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan domainPolicyModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if p.set(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, plan)...)
	}
}

func (p *domainPolicy) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := p.client.DomainPolicy(ctx, application.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, domainPolicyModel{Application: application, DecidedBy: types.StringValue(now.DecidedBy)})...)
}

func (*domainPolicy) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (*domainPolicy) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importApplication(ctx, req, res)
}
