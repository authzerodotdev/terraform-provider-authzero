package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type consentPolicy struct{ connected }

func newConsentPolicy() resource.Resource { return &consentPolicy{} }

type consentPolicyModel struct {
	Application types.String `tfsdk:"application"`
	AgentDays   types.Int64  `tfsdk:"agent_days"`
	UnusedDays  types.Int64  `tfsdk:"unused_days"`
	NewClients  types.String `tfsdk:"new_clients"`
}

func (*consentPolicy) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_consent_policy"
}

func daysAttribute(description string) schema.Int64Attribute {
	return schema.Int64Attribute{
		Optional: true, Computed: true, MarkdownDescription: description,
		Validators:    []validator.Int64{int64validator.Between(1, 365)},
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
	}
}

func (*consentPolicy) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "How long consent lasts, and who lets in a new client. An application always has this policy, so there is one resource for each application. It manages only the settings that the file names, and destroying it changes nothing.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"agent_days":  daysAttribute("The longest time that a person can allow an agent something for, from 1 to 365 days. It counts for consent from now on. An application starts with 30."),
			"unused_days": daysAttribute("Consent that no client used for so many days ends, from 1 to 365. It counts at once, also for consent from before. An application starts with 90."),
			"new_clients": choice("`people`: a person can allow any client. `administrators`: only what is approved with `authzero_preapproval` or in the console works, and what a person allowed before.", "people", "administrators"),
		},
	}
}

func (*consentPolicy) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		res.Diagnostics.AddWarning("The consent policy stays as it is", "An application always has it. Terraform only stops managing it.")
	}
}

func (p *consentPolicy) change(ctx context.Context, plan consentPolicyModel, diags *diag.Diagnostics) consentPolicyModel {
	if diags.HasError() {
		return plan
	}
	now, err := p.client.ConsentPolicy(ctx, plan.Application.ValueString())
	if err == nil {
		wanted := plan.over(consentState(plan.Application, now))
		now, err = p.client.SetConsentPolicy(ctx, plan.Application.ValueString(), api.ConsentPolicy{
			AgentDays: wanted.AgentDays.ValueInt64(), UnusedDays: wanted.UnusedDays.ValueInt64(), NewClients: wanted.NewClients.ValueString(),
		})
	}
	if err != nil {
		diags.AddError(failed, err.Error())
		return plan
	}
	return plan.over(consentState(plan.Application, now))
}

func (p *consentPolicy) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan consentPolicyModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if made := p.change(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, made)...)
	}
}

func (p *consentPolicy) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan consentPolicyModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if now := p.change(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, now)...)
	}
}

func (p *consentPolicy) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := p.client.ConsentPolicy(ctx, application.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, consentState(application, now))...)
}

func (*consentPolicy) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (*consentPolicy) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importApplication(ctx, req, res)
}

func consentState(application types.String, p api.ConsentPolicy) consentPolicyModel {
	return consentPolicyModel{Application: application, AgentDays: types.Int64Value(p.AgentDays), UnusedDays: types.Int64Value(p.UnusedDays), NewClients: types.StringValue(p.NewClients)}
}

func (m consentPolicyModel) over(now consentPolicyModel) consentPolicyModel {
	now.AgentDays, now.UnusedDays = known(m.AgentDays, now.AgentDays), known(m.UnusedDays, now.UnusedDays)
	now.NewClients = known(m.NewClients, now.NewClients)
	return now
}
