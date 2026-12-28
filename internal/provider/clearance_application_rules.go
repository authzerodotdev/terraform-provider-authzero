package provider

import (
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type clearanceApplicationRules struct{ connected }

func newClearanceApplicationRules() resource.Resource { return &clearanceApplicationRules{} }

type applicationRulesModel struct {
	Tenant types.String      `tfsdk:"tenant"`
	Rules  []applicationRule `tfsdk:"rules"`
}

type applicationRule struct {
	Name         types.String      `tfsdk:"name"`
	ResourceType types.String      `tfsdk:"resource_type"`
	Actions      []string          `tfsdk:"actions"`
	Ask          types.String      `tfsdk:"ask"`
	Approval     clearanceQuestion `tfsdk:"approval"`
}

func (*clearanceApplicationRules) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_clearance_application_rules"
}

func (*clearanceApplicationRules) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "When people have to agree before your own applications let an agent do something. There is one resource for each tenant, and it manages all of these rules. " +
			"Destroying it leaves the rules as they are, so that nothing becomes allowed by accident: to take them away, apply `rules = []` first.",
		Attributes: map[string]schema.Attribute{
			"tenant": tenantAttribute(),
			"rules": rulesAttribute("The rules. An action of a type of resource is in one rule only. The default is no rules.", map[string]schema.Attribute{
				"name":          schema.StringAttribute{Required: true, MarkdownDescription: "The name of the rule, once in the list."},
				"resource_type": schema.StringAttribute{Required: true, MarkdownDescription: "The type of the resource that the application asks about, such as `refund`."},
				"actions": schema.SetAttribute{
					ElementType: types.StringType, Optional: true, MarkdownDescription: "The actions that it is about, such as `create`. Without it, the rule is about every action.",
					Validators: []validator.Set{setvalidator.SizeAtLeast(1)},
				},
				"ask":      oneOfWith("`always` asks each time, and `engine` only when your authorization engine says so. The default is `always`.", "always", "always", "engine"),
				"approval": schema.SingleNestedAttribute{Required: true, MarkdownDescription: "Who is asked, and how.", Attributes: questionAttributes()},
			}),
		},
	}
}

func (*clearanceApplicationRules) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		rulesStay(res)
	}
}

func (m applicationRulesModel) sent() []api.ApplicationRule {
	out := make([]api.ApplicationRule, len(m.Rules))
	for i, r := range m.Rules {
		out[i] = api.ApplicationRule{Name: r.Name.ValueString(), ResourceType: r.ResourceType.ValueString(), Actions: slices.Sorted(slices.Values(r.Actions)), Ask: r.Ask.ValueString(), Approval: r.Approval.sent()}
	}
	return out
}

func applicationRulesState(tenant types.String, now []api.ApplicationRule) applicationRulesModel {
	out := applicationRulesModel{Tenant: tenant, Rules: make([]applicationRule, len(now))}
	for i, r := range now {
		out.Rules[i] = applicationRule{Name: types.StringValue(r.Name), ResourceType: types.StringValue(r.ResourceType), Actions: r.Actions, Ask: types.StringValue(r.Ask), Approval: questionOf(r.Approval)}
	}
	return out
}

func (c *clearanceApplicationRules) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan applicationRulesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	in := plan.sent()
	now, err := c.client.ApplicationRules(ctx, plan.Tenant.ValueString())
	if err == nil && len(now) > 0 && !sameJSON(applicationRulesState(plan.Tenant, now).sent(), in) {
		res.Diagnostics.AddAttributeError(path.Root("tenant"), "The tenant has rules already", "To replace them with those of the file, import them with TENANT first.")
		return
	}
	if err == nil {
		_, err = c.client.SetApplicationRules(ctx, plan.Tenant.ValueString(), in)
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (c *clearanceApplicationRules) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var tenant types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("tenant"), &tenant)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := c.client.ApplicationRules(ctx, tenant.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, applicationRulesState(tenant, now))...)
}

func (c *clearanceApplicationRules) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan applicationRulesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if _, err := c.client.SetApplicationRules(ctx, plan.Tenant.ValueString(), plan.sent()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (*clearanceApplicationRules) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (*clearanceApplicationRules) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importTenant(ctx, req, res)
}
