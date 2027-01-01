package provider

import (
	"context"
	"regexp"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

var (
	clientID    = regexp.MustCompile(`^[A-Za-z0-9._~-]{1,128}$`)
	withSecret  = []string{"client_secret_basic", "client_secret_post"}
	authMethods = append([]string{"none", "private_key_jwt", "workload_identity", "self_signed_tls_client_auth"}, withSecret...)
)

type client struct{ connected }

func newClient() resource.Resource { return &client{} }

type clientModel struct {
	Application  types.String `tfsdk:"application"`
	ClientID     types.String `tfsdk:"client_id"`
	Name         types.String `tfsdk:"name"`
	RedirectURIs types.Set    `tfsdk:"redirect_uris"`
	GrantTypes   types.Set    `tfsdk:"grant_types"`
	AuthMethod   types.String `tfsdk:"token_endpoint_auth_method"`
	JWKS         keySet       `tfsdk:"jwks"`
	IDTokenAlg   types.String `tfsdk:"id_token_signed_response_alg"`
	RequirePKCE  types.Bool   `tfsdk:"require_pkce"`
	TenantID     types.String `tfsdk:"tenant_id"`
	State        types.String `tfsdk:"state"`
}

func (*client) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_client"
}

func (*client) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	grantTypes := listAttribute("What the client may do to get tokens. The default is `[\"authorization_code\"]`. A change replaces the client, and it gets a new client ID.", "authorization_code")
	grantTypes.PlanModifiers = []planmodifier.Set{setplanmodifier.RequiresReplace()}
	res.Schema = schema.Schema{
		MarkdownDescription: "A client of an application: a website, a mobile app or a service. AuthZero chooses its client ID and never gives the same one again.",
		Attributes: map[string]schema.Attribute{
			"application":   applicationAttribute(),
			"client_id":     givenOut("The client ID that AuthZero chose."),
			"name":          schema.StringAttribute{Required: true, MarkdownDescription: "The name that people see when they sign in."},
			"redirect_uris": listAttribute("The addresses that people come back to after signing in. They are needed for the grant type `authorization_code`."),
			"grant_types":   grantTypes,
			"token_endpoint_auth_method": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "How the client proves who it is: `none` for a client on a person's device, which uses PKCE, `private_key_jwt` for a server, `workload_identity` for a sandbox, which holds no secret and whose platform is set in the console, or `self_signed_tls_client_auth` for an Envoy. " +
					"A client with a secret can only be imported, because Terraform would keep the secret in its state. A change replaces the client.",
				Validators:    []validator.String{stringvalidator.OneOf(authMethods...)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"jwks": schema.StringAttribute{
				CustomType: keySetType{}, Optional: true, MarkdownDescription: "The public keys of the client, as a JWK Set in JSON. Every key needs a `kid`.",
				PlanModifiers: []planmodifier.String{sameKeys{}},
			},
			"id_token_signed_response_alg": algorithmAttribute("the ID tokens of the client"),
			"require_pkce": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				MarkdownDescription: "Whether the client must use PKCE. Leave it on. Only a client with a secret or a key can turn it off.",
			},
			"tenant_id": schema.StringAttribute{
				Optional: true, MarkdownDescription: "The tenant that a service belongs to. A change replaces the client.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"state": schema.StringAttribute{Computed: true, MarkdownDescription: "`active` or `blocked`. Clients are blocked in the console, and Terraform leaves that as it is."},
		},
	}
}

func (*client) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	if !req.State.Raw.IsNull() {
		nothingNew(req, res, "state")
		return
	}
	var method types.String
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("token_endpoint_auth_method"), &method)...)
	refuseSecret(method, &res.Diagnostics)
}

func refuseSecret(method types.String, diags *diag.Diagnostics) {
	if slices.Contains(withSecret, method.ValueString()) {
		diags.AddAttributeError(path.Root("token_endpoint_auth_method"), "A client with a secret cannot be created here",
			"Terraform would keep the secret in its state. Use private_key_jwt or none, or create the client in the console and import it.")
	}
}

func (a *client) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan clientModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	refuseSecret(plan.AuthMethod, &res.Diagnostics)
	in := api.NewClient{
		Name: plan.Name.ValueString(), RedirectURIs: listOf(ctx, plan.RedirectURIs, &res.Diagnostics), GrantTypes: listOf(ctx, plan.GrantTypes, &res.Diagnostics),
		AuthMethod: plan.AuthMethod.ValueString(), JWKS: plan.JWKS.raw(), IDTokenAlg: plan.IDTokenAlg.ValueString(),
		RequirePKCE: plan.RequirePKCE.ValueBool(), TenantID: plan.TenantID.ValueString(),
	}
	if res.Diagnostics.HasError() {
		return
	}
	made, err := a.client.CreateClient(ctx, plan.Application.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, clientState(plan.Application, made))...)
}

func (a *client) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state clientModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := a.client.Client(ctx, state.Application.ValueString(), state.ClientID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, clientState(state.Application, now))...)
	}
}

func (a *client) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var state, plan clientModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.ClientChanges{
		Name: changedText(state.Name, plan.Name), RedirectURIs: changedList(ctx, state.RedirectURIs, plan.RedirectURIs, &res.Diagnostics),
		IDTokenAlg: changedText(state.IDTokenAlg, plan.IDTokenAlg), RequirePKCE: changedFlag(state.RequirePKCE, plan.RequirePKCE),
	}
	if !plan.JWKS.Equal(state.JWKS) {
		in.JWKS = plan.JWKS.raw()
	}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := a.client.ChangeClient(ctx, plan.Application.ValueString(), plan.ClientID.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, clientState(plan.Application, now))...)
}

func (a *client) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state clientModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := a.client.DeleteClient(ctx, state.Application.ValueString(), state.ClientID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*client) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "client_id", "APPLICATION/CLIENT_ID", clientID, req, res)
}

func clientState(application types.String, a api.Client) clientModel {
	return clientModel{
		Application: application, ClientID: types.StringValue(a.ClientID), Name: types.StringValue(a.Name), RedirectURIs: setOf(a.RedirectURIs), GrantTypes: setOf(a.GrantTypes),
		AuthMethod: types.StringValue(a.AuthMethod), JWKS: newKeySet(a.JWKS), IDTokenAlg: types.StringValue(a.IDTokenAlg), RequirePKCE: types.BoolValue(a.RequirePKCE),
		TenantID: textOrNull(a.TenantID), State: types.StringValue(a.State),
	}
}
