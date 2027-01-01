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

	"authzero.dev/terraform-provider-authzero/internal/api"
)

type relayClient struct{ connected }

func newRelayClient() resource.Resource { return &relayClient{} }

type relayClientModel struct {
	Application   types.String `tfsdk:"application"`
	Route         types.String `tfsdk:"route"`
	ClientID      types.String `tfsdk:"client_id"`
	Permissions   types.Set    `tfsdk:"permissions"`
	WithoutPerson types.Bool   `tfsdk:"without_person"`
}

func (*relayClient) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_relay_client"
}

func (*relayClient) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "An agent that may use a route of Relay, and what it may do there. If the route has Clearance rules, let this resource depend on them with `depends_on`, so that the rules are there first. Limits are set in the console, and Terraform leaves them as they are.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"route":       fixedName("The route: use the `id` of `authzero_relay_route`. A change takes the old route away from the agent."),
			"client_id":   fixedName("The client ID of the client. A change takes the route away from the old client."),
			"permissions": schema.SetAttribute{
				ElementType: types.StringType, Required: true, MarkdownDescription: "The names of the permissions of the route that it has.",
				Validators: []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"without_person": flag(false, "Whether it may also call the service by itself, when no person is there. It needs its own key for that: the grant type `client_credentials` and `private_key_jwt`. The default is `false`."),
		},
	}
}

func (r *relayClient) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan relayClientModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	_, exists, err := r.client.RelayClient(ctx, plan.Application.ValueString(), plan.Route.ValueString(), plan.ClientID.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	if exists {
		res.Diagnostics.AddAttributeError(path.Root("client_id"), "The client is on the list of the route already", "To manage it here, import it with APPLICATION/ROUTE/CLIENT_ID.")
		return
	}
	if r.set(ctx, plan, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (r *relayClient) set(ctx context.Context, plan relayClientModel, diags *diag.Diagnostics) {
	in := api.RelayClient{ClientID: plan.ClientID.ValueString(), Permissions: listOf(ctx, plan.Permissions, diags), WithoutPerson: plan.WithoutPerson.ValueBool()}
	if diags.HasError() {
		return
	}
	if _, err := r.client.SetRelayClient(ctx, plan.Application.ValueString(), plan.Route.ValueString(), in); err != nil {
		diags.AddError(failed, err.Error())
	}
}

func (r *relayClient) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state relayClientModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := r.client.RelayClient(ctx, state.Application.ValueString(), state.Route.ValueString(), state.ClientID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		state.Permissions, state.WithoutPerson = setOf(now.Permissions), types.BoolValue(now.WithoutPerson)
		res.Diagnostics.Append(res.State.Set(ctx, state)...)
	}
}

func (r *relayClient) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan relayClientModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	if r.set(ctx, plan, &res.Diagnostics); res.Diagnostics.HasError() {
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, plan)...)
}

func (r *relayClient) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state relayClientModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteRelayClient(ctx, state.Application.ValueString(), state.Route.ValueString(), state.ClientID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*relayClient) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importPair(ctx, part{"route", routeKey}, part{"client_id", clientID}, "APPLICATION/ROUTE/CLIENT_ID", req, res)
}
