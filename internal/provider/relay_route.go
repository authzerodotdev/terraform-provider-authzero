package provider

import (
	"context"
	"maps"
	"regexp"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const speaksMCP = "mcp"

var (
	routeKey     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)
	relayMethods = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"}
	relayKinds   = append(slices.Clone(relayMethods), "QUERY", "WEBSOCKET")
	secretOwners = []string{"application", "tenant", "person"}
	protocols    = []string{"http", speaksMCP, "grpc", "graphql"}

	ruleType       = types.ObjectType{AttrTypes: map[string]attr.Type{"methods": types.SetType{ElemType: types.StringType}, "path": types.StringType}}
	permissionType = types.ObjectType{AttrTypes: map[string]attr.Type{"description": types.StringType, "rules": types.ListType{ElemType: ruleType}}}
)

type relayRoute struct{ connected }

func newRelayRoute() resource.Resource { return &relayRoute{} }

type relayRouteModel struct {
	Application types.String               `tfsdk:"application"`
	ID          types.String               `tfsdk:"id"`
	Key         types.String               `tfsdk:"key"`
	Name        types.String               `tfsdk:"name"`
	Server      types.String               `tfsdk:"server"`
	Secret      *relaySecret               `tfsdk:"secret"`
	Service     types.String               `tfsdk:"service"`
	Recipe      types.String               `tfsdk:"recipe"`
	Token       *relayToken                `tfsdk:"token"`
	Client      *relaySignIn               `tfsdk:"client"`
	None        types.Bool                 `tfsdk:"none"`
	Speaks      types.String               `tfsdk:"speaks"`
	Permissions map[string]relayPermission `tfsdk:"permissions"`
	BaseURL     types.String               `tfsdk:"base_url"`
	Credential  types.String               `tfsdk:"credential"`
	Paused      types.Bool                 `tfsdk:"paused"`
	Data        types.String               `tfsdk:"data_protection"`
	Answers     types.String               `tfsdk:"answer_protection"`
	Orders      types.String               `tfsdk:"answer_instructions"`
	Signed      types.Bool                 `tfsdk:"signed"`
}

type relaySecret struct {
	Collection types.String `tfsdk:"collection"`
	Name       types.String `tfsdk:"name"`
	Owner      types.String `tfsdk:"owner"`
}

type relayToken struct {
	API    types.String `tfsdk:"api"`
	Scopes []string     `tfsdk:"scopes"`
}

type relaySignIn struct {
	TokenURL   types.String `tfsdk:"token_url"`
	Collection types.String `tfsdk:"collection"`
	Name       types.String `tfsdk:"name"`
	Scopes     []string     `tfsdk:"scopes"`
	Resource   types.String `tfsdk:"resource"`
}

type relayPermission struct {
	Description types.String `tfsdk:"description"`
	Rules       []relayRule  `tfsdk:"rules"`
}

type relayRule struct {
	Methods []string     `tfsdk:"methods"`
	Path    types.String `tfsdk:"path"`
}

func (*relayRoute) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_relay_route"
}

func methodsAttribute(description string) schema.SetAttribute {
	return schema.SetAttribute{
		ElementType: types.StringType, Required: true, MarkdownDescription: description,
		Validators: []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(stringvalidator.OneOf(relayKinds...))},
	}
}

