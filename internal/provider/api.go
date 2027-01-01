package provider

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const longestToken = 3600

var tokenFormats = []string{"jwt", "opaque"}

var uuid = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

type protectedAPI struct{ connected }

func newAPI() resource.Resource { return &protectedAPI{} }

type apiModel struct {
	Application           types.String `tfsdk:"application"`
	ID                    types.String `tfsdk:"id"`
	Identifier            types.String `tfsdk:"identifier"`
	Name                  types.String `tfsdk:"name"`
	Scopes                types.Set    `tfsdk:"scopes"`
	MCPServer             types.Bool   `tfsdk:"mcp_server"`
	RequiresTenant        types.Bool   `tfsdk:"requires_tenant"`
	EntitlementNamespaces types.Set    `tfsdk:"entitlement_namespaces"`
	AccessTokenAlg        types.String `tfsdk:"access_token_signing_alg"`
	AccessTokenLifetime   types.Int64  `tfsdk:"access_token_lifetime_seconds"`
	AccessTokenFormat     types.String `tfsdk:"access_token_format"`
	ScopeDescriptions     types.Map    `tfsdk:"scope_descriptions"`
	ObjectTypes           types.Map    `tfsdk:"object_types"`
	ServingClientID       types.String `tfsdk:"serving_client_id"`
	State                 types.String `tfsdk:"state"`
}

func (*protectedAPI) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_api"
}

func (*protectedAPI) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "An API or an MCP server that accepts access tokens of an application.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"id":          givenOut("The ID that AuthZero chose."),
			"identifier": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The address of the API, which is the audience of its tokens, such as `https://api.example.com`. It never changes, and after the API is destroyed it cannot be used again in the application.",
				Validators:          []validator.String{canonicalIdentifier{}},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name":   schema.StringAttribute{Required: true, MarkdownDescription: "The name that people see when they allow access."},
			"scopes": listAttribute("The scopes that a client can ask for."),
			"mcp_server": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Whether the API is an MCP server. The console and the agent map call it that, and nothing else changes. The default is `false`.",
			},
			"requires_tenant": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				MarkdownDescription: "Whether every token for the API must speak for a tenant. The default is `false`.",
			},
			"entitlement_namespaces":   listAttribute("The namespaces whose permissions the access tokens carry."),
			"access_token_signing_alg": algorithmAttribute("the access tokens for the API"),
			"access_token_lifetime_seconds": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(longestToken),
				MarkdownDescription: "How long an access token for the API is valid at most, from 60 to 3600 seconds. It counts for new tokens. The default is `3600`.",
				Validators:          []validator.Int64{int64validator.Between(60, longestToken)},
			},
			"access_token_format": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(tokenFormats[0]),
				MarkdownDescription: "`jwt` or `opaque`. An opaque token says nothing to whoever holds it, and the API asks AuthZero about each one. For that it needs a serving client, which you link in the console. It counts for new tokens. The default is `jwt`.",
				Validators:          []validator.String{stringvalidator.OneOf(tokenFormats...)},
			},
			"scope_descriptions": wordsAttribute("What a scope allows, in words for the consent page. By the name of the scope."),
			"object_types":       wordsAttribute("The kinds of objects that a client can ask for one by one, such as `account`, with their names for people. Add them only when the API checks `authorization_details` in the token."),
			"serving_client_id":  schema.StringAttribute{Computed: true, MarkdownDescription: "The client that checks tokens for the API, if one was linked."},
			"state":              schema.StringAttribute{Computed: true, MarkdownDescription: "`active` or `disabled`. APIs are disabled in the console, and Terraform leaves that as it is."},
		},
	}
}

func (*protectedAPI) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if !ends(ctx, req, res, "identifier") {
		return
	}
	var identifier types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("identifier"), &identifier)...)
	res.Diagnostics.AddWarning("The identifier of an API is used once", identifier.ValueString()+" cannot be used again in the application after this API is gone.")
}

