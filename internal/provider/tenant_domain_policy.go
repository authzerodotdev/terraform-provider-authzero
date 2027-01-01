package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type tenantDomainPolicy struct{ connected }

func newTenantDomainPolicy() resource.Resource { return &tenantDomainPolicy{} }

type tenantDomainPolicyModel struct {
	Application types.String `tfsdk:"application"`
	TenantID    types.String `tfsdk:"tenant_id"`
	Domain      types.String `tfsdk:"domain"`
	Policy      types.String `tfsdk:"policy"`
}

func (*tenantDomainPolicy) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_tenant_domain_policy"
}

func (*tenantDomainPolicy) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "What happens to people who prove an email address at a domain of a tenant. The domain must be proven, and only one tenant can have a policy for it. It counts from now on: people who are there already are brought in in the console. After `destroy` nobody new comes in, and everybody stays what they are.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"tenant_id":   fixedName("The ID of the tenant, best as a reference to `authzero_tenant`."),
			"domain":      fixedDomain("The domain, best as a reference to `authzero_tenant_domain_verification`, so that it is proven first."),
			"policy": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "`join`: they become members, without a role. `manage`: the tenant also manages their accounts and can suspend them everywhere. `none`: nothing happens.",
				Validators:          []validator.String{stringvalidator.OneOf(api.PolicyNone, "join", "manage")},
			},
		},
	}
}

func (p *tenantDomainPolicy) set(ctx context.Context, m tenantDomainPolicyModel, diags *diag.Diagnostics) {
	_, err := p.client.SetTenantDomainPolicy(ctx, m.Application.ValueString(), m.TenantID.ValueString(), m.Domain.ValueString(), m.Policy.ValueString())
	if api.HasCode(err, "domain_not_verified") {
		diags.AddAttributeError(path.Root("domain"), "The domain is not proven", "Prove it with authzero_tenant_domain_verification, and refer to the domain of that resource here.")
		return
	}
	if err != nil {
		diags.AddError(failed, err.Error())
	}
}

func (p *tenantDomainPolicy) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan tenantDomainPolicyModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := p.client.TenantDomain(ctx, plan.Application.ValueString(), plan.TenantID.ValueString(), plan.Domain.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.Diagnostics.AddAttributeError(path.Root("domain"), "There is no such domain", fmt.Sprintf("The tenant %s does not have the domain %s.", plan.TenantID.ValueString(), plan.Domain.ValueString()))
	case now.Policy != api.PolicyNone:
		res.Diagnostics.AddAttributeError(path.Root("domain"), "The domain has a policy already", "To manage it here, import it with "+tenantDomainForm+".")
	default:
		p.set(ctx, plan, &res.Diagnostics)
	}
	if !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, plan)...)
	}
}

func (p *tenantDomainPolicy) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state tenantDomainPolicyModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := p.client.TenantDomain(ctx, state.Application.ValueString(), state.TenantID.ValueString(), state.Domain.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.Policy = types.StringValue(now.Policy)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (p *tenantDomainPolicy) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan tenantDomainPolicyModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if p.set(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, plan)...)
	}
}

func (p *tenantDomainPolicy) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state tenantDomainPolicyModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := p.client.EndTenantDomainPolicy(ctx, state.Application.ValueString(), state.TenantID.ValueString(), state.Domain.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*tenantDomainPolicy) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importPair(ctx, part{"tenant_id", uuid}, part{"domain", hostName}, tenantDomainForm, req, res)
}