func (*relayRoute) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	server := fixedName("The address of the service, such as `https://api.github.com`. It may have a path, and Relay adds the path of each call to it. A change replaces the route.")
	server.Validators = []validator.String{canonicalServer{}}
	res.Schema = schema.Schema{
		MarkdownDescription: "A route of Relay. Agents call the service through it, and Relay adds the credential, so that no agent sees it. A route has exactly one of `secret`, `service`, `recipe`, `token`, `client` and `none`.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"id":          givenOut("The same as `key`. Use it in the clients and the rules of the route, so that they are made again when the route is replaced."),
			"key":         fixedName("The name of the route in its address, such as `github`: lowercase letters, digits and hyphens. A change replaces the route."),
			"name": schema.StringAttribute{
				Optional: true, Computed: true, MarkdownDescription: "The name that people see. Without it, the name is the key.",
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1), stringvalidator.RegexMatches(trimmed, "must have no spaces around it")},
				PlanModifiers: []planmodifier.String{likeTheKey{}},
			},
			"server": server,
			"secret": schema.SingleNestedAttribute{
				Optional: true, MarkdownDescription: "The secret in the Vault that Relay sends. It has to be made for Relay and for this server.",
				Attributes: map[string]schema.Attribute{
					"collection": schema.StringAttribute{Required: true, MarkdownDescription: "The name of the collection."},
					"name":       schema.StringAttribute{Required: true, MarkdownDescription: "The name of the secret."},
					"owner": schema.StringAttribute{
						Optional: true, Computed: true, Default: stringdefault.StaticString(secretOwners[0]),
						MarkdownDescription: "Whose secret it is: the one of the `application`, of the `tenant` that the agent works for, or of the `person`. The default is `application`.",
						Validators:          []validator.String{stringvalidator.OneOf(secretOwners...)},
					},
				},
			},
			"service": optionalText("The key of an outside service. Relay sends the account that the person connected."),
			"recipe":  optionalText("The ID of a published recipe. Relay sends the token that the recipe gets for each call."),
			"token": schema.SingleNestedAttribute{
				Optional: true, MarkdownDescription: "For an API of your own. Relay makes a token of the application for each call, for the person and this API. It is valid for one minute.",
				Attributes: map[string]schema.Attribute{
					"api": schema.StringAttribute{Required: true, MarkdownDescription: "The identifier of the API, as in `authzero_api`."},
					"scopes": schema.SetAttribute{
						ElementType: types.StringType, Required: true, MarkdownDescription: "What the token may do there. The permissions of the route limit it further.",
						Validators: []validator.Set{setvalidator.SizeBetween(1, 100)},
					},
				},
			},
			"client": schema.SingleNestedAttribute{
				Optional: true, MarkdownDescription: "Relay signs in itself with OAuth client credentials and uses the token that it gets. The secret in the Vault has the client ID as its username and the client secret as its value. It is made for Relay, for the server of `token_url`, and attached as `basic`.",
				Attributes: map[string]schema.Attribute{
					"token_url":  schema.StringAttribute{Required: true, MarkdownDescription: "The token endpoint of the authorization server."},
					"collection": schema.StringAttribute{Required: true, MarkdownDescription: "The name of the collection."},
					"name":       schema.StringAttribute{Required: true, MarkdownDescription: "The name of the secret."},
					"scopes": schema.SetAttribute{
						ElementType: types.StringType, Optional: true, MarkdownDescription: "What Relay asks for.",
						Validators: []validator.Set{setvalidator.SizeBetween(1, 100)},
					},
					"resource": optionalText("The audience of the token (RFC 8707). For an MCP server it is the address of the server."),
				},
			},
			"none": schema.BoolAttribute{Optional: true, MarkdownDescription: "`true` for a server that asks for no credential.", Validators: []validator.Bool{boolvalidator.Equals(true)}},
			"speaks": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(protocols[0]),
				MarkdownDescription: "What the server speaks: `http`, `mcp` for an MCP server that you have already, `grpc` or `graphql`. Agents use the last three only through an MCP server of AuthZero. For `mcp`, a person looks at each tool in the console and allows it. The default is `http`. A change replaces the route.",
				Validators:          []validator.String{stringvalidator.OneOf(protocols...)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"permissions":         permissionsAttribute(),
			"data_protection":     protectionAttribute("What happens to sensitive data in the requests: `off` checks nothing, `observe` records what would happen, and `enforce` masks or refuses it. What counts as sensitive is in `dlp` of `authzero_security_settings`."),
			"answer_protection":   protectionAttribute("The same for the answers of the service. With `enforce`, Relay reads every answer first: the route streams nothing, opens no WebSocket and passes on only JSON and text of at most 1 MB."),
			"answer_instructions": protectionAttribute("What happens to texts in the answers that give orders to the agent: `off` looks for none, `observe` counts them, and `enforce` replaces them with a note. An installation offers this only when it has a decision model, and some installations use an outside AI service for it, which then reads the answers."),
			"base_url":            givenOut("The address that agents call instead of the server."),
			"credential":          schema.StringAttribute{Computed: true, MarkdownDescription: "Whether the credential can be used now: `ready`, `missing`, `expired` or `other_server`. It is `each` when every tenant or person has a secret of their own."},
			"paused":              schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the route is paused. Routes are paused in the console, and Terraform leaves that as it is."},
			"signed":              schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether Relay signs each call with the signing key of the agent (Web Bot Auth). This is set in the console, and Terraform leaves it as it is."},
		},
	}
}

func protectionAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true, Computed: true,
		MarkdownDescription: description + " Without it, a new route has `off`, and Terraform leaves the setting of an existing one as it is.",
		Validators:          []validator.String{stringvalidator.OneOf("off", "observe", "enforce")},
		PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

func permissionsAttribute() schema.MapNestedAttribute {
	return schema.MapNestedAttribute{
		Optional: true, Computed: true, PlanModifiers: []planmodifier.Map{usualPermissions{}},
		MarkdownDescription: "What a client can be allowed to do, by name. The default is `read` for `GET` and `HEAD`, and `write` for `POST`, `PUT`, `PATCH` and `DELETE`, on every path. For `grpc` and `graphql`, `read` has `QUERY`, the calls that only read, and `write` has `POST`. A permission that a client has cannot go: take it away from the clients and apply first.",
		Validators:          []validator.Map{mapvalidator.SizeAtLeast(1)},
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"description": schema.StringAttribute{Required: true, MarkdownDescription: "What it allows, for the people who read it.", Validators: []validator.String{stringvalidator.RegexMatches(trimmed, "must have no spaces around it")}},
			"rules": schema.ListNestedAttribute{
				Optional: true, MarkdownDescription: "The calls that it allows. One of them has to fit. Required, except for a route that speaks `mcp`: there a permission holds the tools that a person allows with it.",
				Validators: []validator.List{listvalidator.SizeAtLeast(1)},
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"methods": methodsAttribute("The methods, such as `GET`. `QUERY` is a call that reads and has a body. `WEBSOCKET` allows a WebSocket, which `GET` does not include."),
					"path":    schema.StringAttribute{Required: true, MarkdownDescription: "The path below the server. `*` stands for one part, and `/**` at the end for everything below."},
				}},
			},
		}},
	}
}

func standardPermissions(speaks string) types.Map {
	allowed := func(description string, methods ...string) attr.Value {
		rules := types.ListNull(ruleType)
		if len(methods) > 0 {
			rule := types.ObjectValueMust(ruleType.AttrTypes, map[string]attr.Value{"methods": setOf(methods), "path": types.StringValue("/**")})
			rules = types.ListValueMust(ruleType, []attr.Value{rule})
		}
		return types.ObjectValueMust(permissionType.AttrTypes, map[string]attr.Value{"description": types.StringValue(description), "rules": rules})
	}
	var read, write attr.Value
	switch speaks {
	case speaksMCP:
		read, write = allowed("Use the tools that only read."), allowed("Use the tools that change something.")
	case "grpc", "graphql":
		read, write = allowed("Make calls that only read.", "QUERY"), allowed("Make calls that change something.", "POST")
	default:
		read, write = allowed("Read everything the service shows.", relayMethods[:2]...), allowed("Create, change and delete.", relayMethods[2:]...)
	}
	return types.MapValueMust(permissionType, map[string]attr.Value{"read": read, "write": write})
}

type usualPermissions struct{}

func (usualPermissions) Description(context.Context) string {
	return "Without permissions, the route has read and write."
}

func (m usualPermissions) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (usualPermissions) PlanModifyMap(ctx context.Context, req planmodifier.MapRequest, res *planmodifier.MapResponse) {
	if !req.ConfigValue.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var speaks types.String
	res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("speaks"), &speaks)...)
	if speaks.IsUnknown() {
		res.PlanValue = types.MapUnknown(permissionType)
		return
	}
	res.PlanValue = standardPermissions(speaks.ValueString())
}

type likeTheKey struct{}

func (likeTheKey) Description(context.Context) string { return "Without a name, the name is the key." }

func (m likeTheKey) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (likeTheKey) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, res *planmodifier.StringResponse) {
	if req.ConfigValue.IsNull() {
		res.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("key"), &res.PlanValue)...)
	}
}