func (p *protectedAPI) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan apiModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.NewAPI{
		Identifier: plan.Identifier.ValueString(), Name: plan.Name.ValueString(), Scopes: listOf(ctx, plan.Scopes, &res.Diagnostics),
		MCPServer: plan.MCPServer.ValueBool(), RequiresTenant: plan.RequiresTenant.ValueBool(), EntitlementNamespaces: listOf(ctx, plan.EntitlementNamespaces, &res.Diagnostics),
		AccessTokenAlg: plan.AccessTokenAlg.ValueString(), AccessTokenLifetime: plan.AccessTokenLifetime.ValueInt64(), AccessTokenFormat: plan.AccessTokenFormat.ValueString(),
		ScopeDescriptions: wordsOf(ctx, plan.ScopeDescriptions, &res.Diagnostics), ObjectTypes: wordsOf(ctx, plan.ObjectTypes, &res.Diagnostics),
	}
	if res.Diagnostics.HasError() {
		return
	}
	made, err := p.client.CreateAPI(ctx, plan.Application.ValueString(), in)
	if api.HasCode(err, "resource_exists") {
		res.Diagnostics.AddAttributeError(path.Root("identifier"), "The application already had an API with this identifier",
			"If it still exists, import it with APPLICATION/ID. If it was deleted, choose another identifier, because one is never used twice.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	if slices.Contains(made.Warnings, "trailing_slash") {
		res.Diagnostics.AddAttributeWarning(path.Root("identifier"), "The identifier ends with a slash", "Many programs remove it, and then the audience of their tokens does not fit.")
	}
	warnUnserved(made, &res.Diagnostics)
	res.Diagnostics.Append(res.State.Set(ctx, apiState(plan.Application, made))...)
}

func (p *protectedAPI) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var state apiModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := p.client.API(ctx, state.Application.ValueString(), state.ID.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, apiState(state.Application, now))...)
	}
}

func (p *protectedAPI) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var state, plan apiModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	in := api.APIChanges{
		Name: changedText(state.Name, plan.Name), Scopes: changedList(ctx, state.Scopes, plan.Scopes, &res.Diagnostics),
		MCPServer:             changedFlag(state.MCPServer, plan.MCPServer),
		RequiresTenant:        changedFlag(state.RequiresTenant, plan.RequiresTenant),
		EntitlementNamespaces: changedList(ctx, state.EntitlementNamespaces, plan.EntitlementNamespaces, &res.Diagnostics),
		AccessTokenAlg:        changedText(state.AccessTokenAlg, plan.AccessTokenAlg),
		AccessTokenLifetime:   changedNumber(state.AccessTokenLifetime, plan.AccessTokenLifetime),
		AccessTokenFormat:     changedText(state.AccessTokenFormat, plan.AccessTokenFormat),
		ScopeDescriptions:     changedWords(ctx, state.ScopeDescriptions, plan.ScopeDescriptions, &res.Diagnostics),
		ObjectTypes:           changedWords(ctx, state.ObjectTypes, plan.ObjectTypes, &res.Diagnostics),
	}
	if res.Diagnostics.HasError() {
		return
	}
	now, err := p.client.ChangeAPI(ctx, plan.Application.ValueString(), plan.ID.ValueString(), in)
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	warnUnserved(now, &res.Diagnostics)
	res.Diagnostics.Append(res.State.Set(ctx, apiState(plan.Application, now))...)
}

func (p *protectedAPI) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state apiModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := p.client.DeleteAPI(ctx, state.Application.ValueString(), state.ID.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*protectedAPI) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "id", "APPLICATION/ID", uuid, req, res)
}

func apiState(application types.String, a api.API) apiModel {
	return apiModel{
		Application: application, ID: types.StringValue(a.ID), Identifier: types.StringValue(a.Identifier), Name: types.StringValue(a.Name), Scopes: setOf(a.Scopes),
		MCPServer: types.BoolValue(a.MCPServer), RequiresTenant: types.BoolValue(a.RequiresTenant), EntitlementNamespaces: setOf(a.EntitlementNamespaces),
		AccessTokenLifetime: types.Int64Value(a.AccessTokenLifetime), AccessTokenFormat: types.StringValue(a.AccessTokenFormat),
		ScopeDescriptions: wordsFrom(a.ScopeDescriptions), ObjectTypes: wordsFrom(a.ObjectTypes),
		AccessTokenAlg: types.StringValue(a.AccessTokenAlg), ServingClientID: textOrNull(a.ServingClientID), State: types.StringValue(a.State),
	}
}

func warnUnserved(a api.API, diags *diag.Diagnostics) {
	if slices.Contains(a.Warnings, "no_serving_client") {
		diags.AddAttributeWarning(path.Root("access_token_format"), "The API cannot check its tokens yet", "Opaque tokens need a serving client. Link one in the console.")
	}
}

type canonicalIdentifier struct{}

func (canonicalIdentifier) Description(context.Context) string {
	return "must be written the way tokens carry it"
}

func (v canonicalIdentifier) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (canonicalIdentifier) ValidateString(_ context.Context, req validator.StringRequest, res *validator.StringResponse) {
	given := req.ConfigValue.ValueString()
	u, err := url.Parse(given)
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || err != nil || u.Scheme != "https" || u.Host == "" {
		return
	}
	u.Host = strings.TrimSuffix(strings.ToLower(u.Host), ":443")
	if written := u.String(); written != given {
		res.Diagnostics = append(res.Diagnostics, diag.NewAttributeErrorDiagnostic(req.Path, "The identifier is not written the way tokens carry it", "Write it as "+written+"."))
	}
}
