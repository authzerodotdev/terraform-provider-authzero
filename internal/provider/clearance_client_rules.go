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

type clearanceClientRules struct{ connected }

func newClearanceClientRules() resource.Resource { return &clearanceClientRules{} }

type clientRulesModel struct {
	Application types.String `tfsdk:"application"`
	Rules       []clientRule `tfsdk:"rules"`
}

type clientRule struct {
	Name         types.String      `tfsdk:"name"`
	ResourceType types.String      `tfsdk:"resource_type"`
	Actions      []string          `tfsdk:"actions"`
	Ask          types.String      `tfsdk:"ask"`
	Approval     clearanceQuestion `tfsdk:"approval"`
}

func (*clearanceClientRules) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_clearance_client_rules"
}

func (*clearanceClientRules) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "When people have to agree before your own applications let an agent do something. There is one resource for each application, and it manages all of these rules. " +
			"Destroying it leaves the rules as they are, so that nothing becomes allowed by accident: to take them away, apply `rules = []` first.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"rules": rulesAttribute("The rules. An action of a type of resource is in one rule only. The default is no rules.", map[string]schema.Attribute{
				"name":          schema.StringAttribute{Required: true, MarkdownDescription: "The name of the rule, once in the list."},
				"resource_type": schema.StringAttribute{Required: true, MarkdownDescription: "The type of the resource that the client asks about, such as `refund`."},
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

func (*clearanceClientRules) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		rulesStay(res)
	}
}

func (m clientRulesModel) sent() []api.ClientRule {
	out := make([]api.ClientRule, len(m.Rules))
	for i, r := range m.Rules {
		out[i] = api.ClientRule{Name: r.Name.ValueString(), ResourceType: r.ResourceType.ValueString(), Actions: slices.Sorted(slices.Values(r.Actions)), Ask: r.Ask.ValueString(), Approval: r.Approval.sent()}
	}
	return out
}

func clientRulesState(application types.String, now []api.ClientRule) clientRulesModel {
	out := clientRulesModel{Application: application, Rules: make([]clientRule, len(now))}
	for i, r := range now {
		out.Rules[i] = clientRule{Name: types.StringValue(r.Name), ResourceType: types.StringValue(r.ResourceType), Actions: r.Actions, Ask: types.StringValue(r.Ask), Approval: questionOf(r.Approval)}
	}
	return out
}

func (c *clearanceClientRules) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan clientRulesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	in := plan.sent()
	now, err := c.client.ClientRules(ctx, plan.Application.ValueString())
	if err == nil && len(now) > 0 && !sameJSON(clientRulesState(plan.Application, now).sent(), in) {
		res.Diagnostics.AddAttributeError(path.Root("application"), "The application has rules already", "To replace them with those of the file, import them with APPLICATION first.")
		return
	}
	if err == nil {
		_, err = c.client.SetClientRules(ctx, plan.Application.ValueString(), in)
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (c *clearanceClientRules) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := c.client.ClientRules(ctx, application.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, clientRulesState(application, now))...)
}

func (c *clearanceClientRules) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan clientRulesModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if _, err := c.client.SetClientRules(ctx, plan.Application.ValueString(), plan.sent()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (*clearanceClientRules) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (*clearanceClientRules) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importApplication(ctx, req, res)
}