func (*relayRoute) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{resourcevalidator.ExactlyOneOf(path.MatchRoot("secret"), path.MatchRoot("service"), path.MatchRoot("recipe"), path.MatchRoot("token"), path.MatchRoot("client"), path.MatchRoot("none"))}
}

func (*relayRoute) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, res *resource.ValidateConfigResponse) {
	var speaks types.String
	var permissions types.Map
	res.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("speaks"), &speaks)...)
	res.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("permissions"), &permissions)...)
	if res.Diagnostics.HasError() || speaks.IsUnknown() || permissions.IsUnknown() {
		return
	}
	for name, one := range permissions.Elements() {
		permission, ok := one.(types.Object)
		if !ok || permission.IsUnknown() || permission.IsNull() {
			continue
		}
		rules, at := permission.Attributes()["rules"], path.Root("permissions").AtMapKey(name).AtName("rules")
		switch mcp := speaks.ValueString() == speaksMCP; {
		case mcp && !rules.IsNull():
			res.Diagnostics.AddAttributeError(at, "The permission has rules", "On a route that speaks mcp, a permission holds the tools that a person allows with it. Leave the rules out.")
		case !mcp && rules.IsNull():
			res.Diagnostics.AddAttributeError(at, "The permission has no rules", "Say which calls it allows.")
		}
	}
}

func (*relayRoute) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res, "key", "server", "speaks") {
		var key types.String
		res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("key"), &key)...)
		res.Diagnostics.AddWarning("A route is deleted", "Agents cannot call "+key.ValueString()+" from then on. Its clients and its Clearance rules go with it, also those that are not in the file.")
	}
	nothingNew(req, res, "id", "base_url", "credential", "paused", "signed")
}

func (m relayRouteModel) source() api.RelaySource {
	out := api.RelaySource{Service: m.Service.ValueStringPointer(), Recipe: m.Recipe.ValueStringPointer(), None: m.None.ValueBoolPointer()}
	if s := m.Secret; s != nil {
		out.Secret = &api.RelaySecret{Collection: s.Collection.ValueString(), Name: s.Name.ValueString(), Owner: s.Owner.ValueString()}
	}
	if t := m.Token; t != nil {
		out.Token = &api.RelayToken{API: t.API.ValueString(), Scopes: slices.Sorted(slices.Values(t.Scopes))}
	}
	if c := m.Client; c != nil {
		out.Client = &api.RelaySignIn{TokenURL: c.TokenURL.ValueString(), Collection: c.Collection.ValueString(), Name: c.Name.ValueString(), Scopes: slices.Sorted(slices.Values(c.Scopes)), Resource: c.Resource.ValueString()}
	}
	return out
}

func (m relayRouteModel) permissions() []api.RelayPermission {
	out := make([]api.RelayPermission, 0, len(m.Permissions))
	for _, name := range slices.Sorted(maps.Keys(m.Permissions)) {
		p := m.Permissions[name]
		rules := make([]api.RelayRule, len(p.Rules))
		for i, r := range p.Rules {
			rules[i] = api.RelayRule{Methods: slices.Sorted(slices.Values(r.Methods)), Path: r.Path.ValueString()}
		}
		out = append(out, api.RelayPermission{Name: name, Description: p.Description.ValueString(), Rules: rules})
	}
	return out
}

func (r *relayRoute) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan relayRouteModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if res.Diagnostics.HasError() {
		return
	}
	made, err := r.client.CreateRoute(ctx, plan.Application.ValueString(), api.NewRoute{
		RelaySource: plan.source(), Key: plan.Key.ValueString(), Name: known(plan.Name, plan.Key).ValueString(), Server: plan.Server.ValueString(), Permissions: plan.permissions(),
		Data: plan.Data.ValueString(), Answers: plan.Answers.ValueString(), Orders: plan.Orders.ValueString(), Speaks: plan.Speaks.ValueString(),
	})
	if api.HasCode(err, "route_exists") {
		res.Diagnostics.AddAttributeError(path.Root("key"), "The application has this route already", "To manage it here, import it with APPLICATION/KEY.")
		return
	}
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, routeState(plan.Application, made))...)
}

