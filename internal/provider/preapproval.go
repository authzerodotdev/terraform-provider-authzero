package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type preapproval struct{ connected }

func newPreapproval() resource.Resource { return &preapproval{} }

type preapprovalModel struct {
	Application types.String `tfsdk:"application"`
	ID          types.String `tfsdk:"id"`
	ClientID    types.String `tfsdk:"client_id"`
	API         types.String `tfsdk:"api"`
	Scopes      types.Set    `tfsdk:"scopes"`
	TenantID    types.String `tfsdk:"tenant_id"`
	EndsAt      types.String `tfsdk:"ends_at"`
}

func (*preapproval) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_preapproval"
}

func (*preapproval) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	tenant := optionalText("Only when a person acts for this tenant. Without it, for everybody. A change replaces the approval.")
	tenant.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	res.Schema = schema.Schema{
		MarkdownDescription: "A client that you approve in advance, so that people are not asked. It gives nobody a permission. It lasts as long as it is in the file: removing it ends the access that rests on it at once.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"id":          givenOut("The ID that AuthZero chose."),
			"client_id":   fixedName("The client ID of a client that signs people in. A change replaces the approval."),
			"api":         fixedName("The identifier of the API, such as `https://api.example.com`, or the UserInfo address of the application to share the name and email of a person. A change replaces the approval."),
			"scopes": schema.SetAttribute{
				ElementType: types.StringType, Required: true, MarkdownDescription: "What the client may ask for without a question, at least one scope.",
				Validators: []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"tenant_id": tenant,
			"ends_at": schema.StringAttribute{
				Computed: true, MarkdownDescription: "Always empty after `apply`. When somebody gives the approval an end in the console, the plan shows it, and `apply` takes the end away.",
				PlanModifiers: []planmodifier.String{neverEnds{}},
			},
		},
	}
}

type neverEnds struct{}

func (neverEnds) Description(context.Context) string { return "an approval in a file has no end" }

func (n neverEnds) MarkdownDescription(ctx context.Context) string { return n.Description(ctx) }

func (neverEnds) PlanModifyString(_ context.Context, _ planmodifier.StringRequest, res *planmodifier.StringResponse) {
	res.PlanValue = types.StringNull()
}

func (*preapproval) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if !ends(ctx, req, res, "client_id", "api", "tenant_id") {
		return
	}
	var client types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("client_id"), &client)...)
	res.Diagnostics.AddWarning("An approval is withdrawn", "The access of "+client.ValueString()+" that rests on it ends at once. What a person allowed by themselves stays.")
}

func (m preapprovalModel) given(ctx context.Context, diags *diag.Diagnostics) api.NewPreapproval {
	return api.NewPreapproval{ClientID: m.ClientID.ValueString(), API: m.API.ValueString(), Scopes: listOf(ctx, m.Scopes, diags), TenantID: m.TenantID.ValueString()}
}

func (p *preapproval) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan preapprovalModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := plan.given(ctx, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}
	_, exists, err := p.client.Preapproval(ctx, plan.Application.ValueString(), in.ClientID, in.Same)
	if err == nil && exists {
		res.Diagnostics.AddAttributeError(path.Root("client_id"), "The client is approved for this API already", "To manage it here, import it with APPLICATION/ID.")
		return
	}
	var made api.Preapproval
	if err == nil {
		made, err = p.client.GivePreapproval(ctx, plan.Application.ValueString(), in)
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, preapprovalState(plan.Application, made))...)
}

func (p *preapproval) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state preapprovalModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := p.client.Preapproval(ctx, state.Application.ValueString(), state.ClientID.ValueString(), func(o api.Preapproval) bool { return o.ID == state.ID.ValueString() })
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, preapprovalState(state.Application, now))...)
	}
}

func (p *preapproval) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan preapprovalModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := plan.given(ctx, &res.Diagnostics)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := p.client.GivePreapproval(ctx, plan.Application.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, preapprovalState(plan.Application, now))...)
}

func (p *preapproval) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state preapprovalModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := p.client.WithdrawPreapproval(ctx, state.Application.ValueString(), state.ID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*preapproval) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "id", "APPLICATION/ID", uuid, req, res)
}

func preapprovalState(application types.String, p api.Preapproval) preapprovalModel {
	return preapprovalModel{
		Application: application, ID: types.StringValue(p.ID), ClientID: types.StringValue(p.ClientID), API: types.StringValue(p.API), Scopes: setOf(p.Scopes),
		TenantID: textOrNull(p.TenantID), EndsAt: textOrNull(p.EndsAt),
	}
}