func (r *relayRoute) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application, key types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("key"), &key)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, found, err := r.client.Route(ctx, application.ValueString(), key.ValueString())
	switch {
	case err != nil:
		res.Diagnostics.AddError(failed, err.Error())
	case !found:
		res.State.RemoveResource(ctx)
	default:
		res.Diagnostics.Append(res.State.Set(ctx, routeState(application, now))...)
	}
}

func (r *relayRoute) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan, state relayRouteModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	in := api.RouteChanges{
		Name: changedText(state.Name, known(plan.Name, plan.Key)), Data: changedText(state.Data, known(plan.Data, state.Data)),
		Answers: changedText(state.Answers, known(plan.Answers, state.Answers)), Orders: changedText(state.Orders, known(plan.Orders, state.Orders)),
	}
	if source := plan.source(); !sameJSON(source, state.source()) {
		in.RelaySource = source
	}
	if permissions := plan.permissions(); !sameJSON(permissions, state.permissions()) {
		in.Permissions = permissions
	}
	now, err := r.client.ChangeRoute(ctx, plan.Application.ValueString(), plan.Key.ValueString(), in)
	if err != nil {
		routeProblem(err, &res.Diagnostics)
		return
	}
	next := routeState(plan.Application, now)
	next.Credential, next.Paused = known(plan.Credential, next.Credential), known(plan.Paused, next.Paused)
	res.Diagnostics.Append(res.State.Set(ctx, next)...)
}

func routeProblem(err error, diags *diag.Diagnostics) {
	if api.HasCode(err, "permission_in_use") {
		diags.AddAttributeError(path.Root("permissions"), "A client still has a permission that goes", "Take it away from the clients and apply, and then from the route. "+err.Error())
		return
	}
	diags.AddError(failed, err.Error())
}

func (r *relayRoute) Delete(ctx context.Context, req resource.DeleteRequest, res *resource.DeleteResponse) {
	var state relayRouteModel
	res.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if res.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteRoute(ctx, state.Application.ValueString(), state.Key.ValueString()); err != nil {
		res.Diagnostics.AddError(failed, err.Error())
	}
}

func (*relayRoute) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importInto(ctx, "key", "APPLICATION/KEY", routeKey, req, res)
}

func routeState(application types.String, r api.Route) relayRouteModel {
	out := relayRouteModel{
		Application: application, ID: types.StringValue(r.Key), Key: types.StringValue(r.Key), Name: types.StringValue(r.Name), Server: types.StringValue(r.Server),
		Service: types.StringPointerValue(r.Service), Recipe: types.StringPointerValue(r.Recipe), Permissions: map[string]relayPermission{},
		BaseURL: types.StringValue(r.BaseURL), Credential: types.StringValue(r.Credential), Paused: types.BoolValue(r.Paused), Data: types.StringValue(r.Data), Signed: types.BoolValue(r.Signed),
		Answers: types.StringValue(r.Answers), Orders: types.StringValue(r.Orders), None: types.BoolPointerValue(r.None), Speaks: types.StringValue(r.Speaks),
	}
	if s := r.Secret; s != nil {
		out.Secret = &relaySecret{Collection: types.StringValue(s.Collection), Name: types.StringValue(s.Name), Owner: types.StringValue(s.Owner)}
	}
	if t := r.Token; t != nil {
		out.Token = &relayToken{API: types.StringValue(t.API), Scopes: t.Scopes}
	}
	if c := r.Client; c != nil {
		out.Client = &relaySignIn{TokenURL: types.StringValue(c.TokenURL), Collection: types.StringValue(c.Collection), Name: types.StringValue(c.Name), Resource: textOrNull(c.Resource)}
		if len(c.Scopes) > 0 {
			out.Client.Scopes = c.Scopes
		}
	}
	for _, p := range r.Permissions {
		if r.Speaks == speaksMCP {
			out.Permissions[p.Name] = relayPermission{Description: types.StringValue(p.Description)}
			continue
		}
		rules := make([]relayRule, len(p.Rules))
		for i, one := range p.Rules {
			rules[i] = relayRule{Methods: one.Methods, Path: types.StringValue(one.Path)}
		}
		out.Permissions[p.Name] = relayPermission{Description: types.StringValue(p.Description), Rules: rules}
	}
	return out
}
